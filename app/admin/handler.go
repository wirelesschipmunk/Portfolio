package admin

import (
	"net/http"

	"github.com/wirelesschipmunk/Portfolio/app/database"
)

// Handler serves the authenticated photo management API.
type Handler struct {
	store      *database.Store
	uploadsDir string
	token      string
}

func NewHandler(store *database.Store, uploadsDir, token string) *Handler {
	return &Handler{
		store:      store,
		uploadsDir: uploadsDir,
		token:      token,
	}
}

// Register mounts the admin routes on mux. All routes require the bearer token.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /admin/photos", h.requireAuth(h.listPhotos))
	mux.HandleFunc("POST /admin/photos", h.requireAuth(h.createPhoto))
	mux.HandleFunc("PATCH /admin/photos/{id}", h.requireAuth(h.updatePhoto))
	mux.HandleFunc("DELETE /admin/photos/{id}", h.requireAuth(h.deletePhoto))
}
