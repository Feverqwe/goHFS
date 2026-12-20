package internal

import (
	boltstorage "goHfs/internal/boltStorage"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
)

func TestSearchFromSymlinkDirectory(t *testing.T) {
	public := t.TempDir()
	actual := filepath.Join(public, "archive")
	alias := filepath.Join(public, "featured")
	if err := os.Mkdir(actual, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(actual, "report.txt"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("archive", alias); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("cannot create a symlink: %v", err)
		}
		t.Fatal(err)
	}
	storage := boltstorage.GetStorage(filepath.Join(t.TempDir(), "test.db"))
	defer storage.Close()
	results, err := SearchFiles(&Config{Public: public}, storage, "/featured", alias, "*.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Dir != "/featured" || results[0].RelativePath != "report.txt" {
		t.Fatalf("unexpected search results: %+v", results)
	}
}

func TestConcurrentListingsAndSearches(t *testing.T) {
	public := t.TempDir()
	storage := boltstorage.GetStorage(filepath.Join(t.TempDir(), "test.db"))
	defer storage.Close()
	videoExtensions := make([]string, 1, 2)
	videoExtensions[0] = ".mp4"
	config := &Config{
		Public:           public,
		Links:            []*Link{{Place: "/archive", Target: t.TempDir(), CacheTTL: 60}},
		PreviewVideoExts: videoExtensions,
		PreviewImageExts: []string{".jpg"},
	}
	if err := os.WriteFile(filepath.Join(public, "photo.jpg"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	var requests sync.WaitGroup
	for range 8 {
		requests.Go(func() {
			<-start
			listing := GetIndexStore(config, storage, "/", public)
			if len(listing.Files) != 2 {
				t.Errorf("unexpected listing: %+v", listing.Files)
			}
			results, err := SearchFiles(config, storage, "/", public, "*.jpg")
			if err != nil || len(results) != 1 || !results[0].HasPreview {
				t.Errorf("unexpected search results: %+v, %v", results, err)
			}
		})
	}
	close(start)
	requests.Wait()
}
