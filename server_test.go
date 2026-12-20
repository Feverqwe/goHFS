package main

import (
	"fmt"
	"goHfs/internal"
	boltstorage "goHfs/internal/boltStorage"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestReloadConfigKeepsServing(t *testing.T) {
	profile := t.TempDir()
	t.Setenv("PROFILE_PLACE", profile)
	writeRoot := func(content string) string {
		t.Helper()
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	config := internal.Config{Address: "127.0.0.1", Public: writeRoot("original")}
	if err := internal.SaveConfig(config); err != nil {
		t.Fatal(err)
	}

	storage := boltstorage.GetStorage(internal.GetBoltStoragePath())
	t.Cleanup(func() { storage.Close() })
	service := &httpService{storage: storage}
	if err := service.reload(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		service.reloadMu.Lock()
		server, active := service.server, service.active
		service.reloadMu.Unlock()
		server.Close()
		active.requests.Wait()
		active.previews.Close()
	})
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{}}
	t.Cleanup(client.CloseIdleConnections)
	serverURL := func() string {
		service.reloadMu.Lock()
		defer service.reloadMu.Unlock()
		return "http://" + service.listener.Addr().String()
	}
	baseURL := serverURL()
	request := func(method, url string, status int) string {
		t.Helper()
		r, err := http.NewRequest(method, url, nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			t.Fatalf("%s %s returned %d, want %d: %s", method, url, res.StatusCode, status, body)
		}
		return string(body)
	}
	checkPage := func(url, want string) {
		t.Helper()
		if got := request(http.MethodGet, url+"/index.html", http.StatusOK); got != want {
			t.Fatalf("served %q, want %q", got, want)
		}
	}
	checkPage(baseURL, "original")

	if err := os.WriteFile(filepath.Join(profile, "config.yaml"), []byte("public: [\n"), 0600); err != nil {
		t.Fatal(err)
	}
	request(http.MethodPost, baseURL+"/~/reloadConfig", http.StatusInternalServerError)
	checkPage(baseURL, "original")

	occupied, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	busyConfig := config
	busyConfig.Port = occupied.Addr().(*net.TCPAddr).Port
	busyConfig.Public = writeRoot("busy")
	if err := internal.SaveConfig(busyConfig); err != nil {
		t.Fatal(err)
	}
	request(http.MethodPost, baseURL+"/~/reloadConfig", http.StatusInternalServerError)
	checkPage(baseURL, "original")

	config.Public = writeRoot("updated")
	if err := internal.SaveConfig(config); err != nil {
		t.Fatal(err)
	}
	request(http.MethodPost, baseURL+"/~/reloadConfig", http.StatusOK)
	checkPage(baseURL, "updated")

	// Hold one request open while changing the listening address.
	started, release, completed := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	finish := sync.OnceFunc(func() { close(release) })
	defer finish()
	service.activeMu.Lock()
	handler := service.active.handler
	service.active.handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/held-request" {
			close(started)
			<-release
			w.WriteHeader(http.StatusNoContent)
			return
		}
		handler.ServeHTTP(w, r)
	})
	service.activeMu.Unlock()
	go func() {
		res, err := client.Get(baseURL + "/held-request")
		if err == nil {
			res.Body.Close()
			if res.StatusCode != http.StatusNoContent {
				err = fmt.Errorf("held request returned %s", res.Status)
			}
		}
		completed <- err
	}()
	select {
	case <-started:
	case <-time.After(client.Timeout):
		t.Fatal("request did not reach the server")
	}
	config.Address = "localhost"
	config.Public = writeRoot("new address")
	if err := internal.SaveConfig(config); err != nil {
		t.Fatal(err)
	}
	request(http.MethodPost, baseURL+"/~/reloadConfig", http.StatusOK)
	checkPage(serverURL(), "new address")
	finish()
	if err := <-completed; err != nil {
		t.Fatalf("active request was interrupted: %v", err)
	}
}
