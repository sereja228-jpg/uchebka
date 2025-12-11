package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"time"
)

type agentReplica struct {
	ReplicaID  string `json:"replicaId"`
	PID        int    `json:"pid"`
	Port       int    `json:"port"`
	State      string `json:"state"`
	StartTS    string `json:"startTs"`
	URL        string `json:"url"`
	LastHealth string `json:"lastHealth"`
}

type launchReq struct {
	ReplicaID string            `json:"replicaId"`
	BinaryURL string            `json:"binaryUrl"`
	Args      []string          `json:"args"`
	Env       map[string]string `json:"env"`
}

func reconcileLoop() {
	ticker := time.NewTicker(2 * time.Second)
	for range ticker.C {
		refreshNodes()
		refreshReplicas()
		healAndScale()
		saveState()
	}
}

func refreshNodes() {
	mu.Lock()
	nodes := clusterState.Nodes
	mu.Unlock()
	for i := range nodes {
		url := nodes[i].AgentURL + "/v1/heartbeat"
		client := &http.Client{Timeout: 800 * time.Millisecond}
		resp, err := client.Get(url)
		mu.Lock()
		if err == nil && resp.StatusCode == 200 {
			nodes[i].Healthy = true
			nodes[i].LastSeen = time.Now().UTC()
		} else {
			nodes[i].Healthy = false
		}
		clusterState.Nodes[i] = nodes[i]
		mu.Unlock()
	}
}

func refreshReplicas() {
	mu.Lock()
	nodes := clusterState.Nodes
	mu.Unlock()
	var all []Replica
	for _, n := range nodes {
		if !n.Healthy {
			continue
		}
		url := n.AgentURL + "/v1/replicas"
		client := &http.Client{Timeout: 1200 * time.Millisecond}
		resp, err := client.Get(url)
		if err != nil {
			continue
		}
		var reps []agentReplica
		if err := json.NewDecoder(resp.Body).Decode(&reps); err != nil {
			continue
		}
		for _, r := range reps {
			st := Running
			switch r.State {
			case "Starting":
				st = Starting
			case "Running":
				st = Running
			case "Failed":
				st = Failed
			case "Stopping":
				st = Stopping
			case "Stopped":
				st = Stopped
			}
			all = append(all, Replica{
				ReplicaID:  r.ReplicaID,
				NodeID:     n.NodeID,
				PID:        r.PID,
				Port:       r.Port,
				State:      st,
				StartTS:    time.Now().UTC(),
				URL:        r.URL,
				LastHealth: time.Now().UTC(),
			})
		}
	}
	mu.Lock()
	clusterState.Replicas = all
	mu.Unlock()
}

func healAndScale() {
	mu.Lock()
	target := clusterState.TargetReplicas
	reps := clusterState.Replicas
	nodes := clusterState.Nodes
	mu.Unlock()

	running := 0
	for _, r := range reps {
		if r.State == Running || r.State == Starting {
			running++
		}
	}

	if running < target {
		// scale up
		need := target - running
		log.Printf("scaling up by %d", need)
		// сортируем ноды по количеству живых реплик, берём наименее загруженные
		load := map[string]int{}
		for _, r := range reps {
			if r.State == Running || r.State == Starting {
				load[r.NodeID]++
			}
		}
		sort.Slice(nodes, func(i, j int) bool { return load[nodes[i].NodeID] < load[nodes[j].NodeID] })
		for _, n := range nodes {
			if need <= 0 || !n.Healthy {
				continue
			}
			id := uuid()
			lr := launchReq{
				ReplicaID: id,
				BinaryURL: "",
				Args:      []string{},
				Env:       map[string]string{},
			}
			b, _ := json.Marshal(lr)
			url := n.AgentURL + "/v1/replicas"
			client := &http.Client{Timeout: 2 * time.Second}
			resp, err := client.Post(url, "application/json", bytes.NewReader(b))
			if err == nil && resp.StatusCode == 200 {
				need--
			}
		}
	} else if running > target {
		// scale down — останавливаем лишние
		kill := running - target
		log.Printf("scaling down by %d", kill)
		for _, r := range reps {
			if kill <= 0 {
				break
			}
			url := ""
			for _, n := range nodes {
				if n.NodeID == r.NodeID {
					url = n.AgentURL + "/v1/replicas/" + r.ReplicaID
					break
				}
			}
			if url == "" {
				continue
			}
			req, _ := http.NewRequest(http.MethodDelete, url, nil)
			client := &http.Client{Timeout: 2 * time.Second}
			resp, err := client.Do(req)
			if err == nil && resp.StatusCode == 200 {
				kill--
			}
		}
	}

	// auto-heal: если нода упала, перезапустить реплики на других нодах
	mu.Lock()
	nodes = clusterState.Nodes
	reps = clusterState.Replicas
	mu.Unlock()
	healthyNodes := []Node{}
	for _, n := range nodes {
		if n.Healthy {
			healthyNodes = append(healthyNodes, n)
		}
	}
	if len(healthyNodes) == 0 {
		return
	}
	unreachable := []Replica{}
	for _, r := range reps {
		// если нода не здорова — реплика недоступна
		var nodeHealthy = false
		for _, n := range nodes {
			if n.NodeID == r.NodeID {
				nodeHealthy = n.Healthy
				break
			}
		}
		if !nodeHealthy && (r.State == Running || r.State == Starting) {
			unreachable = append(unreachable, r)
		}
	}
	for range unreachable {
		// поднимаем замену на наименее загруженной здоровой ноде
		sort.Slice(healthyNodes, func(i, j int) bool {
			cntI := 0
			cntJ := 0
			for _, r := range reps {
				if r.NodeID == healthyNodes[i].NodeID && (r.State == Running || r.State == Starting) {
					cntI++
				}
				if r.NodeID == healthyNodes[j].NodeID && (r.State == Running || r.State == Starting) {
					cntJ++
				}
			}
			return cntI < cntJ
		})
		id := uuid()
		lr := launchReq{ReplicaID: id, BinaryURL: "", Args: []string{}, Env: map[string]string{}}
		b, _ := json.Marshal(lr)
		url := healthyNodes[0].AgentURL + "/v1/replicas"
		client := &http.Client{Timeout: 2 * time.Second}
		_, _ = client.Post(url, "application/json", bytes.NewReader(b))
	}
}

func uuid() string {
	// простой UUID-плейсхолдер
	return time.Now().Format("20060102150405.000000000")
}
