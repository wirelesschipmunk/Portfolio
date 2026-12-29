package admin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/wirelesschipmunk/Portfolio/app/api"
	"github.com/wirelesschipmunk/Portfolio/app/database"
)

const maxUploadSize = 250 << 20 // 250 MiB per request

func (h *Handler) listPhotos(w http.ResponseWriter, r *http.Request) {
	photos, err := h.store.ListPhotos(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list photos")
		return
	}
	if photos == nil {
		photos = []database.Photo{}
	}
	writeJSON(w, http.StatusOK, photos)
}

func (h *Handler) createPhoto(w http.ResponseWriter, r *http.Request) {
	if !parseMultipart(w, r) {
		return
	}
	defer cleanupMultipart(r)

	input, ok := photoInputFromRequest(w, r)
	if !ok {
		return
	}

	filename, path, err := h.saveUploadedFile(r)
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			writeError(w, http.StatusBadRequest, "file is required")
			return
		}
		writeError(w, http.StatusBadRequest, "failed to save upload: "+err.Error())
		return
	}

	photo, err := h.store.AddPhoto(r.Context(), database.Photo{
		Title:       input.Title,
		Album:       input.Album,
		Filename:    filename,
		Path:        path,
		Rating:      input.Rating,
		Description: input.Description,
	})
	if err != nil {
		writeError(w, http.StatusConflict, "failed to add photo: "+err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, photo)
}

func (h *Handler) updatePhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	photo, err := h.store.GetPhoto(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load photo")
		return
	}
	if photo == nil {
		writeError(w, http.StatusNotFound, "photo not found")
		return
	}

	if !parseMultipart(w, r) {
		return
	}
	defer cleanupMultipart(r)

	input, ok := photoInputFromRequest(w, r)
	if !ok {
		return
	}

	filename, path, err := h.saveUploadedFile(r)
	switch {
	case err == nil:
		photo.Filename = filename
		photo.Path = path
	case errors.Is(err, http.ErrMissingFile):
		// No replacement image supplied.
	default:
		writeError(w, http.StatusBadRequest, "failed to save upload: "+err.Error())
		return
	}

	photo.Title = input.Title
	photo.Album = input.Album
	photo.Rating = input.Rating
	photo.Description = input.Description

	updated, err := h.store.EditPhoto(r.Context(), *photo)
	if err != nil {
		writeError(w, http.StatusConflict, "failed to update photo: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) deletePhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	photo, err := h.store.GetPhoto(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load photo")
		return
	}
	if photo == nil {
		writeError(w, http.StatusNotFound, "photo not found")
		return
	}

	if err := h.store.DeletePhoto(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete photo")
		return
	}

	if photo.Filename != "" {
		path := filepath.Join(h.uploadsDir, filepath.Base(photo.Filename))
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			// The row is already gone; report the file cleanup failure only in logs.
			fmt.Printf("admin: failed to remove %s: %v\n", path, err)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseMultipart(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart form: "+err.Error())
		return false
	}
	return true
}

func cleanupMultipart(r *http.Request) {
	if r.MultipartForm != nil {
		_ = r.MultipartForm.RemoveAll()
	}
}

func photoInputFromRequest(w http.ResponseWriter, r *http.Request) (api.PhotoInput, bool) {
	rating := 0
	if raw := strings.TrimSpace(r.FormValue(api.FieldRating)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 || v > 5 {
			writeError(w, http.StatusBadRequest, "rating must be a number from 0 to 5")
			return api.PhotoInput{}, false
		}
		rating = v
	}

	return api.PhotoInput{
		Title:       r.FormValue(api.FieldTitle),
		Album:       r.FormValue(api.FieldAlbum),
		Rating:      rating,
		Description: r.FormValue(api.FieldDescription),
	}, true
}

func (h *Handler) saveUploadedFile(r *http.Request) (filename, path string, err error) {
	file, header, err := r.FormFile(api.FieldFile)
	if err != nil {
		return "", "", err
	}
	defer file.Close()

	name := filepath.Base(header.Filename)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return "", "", errors.New("invalid filename")
	}

	if err := os.MkdirAll(h.uploadsDir, 0o755); err != nil {
		return "", "", err
	}

	tmp, err := os.CreateTemp(h.uploadsDir, ".upload-*")
	if err != nil {
		return "", "", err
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err = io.Copy(tmp, file); err != nil {
		_ = tmp.Close()
		return "", "", err
	}
	if err = tmp.Close(); err != nil {
		return "", "", err
	}

	path = filepath.Join(h.uploadsDir, name)
	if err = os.Rename(tmpName, path); err != nil {
		return "", "", err
	}
	return name, path, nil
}

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid photo id")
		return 0, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, api.ErrorResponse{Error: message})
}
