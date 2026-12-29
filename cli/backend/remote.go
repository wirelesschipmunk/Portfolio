package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wirelesschipmunk/Portfolio/app/api"
	"github.com/wirelesschipmunk/Portfolio/app/database"
)

// Remote talks to the authenticated admin API on a running Portfolio server.
type Remote struct {
	baseURL string
	token   string
	client  *http.Client
}

func NewRemote(baseURL, token string) *Remote {
	return &Remote{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		client:  &http.Client{Timeout: 5 * time.Minute},
	}
}

func (c *Remote) ListPhotos(ctx context.Context) ([]database.Photo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/admin/photos", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var photos []database.Photo
	if err := json.NewDecoder(resp.Body).Decode(&photos); err != nil {
		return nil, fmt.Errorf("decode photos: %w", err)
	}
	if photos == nil {
		photos = []database.Photo{}
	}
	return photos, nil
}

func (c *Remote) AddPhoto(ctx context.Context, localPath string, photo database.Photo) (*database.Photo, error) {
	if localPath == "" {
		return nil, fmt.Errorf("a local file is required")
	}
	return c.doMultipart(ctx, http.MethodPost, "/admin/photos", photo, localPath)
}

func (c *Remote) EditPhoto(ctx context.Context, photo database.Photo, replacementPath string) (*database.Photo, error) {
	target := fmt.Sprintf("/admin/photos/%d", photo.ID)
	return c.doMultipart(ctx, http.MethodPatch, target, photo, replacementPath)
}

func (c *Remote) DeletePhoto(ctx context.Context, photo database.Photo) error {
	target := fmt.Sprintf("/admin/photos/%d", photo.ID)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.baseURL+target, nil)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func (c *Remote) LoadImage(ctx context.Context, photo database.Photo) (image.Image, error) {
	if photo.Filename == "" {
		return nil, fmt.Errorf("photo has no filename")
	}
	target := c.baseURL + "/uploads/" + url.PathEscape(photo.Filename)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	img, _, err := image.Decode(resp.Body)
	if err != nil {
		return nil, err
	}
	return img, nil
}

func (c *Remote) Close() error {
	return nil
}

func (c *Remote) do(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		var apiErr api.ErrorResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiErr); err == nil && apiErr.Error != "" {
			return nil, fmt.Errorf("%s", apiErr.Error)
		}
		return nil, fmt.Errorf("server returned %s", resp.Status)
	}
	return resp, nil
}

func (c *Remote) doMultipart(ctx context.Context, method, target string, photo database.Photo, filePath string) (*database.Photo, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	fields := map[string]string{
		api.FieldTitle:       photo.Title,
		api.FieldAlbum:       photo.Album,
		api.FieldRating:      strconv.Itoa(photo.Rating),
		api.FieldDescription: photo.Description,
	}
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			return nil, err
		}
	}

	if filePath != "" {
		file, err := os.Open(filePath)
		if err != nil {
			return nil, err
		}
		part, err := writer.CreateFormFile(api.FieldFile, filepath.Base(filePath))
		if err != nil {
			_ = file.Close()
			return nil, err
		}
		if _, err := io.Copy(part, file); err != nil {
			_ = file.Close()
			return nil, err
		}
		if err := file.Close(); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+target, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result database.Photo
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &result, nil
}
