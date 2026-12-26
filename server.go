package main

import (
	"context"
	"errors"
	"fmt"
	"goHfs/internal"
	boltstorage "goHfs/internal/boltStorage"
	"log"
	"net"
	"net/http"
	"sync"
)

type servedConfig struct {
	config   internal.Config
	handler  http.Handler
	previews *internal.PreviewManager
	requests sync.WaitGroup
}

type httpService struct {
	storage      *boltstorage.BoltStorage
	powerControl *internal.PowerControl

	reloadMu sync.Mutex
	server   *http.Server
	listener net.Listener

	activeMu sync.Mutex
	active   *servedConfig
}

func (s *httpService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.activeMu.Lock()
	active := s.active
	handler := active.handler
	active.requests.Add(1)
	s.activeMu.Unlock()

	defer active.requests.Done()
	handler.ServeHTTP(w, r)
}

func (s *httpService) currentConfig() (internal.Config, error) {
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()
	if s.active != nil {
		return s.active.config, nil
	}
	return internal.LoadConfig(false)
}

func (s *httpService) reload() error {
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()

	config, err := internal.LoadConfig(s.active == nil)
	if err != nil {
		return err
	}
	return s.apply(config, false)
}

func (s *httpService) updateConfig(update func(*internal.Config)) error {
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()

	var config internal.Config
	if s.active != nil {
		config = s.active.config
	} else {
		var err error
		config, err = internal.LoadConfig(false)
		if err != nil {
			return err
		}
	}
	update(&config)
	return s.apply(config, true)
}

// apply runs under reloadMu so only one configuration can be installed at a time.
func (s *httpService) apply(config internal.Config, save bool) error {
	address := config.GetAddress()
	var listener net.Listener
	if s.server == nil || s.server.Addr != address {
		var err error
		listener, err = net.Listen("tcp", address)
		if err != nil {
			return fmt.Errorf("listen on %s: %w", address, err)
		}
	}

	var previousPreviews *internal.PreviewManager
	if s.active != nil {
		previousPreviews = s.active.previews
	}
	previews, err := internal.NewPreviewManager(&config, s.storage, previousPreviews)
	if err == nil && save {
		err = internal.SaveConfig(config)
	}
	if err != nil {
		if listener != nil {
			listener.Close()
		}
		if previews != nil {
			previews.Close()
		}
		return err
	}

	router := internal.NewRouter()
	powerLock(router, s.powerControl)
	internal.HandleFileListing(router, &config, s.storage)
	internal.HandleApi(router, &config, s.storage, DEBUG_UI, s.reload, previews)
	internal.HandleDir(router, &config, s.storage, DEBUG_UI)
	router.Use(internal.ServeFile)
	router.Use(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	})

	s.activeMu.Lock()
	previous := s.active
	s.active = &servedConfig{config: config, handler: router, previews: previews}
	s.activeMu.Unlock()
	if previous != nil {
		go func() {
			previous.requests.Wait()
			previous.previews.Close()
		}()
	}

	if listener != nil {
		oldServer, oldListener := s.server, s.listener
		server := &http.Server{Addr: address, Handler: s}
		s.server, s.listener = server, listener
		log.Printf("Listening on %s", listener.Addr())
		go func() {
			if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
				log.Println("HTTP server:", err)
			}
		}()
		if oldServer != nil {
			oldListener.Close()
			go oldServer.Shutdown(context.Background())
		}
	}
	return nil
}
