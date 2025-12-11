package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
)

var rr uint64

func proxyHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	reps := clusterState.Replicas
	mu.Unlock()
	backends := []Replica{}
	for _, rp := range reps {
		if rp.State == Running {
			backends = append(backends, rp)
		}
	}
	if len(backends) == 0 {
		http.Error(w, "no backends", http.StatusServiceUnavailable)
		return
	}
	idx := int(atomic.AddUint64(&rr, 1)) % len(backends)
	target := backends[idx]

	u, err := url.Parse(target.URL)
	if err != nil {
		http.Error(w, "bad backend url", http.StatusBadGateway)
		return
	}
	proxy := httputil.NewSingleHostReverseProxy(u)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, e error) {
		log.Printf("proxy error to %s: %v", target.URL, e)
		http.Error(w, "upstream error", http.StatusBadGateway)
	}
	proxy.Transport = http.DefaultTransport
	proxy.ServeHTTP(w, r)
}
