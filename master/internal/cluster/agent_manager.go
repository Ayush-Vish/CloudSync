package cluster

import (
	"fmt"
	"sync"
	"time"
)

type AgentInfo struct {
	ID            string
	HTTPAddress   string
	UsedStorage   int64
	LastHeartbeat time.Time
	GRPCAddress   string
}
type AgentManager struct {
	agents map[string]*AgentInfo // AgentId -> AgentInfo
	mu     sync.RWMutex
}

// Time Complexity : O(n) -> for SelectAgents
// Space Complexity : O(n) -> for SelectAgents
// TODO: optimize this Time and space Complexity.

func NewAgentManager() *AgentManager {
	return &AgentManager{
		agents: make(map[string]*AgentInfo),
	}
}

func (am *AgentManager) RegisterHeartbeat(agentId string, httpAddr string, grpcAddr string, used uint64) {
	am.mu.Lock()
	defer am.mu.Unlock()
	am.agents[agentId] = &AgentInfo{
		ID:            agentId,
		HTTPAddress:   httpAddr,
		UsedStorage:   int64(used),
		GRPCAddress:   grpcAddr,
		LastHeartbeat: time.Now(),
	}
	// TODO: if candidates <  Some threshold, we should upload the files to could [S3] storage
}

func (am *AgentManager) SelectAgents(n int) ([]*AgentInfo, error) {
	// TODO: search for Some gentic/ Greedy Algos for find the best set of agents
	am.mu.Lock()
	defer am.mu.Unlock()
	var candidates []*AgentInfo
	for _, info := range am.agents {
		if time.Since(info.LastHeartbeat) < 1*time.Minute {
			candidates = append(candidates, info)
		}
	}
	if len(candidates) < n {
		return nil, fmt.Errorf("not enough active agents (need %d, found %d)", n, len(candidates))
	}

	return candidates[:n], nil
}

func (am *AgentManager) GetAgentAddress(agentID string) (string, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	agent, exists := am.agents[agentID]
	if !exists {
		return "", fmt.Errorf("agent offline")
	}
	return agent.HTTPAddress, nil
}

func (am *AgentManager) GetGRPCAddress(agentID string) (string, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	agent, exists := am.agents[agentID]
	if !exists {
		return "", fmt.Errorf("agent offline")
	}
	return agent.GRPCAddress, nil
}
func (am *AgentManager) GetAgent(agentID string) (*AgentInfo, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	agent, exists := am.agents[agentID]
	if !exists {
		return nil, fmt.Errorf("agent %s is not active", agentID)
	}

	if time.Since(agent.LastHeartbeat) > 1*time.Minute {
		return nil, fmt.Errorf("agent %s is unreachable (last heartbeat: %s)", agentID, agent.LastHeartbeat)
	}

	return agent, nil
}
