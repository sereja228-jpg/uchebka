package shared

import "time"

type Node struct {
	NodeID   string    `json:"nodeId"`
	AgentURL string    `json:"agentUrl"`
	Healthy  bool      `json:"healthy"`
	LastSeen time.Time `json:"lastSeen"`
	Replicas []Replica `json:"replicas"`
	CpuLoad  float64   `json:"cpuLoad"`
	MemUsage float64   `json:"memUsage"`
}

type ReplicaState string

const (
	ReplicaStarting ReplicaState = "Starting"
	ReplicaRunning  ReplicaState = "Running"
	ReplicaFailed   ReplicaState = "Failed"
	ReplicaStopping ReplicaState = "Stopping"
	ReplicaStopped  ReplicaState = "Stopped"
	ReplicaUnknown  ReplicaState = "Unknown"
)

type Replica struct {
	ReplicaID  string       `json:"replicaId"`
	NodeID     string       `json:"nodeId"`
	PID        int          `json:"pid"`
	Port       int          `json:"port"`
	State      ReplicaState `json:"state"`
	StartTS    time.Time    `json:"startTs"`
	LastHealth time.Time    `json:"lastHealth"`
	RPS        float64      `json:"rps"`
	LatencyP95 int          `json:"latencyP95"`
	Errors     int          `json:"errors"`
	URL        string       `json:"url"`
}

type ClusterState struct {
	TargetReplicas int       `json:"targetReplicas"`
	Nodes          []Node    `json:"nodes"`
	Replicas       []Replica `json:"replicas"`
	UpdatedTS      time.Time `json:"updatedTs"`
}

type LaunchRequest struct {
	ReplicaID string            `json:"replicaId"`
	BinaryURL string            `json:"binaryUrl"`
	Args      []string          `json:"args"`
	Env       map[string]string `json:"env"`
}
