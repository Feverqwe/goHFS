package internal

import (
	boltstorage "goHfs/internal/boltStorage"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestFileListingBrowseAndSeek(t *testing.T) {
	const name = "Фильм #1 + 100% & extras.mkv"
	const content = "0123456789"
	media := t.TempDir()
	if err := os.WriteFile(filepath.Join(media, name), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	config := &Config{
		Public: t.TempDir(),
		Links:  []*Link{{Place: "/Media folder", Target: media}},
	}
	storage := boltstorage.GetStorage(filepath.Join(t.TempDir(), "storage.db"))
	t.Cleanup(func() { storage.Close() })
	router := NewRouter()
	HandleFileListing(router, config, storage)
	HandleApi(router, config, storage, false, nil, nil)
	HandleDir(router, config, storage, false)
	router.Use(ServeFile)

	request := func(method string, target *url.URL, byteRange string, wantStatus int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, target.String(), nil)
		if byteRange != "" {
			r.Header.Set("Range", byteRange)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != wantStatus {
			t.Fatalf("%s %s returned %d, want %d", method, target, w.Code, wantStatus)
		}
		return w
	}

	follow := func(base *url.URL, body, wantLabel string) *url.URL {
		t.Helper()
		match := regexp.MustCompile(`<a href="([^"]+)">([^\n]*?)</a>.+?</tr>`).FindStringSubmatch(body)
		if match == nil {
			t.Fatalf("no link in directory %s: %s", base, body)
		}
		if label := html.UnescapeString(match[2]); label != wantLabel {
			t.Fatalf("directory %s shows %q, want %q", base, label, wantLabel)
		}
		target, err := base.Parse(match[1])
		if err != nil {
			t.Fatal(err)
		}
		return target
	}

	root := &url.URL{Path: "/~/dir/"}
	list := request(http.MethodGet, root, "", http.StatusOK)
	folder := follow(root, list.Body.String(), "Media folder/")
	list = request(http.MethodGet, folder, "", http.StatusOK)
	file := follow(folder, list.Body.String(), name)

	head := request(http.MethodHead, file, "", http.StatusOK)
	if head.Body.Len() != 0 || head.Header().Get("Accept-Ranges") != "bytes" {
		t.Fatalf("unexpected HEAD response for %s: %v, %q", file, head.Header(), head.Body.String())
	}
	partial := request(http.MethodGet, file, "bytes=3-5", http.StatusPartialContent)
	if got := partial.Body.String(); got != "345" || partial.Header().Get("Content-Range") != "bytes 3-5/10" {
		t.Fatalf("unexpected partial response for %s: %v, %q", file, partial.Header(), got)
	}
	request(http.MethodDelete, file, "", http.StatusMethodNotAllowed)
	full := request(http.MethodGet, file, "", http.StatusOK)
	if got := full.Body.String(); got != content {
		t.Fatalf("%s served %q, want %q", file, got, content)
	}

	// Both routes must serve index.html directly, with byte ranges.
	if err := os.WriteFile(filepath.Join(media, "index.html"), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	for _, filePath := range []string{"/Media folder/index.html", "/~/dir/Media folder/index.html"} {
		file := &url.URL{Path: filePath}
		partial := request(http.MethodGet, file, "bytes=3-5", http.StatusPartialContent)
		if got := partial.Body.String(); got != "345" {
			t.Fatalf("%s served %q, want %q", file, got, "345")
		}
	}
	request(http.MethodGet, &url.URL{Path: "/~/getStore", RawQuery: "place=/"}, "", http.StatusOK)
}
