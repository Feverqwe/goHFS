package main

import (
	"flag"
	"goHfs/internal"
	boltstorage "goHfs/internal/boltStorage"
	"log"
	"net/http"
	"os"
)

var DEBUG_UI = os.Getenv("DEBUG_UI") == "1"

func main() {
	if _, err := internal.CreateMutex("GoHFS"); err != nil {
		panic(err)
	}

	disableTrayIconPtr := flag.Bool("disableTrayIcon", false, "Disable tray icon")
	flag.Parse()

	service := &httpService{
		storage:      boltstorage.GetStorage(internal.GetBoltStoragePath()),
		powerControl: internal.GetPowerControl(),
	}
	if service.powerControl != nil {
		defer service.powerControl.Close()
	}
	if err := service.reload(); err != nil {
		log.Println("Start HTTP server:", err)
	}

	if !*disableTrayIconPtr {
		internal.TrayIcon(service.currentConfig, service.updateConfig, service.reload)
	} else {
		loopChan := make(chan string)
		<-loopChan
	}
}

func powerLock(router *internal.Router, powerControl *internal.PowerControl) {
	if powerControl == nil {
		return
	}
	router.Use(func(w http.ResponseWriter, r *http.Request) {
		powerControl.Inc()
		defer powerControl.Dec()

		if next, ok := internal.GetNext(r); ok {
			next()
		}
	})
}

func fsServer(router *internal.Router) {
	router.All("/index.html$", func(w http.ResponseWriter, r *http.Request) {
		p, ok := internal.GetParam[string](r, "path")
		if !ok {
			w.WriteHeader(403)
			return
		}

		file, err := os.Open(p)
		if err != nil {
			internal.HandleOpenFileError(err, w)
			return
		}
		defer file.Close()

		stat, err := file.Stat()
		if err != nil {
			internal.HandleOpenFileError(err, w)
			return
		}

		http.ServeContent(w, r, stat.Name(), stat.ModTime(), file)
	})

	router.Use(func(w http.ResponseWriter, r *http.Request) {
		p, ok := internal.GetParam[string](r, "path")
		if !ok {
			w.WriteHeader(403)
			return
		}

		http.ServeFile(w, r, p)
	})
}
