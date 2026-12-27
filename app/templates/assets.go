package templates

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// assetURL appends the file's modification time as a cache-busting query
// parameter so browsers pick up updated static assets.
func assetURL(urlPath string) string {
	rel, ok := strings.CutPrefix(urlPath, "/static/")
	if !ok {
		return urlPath
	}

	var info os.FileInfo
	var err error
	for _, dir := range []string{
		filepath.Join("app", "templates", "static"),
		filepath.Join("templates", "static"),
	} {
		info, err = os.Stat(filepath.Join(dir, rel))
		if err == nil {
			break
		}
	}
	if err != nil {
		return urlPath
	}
	return urlPath + "?v=" + strconv.FormatInt(info.ModTime().UnixNano(), 10)
}
