package main

import "time"

func autoscalerLoop() {
	ticker := time.NewTicker(15 * time.Second)
	up := true
	for range ticker.C {
		mu.Lock()
		if up {
			clusterState.TargetReplicas += 1
		} else {
			if clusterState.TargetReplicas > 1 {
				clusterState.TargetReplicas -= 1
			}
		}
		up = !up
		mu.Unlock()
	}
}
