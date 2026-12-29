package admin

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/wirelesschipmunk/Portfolio/app/api"
	"github.com/wirelesschipmunk/Portfolio/app/database"
)

const testToken = "secret-token"

func newTestServer(t *testing.T) (*http.ServeMux, *database.Store, string) {
	t.Helper()

	dir := t.TempDir()
	store, err := database.OpenStore(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	uploadsDir := filepath.Join(dir, "uploads")
	mux := http.NewServeMux()
	NewHandler(store, uploadsDir, testToken).Register(mux)
	return mux, store, uploadsDir
}

func multipartRequest(t *testing.T, method, target, filename string, fileData []byte, fields map[string]string) *http.Request {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for k, v := range fields {
		if err := writer.WriteField(k, v); err != nil {
			t.Fatalf("write field %s: %v", k, err)
		}
	}
	if filename != "" {
		part, err := writer.CreateFormFile(api.FieldFile, filename)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err := part.Write(fileData); err != nil {
			t.Fatalf("write file: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequest(method, target, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func authed(req *http.Request) *http.Request {
	req.Header.Set("Authorization", "Bearer "+testToken)
	return req
}

func TestAdminRequiresAuth(t *testing.T) {
	mux, _, _ := newTestServer(t)

	for _, tc := range []struct{ method, target string }{
		{http.MethodGet, "/admin/photos"},
		{http.MethodPost, "/admin/photos"},
		{http.MethodPatch, "/admin/photos/1"},
		{http.MethodDelete, "/admin/photos/1"},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.target, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s: got status %d, want %d", tc.method, tc.target, rec.Code, http.StatusUnauthorized)
		}
	}
}

func TestAdminPhotoLifecycle(t *testing.T) {
	mux, _, uploadsDir := newTestServer(t)

	// Create.
	createReq := authed(multipartRequest(t, http.MethodPost, "/admin/photos", "photo.jpg", []byte("image-bytes"), map[string]string{
		api.FieldTitle:       "First",
		api.FieldAlbum:       "Album",
		api.FieldRating:      "4",
		api.FieldDescription: "Description",
	}))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, createReq)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: got status %d, body %s", rec.Code, rec.Body.String())
	}

	var created database.Photo
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created photo: %v", err)
	}
	if created.ID == 0 || created.Title != "First" || created.Filename != "photo.jpg" || created.Rating != 4 {
		t.Fatalf("unexpected created photo: %+v", created)
	}
	if created.Path != filepath.Join(uploadsDir, "photo.jpg") {
		t.Fatalf("path = %q, want %q", created.Path, filepath.Join(uploadsDir, "photo.jpg"))
	}
	data, err := os.ReadFile(created.Path)
	if err != nil {
		t.Fatalf("read uploaded file: %v", err)
	}
	if string(data) != "image-bytes" {
		t.Fatalf("uploaded contents = %q", data)
	}

	// List.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, authed(httptest.NewRequest(http.MethodGet, "/admin/photos", nil)))
	if rec.Code != http.StatusOK {
		t.Fatalf("list: got status %d", rec.Code)
	}
	var listed []database.Photo
	if err := json.Unmarshal(rec.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(listed) != 1 || listed[0].ID != created.ID {
		t.Fatalf("unexpected list: %+v", listed)
	}

	// Update metadata without replacing the file.
	updateReq := authed(multipartRequest(t, http.MethodPatch, "/admin/photos/1", "", nil, map[string]string{
		api.FieldTitle:       "Updated",
		api.FieldAlbum:       "New Album",
		api.FieldRating:      "5",
		api.FieldDescription: "New description",
	}))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, updateReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("update: got status %d, body %s", rec.Code, rec.Body.String())
	}
	var updated database.Photo
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode updated: %v", err)
	}
	if updated.Title != "Updated" || updated.Album != "New Album" || updated.Rating != 5 || updated.Description != "New description" {
		t.Fatalf("unexpected updated photo: %+v", updated)
	}
	if updated.Filename != "photo.jpg" {
		t.Fatalf("filename changed unexpectedly: %q", updated.Filename)
	}

	// Update with a replacement file.
	replaceReq := authed(multipartRequest(t, http.MethodPatch, "/admin/photos/1", "replacement.png", []byte("new-bytes"), map[string]string{
		api.FieldTitle:  "Updated",
		api.FieldRating: "5",
	}))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, replaceReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("replace: got status %d, body %s", rec.Code, rec.Body.String())
	}
	var replaced database.Photo
	if err := json.Unmarshal(rec.Body.Bytes(), &replaced); err != nil {
		t.Fatalf("decode replaced: %v", err)
	}
	if replaced.Filename != "replacement.png" {
		t.Fatalf("replacement filename = %q", replaced.Filename)
	}
	data, err = os.ReadFile(replaced.Path)
	if err != nil {
		t.Fatalf("read replacement file: %v", err)
	}
	if string(data) != "new-bytes" {
		t.Fatalf("replacement contents = %q", data)
	}

	// Delete.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, authed(httptest.NewRequest(http.MethodDelete, "/admin/photos/1", nil)))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete: got status %d, body %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(replaced.Path); !os.IsNotExist(err) {
		t.Fatalf("expected replacement file to be removed, stat err = %v", err)
	}

	// List is empty after delete.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, authed(httptest.NewRequest(http.MethodGet, "/admin/photos", nil)))
	if rec.Code != http.StatusOK {
		t.Fatalf("list after delete: got status %d", rec.Code)
	}
	body, _ := io.ReadAll(rec.Body)
	if string(bytes.TrimSpace(body)) != "[]" {
		t.Fatalf("list after delete = %s, want []", body)
	}
}

func TestAdminRejectsInvalidInput(t *testing.T) {
	mux, _, _ := newTestServer(t)

	// Missing file.
	req := authed(multipartRequest(t, http.MethodPost, "/admin/photos", "", nil, map[string]string{
		api.FieldTitle:  "No file",
		api.FieldRating: "3",
	}))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing file: got status %d", rec.Code)
	}

	// Invalid rating.
	req = authed(multipartRequest(t, http.MethodPost, "/admin/photos", "photo.jpg", []byte("x"), map[string]string{
		api.FieldTitle:  "Bad rating",
		api.FieldRating: "9",
	}))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid rating: got status %d", rec.Code)
	}

	// Unknown photo.
	req = authed(multipartRequest(t, http.MethodPatch, "/admin/photos/99", "", nil, map[string]string{
		api.FieldRating: "1",
	}))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("update missing photo: got status %d", rec.Code)
	}
}
