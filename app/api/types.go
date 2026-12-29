package api

// PhotoInput is the metadata accepted when creating or updating a photo.
type PhotoInput struct {
	Title       string `json:"title"`
	Album       string `json:"album"`
	Rating      int    `json:"rating"`
	Description string `json:"description"`
}

// ErrorResponse is returned by admin endpoints when a request fails.
type ErrorResponse struct {
	Error string `json:"error"`
}

const (
	FieldTitle       = "title"
	FieldAlbum       = "album"
	FieldRating      = "rating"
	FieldDescription = "description"
	FieldFile        = "file"
)
