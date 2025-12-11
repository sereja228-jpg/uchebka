package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	nodesPath := os.Getenv("NODES_FILE")
	if nodesPath == "" {
		nodesPath = "./examples/nodes.json"
	}
	stateFile = os.Getenv("STATE_FILE")
	if stateFile == "" {
		stateFile = "./state.json"
	}

	nodes := loadNodes(nodesPath)
	mu.Lock()
	clusterState.Nodes = nodes
	clusterState.TargetReplicas = 2
	mu.Unlock()

	mux := http.NewServeMux()
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		cs := clusterState
		mu.Unlock()
		b, _ := json.MarshalIndent(cs, "", "  ")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(b)
	})
	mux.HandleFunc("/scale", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Target int `json:"target"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		clusterState.TargetReplicas = req.Target
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/nodes", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			mu.Lock()
			ns := clusterState.Nodes
			mu.Unlock()
			b, _ := json.Marshal(ns)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write(b)
		case http.MethodPost:
			var n Node
			if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			n.Healthy = false
			n.LastSeen = time.Now().UTC()
			mu.Lock()
			clusterState.Nodes = append(clusterState.Nodes, n)
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("added"))
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/proxy/", proxyHandler)

	go reconcileLoop()
	go autoscalerLoop()

	srv := &http.Server{
		Addr:    ":8443",
		Handler: mux,
	}
	log.Println("controller start on :8443")
	log.Fatal(srv.ListenAndServe())
}
