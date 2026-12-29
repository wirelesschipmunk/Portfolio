package backend

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/wirelesschipmunk/Portfolio/app/admin"
	"github.com/wirelesschipmunk/Portfolio/app/database"
)

func writeTestPNG(t *testing.T, path string) {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatalf("write png: %v", err)
	}
}

func runLifecycle(t *testing.T, b Backend, sourceDir string) {
	t.Helper()
	ctx := context.Background()

	first := filepath.Join(sourceDir, "first.png")
	writeTestPNG(t, first)

	created, err := b.AddPhoto(ctx, first, database.Photo{
		Title:       "First",
		Album:       "Album",
		Rating:      4,
		Description: "Description",
	})
	if err != nil {
		t.Fatalf("AddPhoto: %v", err)
	}
	if created.ID == 0 || created.Title != "First" || created.Filename != "first.png" || created.Rating != 4 {
		t.Fatalf("unexpected created photo: %+v", created)
	}

	listed, err := b.ListPhotos(ctx)
	if err != nil {
		t.Fatalf("ListPhotos: %v", err)
	}
	if len(listed) != 1 || listed[0].ID != created.ID {
		t.Fatalf("unexpected list: %+v", listed)
	}

	img, err := b.LoadImage(ctx, *created)
	if err != nil {
		t.Fatalf("LoadImage: %v", err)
	}
	if img.Bounds().Dx() != 2 || img.Bounds().Dy() != 2 {
		t.Fatalf("unexpected image bounds: %v", img.Bounds())
	}

	created.Title = "Updated"
	created.Rating = 5
	updated, err := b.EditPhoto(ctx, *created, "")
	if err != nil {
		t.Fatalf("EditPhoto metadata: %v", err)
	}
	if updated.Title != "Updated" || updated.Rating != 5 || updated.Filename != "first.png" {
		t.Fatalf("unexpected updated photo: %+v", updated)
	}

	second := filepath.Join(sourceDir, "second.png")
	writeTestPNG(t, second)
	updated, err = b.EditPhoto(ctx, *updated, second)
	if err != nil {
		t.Fatalf("EditPhoto replacement: %v", err)
	}
	if updated.Filename != "second.png" {
		t.Fatalf("replacement filename = %q", updated.Filename)
	}

	if err := b.DeletePhoto(ctx, *updated); err != nil {
		t.Fatalf("DeletePhoto: %v", err)
	}
	listed, err = b.ListPhotos(ctx)
	if err != nil {
		t.Fatalf("ListPhotos after delete: %v", err)
	}
	if len(listed) != 0 {
		t.Fatalf("expected no photos after delete, got %+v", listed)
	}
}

func TestLocalBackendLifecycle(t *testing.T) {
	dir := t.TempDir()
	store, err := database.OpenStore(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	uploadsDir := filepath.Join(dir, "uploads")
	b := NewLocal(store, uploadsDir)
	t.Cleanup(func() { _ = b.Close() })

	sourceDir := filepath.Join(dir, "source")
	if err := os.MkdirAll(sourceDir, 0o755); err != nil {
		t.Fatalf("mkdir source: %v", err)
	}
	runLifecycle(t, b, sourceDir)

	if _, err := os.Stat(filepath.Join(uploadsDir, "second.png")); !os.IsNotExist(err) {
		t.Fatalf("expected deleted file to be removed, stat err = %v", err)
	}
}

func TestRemoteBackendLifecycle(t *testing.T) {
	dir := t.TempDir()
	store, err := database.OpenStore(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	uploadsDir := filepath.Join(dir, "uploads")
	mux := http.NewServeMux()
	admin.NewHandler(store, uploadsDir, "test-token").Register(mux)
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(uploadsDir))))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	b := NewRemote(srv.URL, "test-token")
	sourceDir := filepath.Join(dir, "source")
	if err := os.MkdirAll(sourceDir, 0o755); err != nil {
		t.Fatalf("mkdir source: %v", err)
	}
	runLifecycle(t, b, sourceDir)
}

func TestRemoteRejectsBadToken(t *testing.T) {
	dir := t.TempDir()
	store, err := database.OpenStore(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	mux := http.NewServeMux()
	admin.NewHandler(store, filepath.Join(dir, "uploads"), "right-token").Register(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	b := NewRemote(srv.URL, "wrong-token")
	if _, err := b.ListPhotos(context.Background()); err == nil {
		t.Fatal("expected error with bad token")
	}
}
