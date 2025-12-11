package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

var healthyTS = time.Now()
var muHost sync.Mutex

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/v1/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		healthyTS = time.Now()
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("/v1/replicas", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			list := []*Replica{}
			for _, v := range replicas {
				list = append(list, v)
			}
			b, _ := json.Marshal(list)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write(b)
		case http.MethodPost:
			var req LaunchRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			rep, err := startReplica(req)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			b, _ := json.Marshal(rep)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write(b)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/v1/replicas/", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		id := r.URL.Path[len("/v1/replicas/"):]
		if id == "" {
			http.Error(w, "missing id", http.StatusBadRequest)
			return
		}
		if stopReplica(id) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("stopped"))
		} else {
			http.Error(w, "not found", http.StatusNotFound)
		}
	})

	srv := &http.Server{
		Addr:    ":9443",
		Handler: mux,
	}
	log.Println("agent start on :9443")
	log.Fatal(srv.ListenAndServe())
}
