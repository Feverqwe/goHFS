package internal

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDirectorySize(t *testing.T) {
	public := t.TempDir()
	if err := os.Mkdir(filepath.Join(public, "folder"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(public, "folder", "file.txt"), []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	router := NewRouter()
	handleDiskUsage(router, &Config{Public: public})

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/~/dirSize?place=/", nil))
	var body struct{ Result DirectoryInfo }
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if want := (DirectoryInfo{DirCount: 2, FileCount: 1, TotalSize: 3}); response.Code != http.StatusOK || body.Result != want {
		t.Fatalf("directory size returned %d and %+v, want %+v", response.Code, body.Result, want)
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/~/dirSize?place=/missing", nil))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("missing directory returned %d: %s", response.Code, response.Body)
	}
}
