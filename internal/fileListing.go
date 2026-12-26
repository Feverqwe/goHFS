package internal

import (
	"fmt"
	boltstorage "goHfs/internal/boltStorage"
	"html"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const fileListingPath = "/~/dir"

func HandleFileListing(router *Router, config *Config, storage *boltstorage.BoltStorage) {
	paths := []string{fileListingPath, "^" + fileListingPath + "/"}
	listingRouter := NewRouter()
	router.Custom(nil, paths, listingRouter.ServeHTTP)
	listingRouter.Use(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		place := NormalizePath(strings.TrimPrefix(r.URL.Path, fileListingPath))
		fullPath, err := config.GetPlaceOsPath(place)
		if err != nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}

		info, err := os.Stat(fullPath)
		if err != nil {
			HandleOpenFileError(err, w)
			return
		}
		if info.IsDir() {
			if !strings.HasSuffix(r.URL.Path, "/") {
				target := url.URL{Path: r.URL.Path + "/", RawQuery: r.URL.RawQuery}
				http.Redirect(w, r, target.String(), http.StatusMovedPermanently)
				return
			}
			serveFileListing(w, r, GetIndexStore(config, storage, place, fullPath).Files)
			return
		}
		if !info.Mode().IsRegular() || strings.HasSuffix(r.URL.Path, "/") {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		SetParam(r, filePathParam, fullPath)
		if next, ok := GetNext(r); ok {
			next()
		}
	})
	listingRouter.Use(ServeFile)
}

func serveFileListing(w http.ResponseWriter, r *http.Request, files []*File) {
	var body strings.Builder
	body.WriteString("<!doctype html>\n<html lang=\"en\"><meta charset=\"utf-8\"><title>GoHFS</title><table>\n")
	for _, file := range files {
		name := file.Name
		// Encode each name as a single relative URL segment, including colons.
		href := strings.ReplaceAll(url.QueryEscape(name), "+", "%20")
		if file.IsDir {
			name += "/"
			href += "/"
		}
		// Kodi reads the anchor label and metadata on the same line.
		fmt.Fprintf(&body, "<tr><td><a href=\"%s\">%s</a></td><td>%d B</td></tr>\n", href, html.EscapeString(name), file.Size)
	}
	body.WriteString("</table></html>\n")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeContent(w, r, "", time.Time{}, strings.NewReader(body.String()))
}
