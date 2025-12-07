package cluster

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type AgentInfo struct {
	ID            string
	HTTPAddress   string 
	UsedStorage   uint64
	LastHeartbeat time.Time
}

// AgentManager tracks all active storage nodes
type AgentManager struct {
	mu     sync.RWMutex
	agents map[string]*AgentInfo // Key: AgentID
}

// NewAgentManager creates a new empty manager
func NewAgentManager() *AgentManager {
	return &AgentManager{
		agents: make(map[string]*AgentInfo),
	}
}

// RegisterHeartbeat is called whenever an agent pings
func (am *AgentManager) RegisterHeartbeat(agentID, httpAddr string, used uint64) {
	am.mu.Lock()
	defer am.mu.Unlock()

	am.agents[agentID] = &AgentInfo{
		ID:            agentID,
		HTTPAddress:   httpAddr,
		UsedStorage:   used,
		LastHeartbeat: time.Now(),
	}
}

// SelectAgents picks 'n' healthy agents for a new file upload
// It returns a list of pointers to AgentInfo
func (am *AgentManager) SelectAgents(n int) ([]*AgentInfo, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	var candidates []*AgentInfo

	// 1. Filter: Find agents that are alive (heartbeat < 1 min ago)
	for _, info := range am.agents {
		if time.Since(info.LastHeartbeat) < 1*time.Minute {
			candidates = append(candidates, info)
		}
	}

	if len(candidates) < n {
		return nil, fmt.Errorf("not enough active agents (need %d, found %d)", n, len(candidates))
	}

	// 2. Strategy: Random Selection (Simple Load Balancing)
	// In the future, you can sort by "Least Used Storage"
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	return candidates[:n], nil
}
