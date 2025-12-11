package main

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

type ReplicaState string

const (
	Starting ReplicaState = "Starting"
	Running  ReplicaState = "Running"
	Failed   ReplicaState = "Failed"
	Stopping ReplicaState = "Stopping"
	Stopped  ReplicaState = "Stopped"
	Unknown  ReplicaState = "Unknown"
)

type Node struct {
	NodeID   string    `json:"nodeId"`
	AgentURL string    `json:"agentUrl"`
	Healthy  bool      `json:"healthy"`
	LastSeen time.Time `json:"lastSeen"`
}

type Replica struct {
	ReplicaID  string       `json:"replicaId"`
	NodeID     string       `json:"nodeId"`
	PID        int          `json:"pid"`
	Port       int          `json:"port"`
	State      ReplicaState `json:"state"`
	StartTS    time.Time    `json:"startTs"`
	URL        string       `json:"url"`
	LastHealth time.Time    `json:"lastHealth"`
	RPS        float64      `json:"rps"`
	LatencyP95 int          `json:"latencyP95"`
	Errors     int          `json:"errors"`
}

type ClusterState struct {
	TargetReplicas int       `json:"targetReplicas"`
	Nodes          []Node    `json:"nodes"`
	Replicas       []Replica `json:"replicas"`
	UpdatedTS      time.Time `json:"updatedTs"`
}

var (
	mu           sync.Mutex
	clusterState = ClusterState{TargetReplicas: 0, Nodes: []Node{}, Replicas: []Replica{}}
	stateFile    = "/var/lib/controller/state.json"
)

func loadNodes(path string) []Node {
	b, err := os.ReadFile(path)
	if err != nil {
		return []Node{}
	}
	var n []Node
	_ = json.Unmarshal(b, &n)
	return n
}

func saveState() {
	mu.Lock()
	clusterState.UpdatedTS = time.Now().UTC()
	b, _ := json.MarshalIndent(clusterState, "", "  ")
	mu.Unlock()
	_ = os.WriteFile(stateFile, b, 0644)
}
