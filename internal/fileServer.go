package internal

import (
	"net/http"
	"os"
	"strings"
)

const filePathParam = "filePath"

func ServeFile(w http.ResponseWriter, r *http.Request) {
	fullPath, ok := GetParam[string](r, filePathParam)
	if !ok {
		if next, ok := GetNext(r); ok {
			next()
		}
		return
	}

	if !strings.HasSuffix(r.URL.Path, "/index.html") {
		http.ServeFile(w, r, fullPath)
		return
	}

	// ServeFile redirects requests for index.html to the directory.
	file, err := os.Open(fullPath)
	if err != nil {
		HandleOpenFileError(err, w)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		HandleOpenFileError(err, w)
		return
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
}
