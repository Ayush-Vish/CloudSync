// master/internal/metadata/manager.go
package metadata

import (
	"encoding/json"
	"log"
	"path/filepath"
	"time"
)

// --- Public Messages for Logging ---
type CreateFileMsg struct {
	FileID   string `json:"file_id"`
	Filename string `json:"filename"`
	Size     uint64 `json:"size"`
}

type Manager struct {
	store *InMemoryStore
	opLog *OperationLog
	cp    *Checkpointer
	//
	shutDownCh chan struct{}
}

func NewManager(dataDir string) (*Manager, error) {
	store := NewInMemoryStore()
	cp := NewCheckpointer(filepath.Join(dataDir, "metadata.checkpoint"))
	opLog, err := NewOperationLog(filepath.Join(dataDir, "operations.log"))
	if err != nil {
		return nil, err
	}
	// ok so this will run After Every new Start
	//1. Loading the Checkpoint
	if files, err := cp.Load(); err == nil {
		store.Files = files // new files will be added to the store
		log.Printf("Loaded %d files from checkpoint", len(files))
	} else {
		log.Println("No checkpoint found, starting fresh.")
	}

	//  2. replaying the logs
	opLog.Replay(func(entry LogEntry) {
		switch entry.Type {
		case OpCreateFile:
			var req CreateFileMsg
			if err := json.Unmarshal(entry.Data, &req); err == nil {
				store.CreatePendingFile(req.FileID, req.Filename, req.Size)
			}

		case OpAddChunk:
			var req AddChunkMsg
			if err := json.Unmarshal(entry.Data, &req); err == nil {
				store.AddChunkToFile(req.FileID, req.ChunkID)
			}
		case OpCommitFile:
			var req CommitFileMsg
			if err := json.Unmarshal(entry.Data, &req); err == nil {
				store.MarKFileAvailable(req.FileID)
			}
		case OpDeleteFile:
			var req DeleteFileMsg
			if err := json.Unmarshal(entry.Data, &req); err == nil {
				store.DeleteFile(req.FileID)
			}
		}

	})

	mgr := &Manager{
		store:      store,
		opLog:      opLog,
		cp:         cp,
		shutDownCh: make(chan struct{}),
	}
	go mgr.runCheckPointer(10* time.Minute)
	return mgr, nil

}

func (m *Manager) CreatePendingFile(fileId, filename string, size uint64) error {
	msg := CreateFileMsg{
		FileID:   fileId,
		Filename: filename,
		Size:     size,
	}
	if err := m.opLog.Append(OpCreateFile, msg); err != nil {
		return err
	}
	m.store.CreatePendingFile(fileId, filename, size)
	return nil
}

func (m *Manager) FindFile(fileId string) (*FileNode, error) {
	return m.store.GetFile(fileId)
}
func (m *Manager) ListFiles() []*FileNode {
	return m.store.ListFiles()
}

type AddChunkMsg struct {
	FileID  string `json:"file_id"`
	ChunkID string `json:"chunk_id"`
}

// AddChunkToFile logs the intent and updates RAM
func (m *Manager) AddChunkToFile(fileID, chunkID string) error {
	// 1. Write to Log
	msg := AddChunkMsg{FileID: fileID, ChunkID: chunkID}
	if err := m.opLog.Append(OpAddChunk, msg); err != nil {
		return err
	}

	// 2. Update Memory
	return m.store.AddChunkToFile(fileID, chunkID)
}

type CommitFileMsg struct {
	FileID string `json:"file_id"`
}

// CommitFile marks a file as ready for use
func (m *Manager) CommitFile(fileID string) error {
	// 1. Log to Disk
	msg := CommitFileMsg{FileID: fileID}
	if err := m.opLog.Append(OpCommitFile, msg); err != nil {
		return err
	}

	// 2. Update RAM
	return m.store.MarKFileAvailable(fileID)
}

func (s *Manager) GetChunk(ChunkID string) (*ChunkInfo, error) {
	return s.store.GetChunk(ChunkID)
}

func (m *Manager) RegisterChunkLocation(chunkID, agentID string) {
	// Note: This is ephemeral state (rebuilt on restart), so we usually
	// don't need to OpLog it, but for a robust system, we trust the in-memory store.
	m.store.RegisterChunkLocation(chunkID, agentID)
}

// Public message
type DeleteFileMsg struct {
	FileID string `json:"file_id"`
}

func (m *Manager) DeleteFile(fileID string) error {
	// 1. Log intent
	msg := DeleteFileMsg{FileID: fileID}
	if err := m.opLog.Append(OpDeleteFile, msg); err != nil {
		return err
	}
	// 2. Update RAM
	m.store.DeleteFile(fileID)
	return nil
}

func (m *Manager) runCheckPointer(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if err := m.cp.Save(m.store); err != nil {
				log.Printf("Checkpoint failed: %v", err)
				continue
			}

			// Delete the old logs.
			if err := m.opLog.Truncate(); err != nil {
				log.Printf("Failed to truncate log: %v", err)
			}
		case <-m.shutDownCh:
			log.Println("Stopping Checkpointer...")
			return
		}
	}
}

func (m *Manager) Close() {
	close(m.shutDownCh)
	m.cp.Save(m.store)
}

// --- Visualization Structures ---

type TopologyGraph struct {
	Nodes []VisNode `json:"nodes"`
	Links []VisLink `json:"links"`
}

type VisNode struct {
	ID    string `json:"id"`
	Group string `json:"group"`          // "file", "chunk", "agent"
	Label string `json:"label"`          // Display name
	Size  int    `json:"size,omitempty"` // For scaling nodes
}

type VisLink struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Value  int    `json:"value"`
}

func (m *Manager) GetTopologySnapshot() TopologyGraph {
	// We get a list of files first
	files := m.store.ListFiles()

	nodes := []VisNode{}
	links := []VisLink{}

	// Track unique agents to avoid creating duplicate nodes
	agentSet := make(map[string]bool)

	for _, f := range files {
		// A. Add FILE Node
		nodes = append(nodes, VisNode{
			ID:    "FILE_" + f.ID,
			Group: "file",
			Label: f.Name,
			Size:  20,
		})

		// Iterate through the Chunk IDs stored in the file
		for _, chunkID := range f.Chunks {
			// Create a unique visualization ID for the chunk
			visChunkID := "CHUNK_" + chunkID

			// B. Add CHUNK Node
			nodes = append(nodes, VisNode{
				ID:    visChunkID,
				Group: "chunk",
				Label: "Chunk " + chunkID[:4] + "...",
				Size:  10,
			})

			// Link File -> Chunk
			links = append(links, VisLink{
				Source: "FILE_" + f.ID,
				Target: visChunkID,
				Value:  1,
			})

			// --- CROSS REFERENCE LOOKUP ---
			// Now we must look up the Chunk details to find the Agents
			chunkInfo, err := m.store.GetChunk(chunkID)
			if err == nil && chunkInfo != nil {

				// Iterate through the locations map[string]bool
				for agentID := range chunkInfo.Locations {
					agentNodeID := "AGENT_" + agentID

					// Track agent if we haven't seen it yet
					if !agentSet[agentID] {
						nodes = append(nodes, VisNode{
							ID:    agentNodeID,
							Group: "agent",
							Label: "Agent " + agentID[:4],
							Size:  30,
						})
						agentSet[agentID] = true
					}

					// Link Chunk -> Agent
					links = append(links, VisLink{
						Source: visChunkID,
						Target: agentNodeID,
						Value:  2,
					})
				}
			}
		}
	}

	return TopologyGraph{Nodes: nodes, Links: links}
}
