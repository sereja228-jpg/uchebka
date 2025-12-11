package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

var start = time.Now()
var rps int64
var latencyP95 int64 = 100
var errs int64

func main() {
	port := os.Getenv("PAYLOAD_PORT")
	if port == "" {
		port = "8080"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		m := map[string]any{
			"rps":        atomic.LoadInt64(&rps),
			"latencyP95": atomic.LoadInt64(&latencyP95),
			"errors":     atomic.LoadInt64(&errs),
			"uptimeSec":  int(time.Since(start).Seconds()),
			"pid":        os.Getpid(),
			"port":       port,
		}
		b, _ := json.Marshal(m)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(b)
	})
	mux.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		d := time.Duration(10+rand.Intn(90)) * time.Millisecond
		time.Sleep(d)
		atomic.AddInt64(&rps, 1)
		atomic.StoreInt64(&latencyP95, int64(d.Milliseconds()+50))
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("done"))
	})

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
	log.Printf("payload start on :%s pid=%d", port, os.Getpid())
	log.Fatal(srv.ListenAndServe())
}
