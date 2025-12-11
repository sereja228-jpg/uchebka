package main

import (
	"os"
	"os/exec"
	"strconv"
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
)

type LaunchRequest struct {
	ReplicaID string            `json:"replicaId"`
	BinaryURL string            `json:"binaryUrl"`
	Args      []string          `json:"args"`
	Env       map[string]string `json:"env"`
}

type Replica struct {
	ReplicaID  string       `json:"replicaId"`
	PID        int          `json:"pid"`
	Port       int          `json:"port"`
	State      ReplicaState `json:"state"`
	StartTS    time.Time    `json:"startTs"`
	URL        string       `json:"url"`
	LastHealth time.Time    `json:"lastHealth"`
}

var (
	mu       sync.Mutex
	replicas = map[string]*Replica{}
)

func startReplica(req LaunchRequest) (*Replica, error) {
	mu.Lock()
	defer mu.Unlock()

	port := pickPort()
	env := os.Environ()
	env = append(env, "PAYLOAD_PORT="+strconv.Itoa(port))

	bin := "/opt/cluster/bin/payload"
	cmd := exec.Command(bin, req.Args...)
	cmd.Env = env

	if err := cmd.Start(); err != nil {
		return nil, err
	}
	rep := &Replica{
		ReplicaID:  req.ReplicaID,
		PID:        cmd.Process.Pid,
		Port:       port,
		State:      Starting,
		StartTS:    time.Now().UTC(),
		URL:        "http://127.0.0.1:" + strconv.Itoa(port),
		LastHealth: time.Now().UTC(),
	}
	replicas[req.ReplicaID] = rep

	// наблюдение за процессом в фоне
	go func(r *Replica, c *exec.Cmd) {
		// небольшая задержка, затем считаем Running
		time.Sleep(300 * time.Millisecond)
		mu.Lock()
		if r.State == Starting {
			r.State = Running
		}
		mu.Unlock()
		err := c.Wait()
		mu.Lock()
		if err != nil {
			r.State = Failed
		} else {
			r.State = Stopped
		}
		mu.Unlock()
	}(rep, cmd)

	return rep, nil
}

func stopReplica(id string) bool {
	mu.Lock()
	rep, ok := replicas[id]
	mu.Unlock()
	if !ok {
		return false
	}
	mu.Lock()
	rep.State = Stopping
	mu.Unlock()
	p, err := os.FindProcess(rep.PID)
	if err == nil {
		_ = p.Kill()
	}
	mu.Lock()
	rep.State = Stopped
	mu.Unlock()
	return true
}

func pickPort() int {
	// простой пул портов 10000-11000
	for p := 10000; p <= 11000; p++ {
		free := true
		for _, r := range replicas {
			if r.Port == p && r.State != Stopped {
				free = false
				break
			}
		}
		if free {
			return p
		}
	}
	return 12000
}
