// master/internal/metadata/manager.go
package metadata

import (
	"encoding/json"
	"log"
	"path/filepath"
)

type Manager struct {
	store *InMemoryStore
	opLog *OperationLog
	cp    *Checkpointer
}

// NewManager initializes the system, loading from Checkpoint + Log
func NewManager(dataDir string) (*Manager, error) {
	store := NewInMemoryStore()
	cp := NewCheckpointer(filepath.Join(dataDir, "metadata.checkpoint"))
	opLog, err := NewOperationLog(filepath.Join(dataDir, "operations.log"))
	if err != nil {
		return nil, err
	}

	// 1. Try Loading Checkpoint
	if files, err := cp.Load(); err == nil {
		log.Printf("Loaded %d files from checkpoint", len(files))
		store.Files = files
	} else {
		log.Println("No checkpoint found, starting fresh.")
	}

	// 2. Replay Log (to catch up on recent events since checkpoint)
	opLog.Replay(func(entry LogEntry) {
		switch entry.Type {
		case OpCreateFile:
			var req CreateFileMsg
			if err := json.Unmarshal(entry.Data, &req); err == nil {
				store.CreatePendingFile(req.FileID, req.Filename, req.Size)
			}
		}
	})

	return &Manager{
		store: store,
		opLog: opLog,
		cp:    cp,
	}, nil
}

// --- Public Messages for Logging ---
type CreateFileMsg struct {
	FileID   string `json:"file_id"`
	Filename string `json:"filename"`
	Size     uint64 `json:"size"`
}

// CreatePendingFile logs the intent and updates RAM
func (m *Manager) CreatePendingFile(fileID, filename string, size uint64) error {
	// 1. Write to Log (Durability First!)
	msg := CreateFileMsg{
		FileID:   fileID,
		Filename: filename,
		Size:     size,
	}
	if err := m.opLog.Append(OpCreateFile, msg); err != nil {
		return err
	}

	// 2. Update Memory
	m.store.CreatePendingFile(fileID, filename, size)
	return nil
}

// FindFile is a fast in-memory lookup
func (m *Manager) FindFile(fileID string) (*FileNode, error) {
	return m.store.GetFile(fileID)
}
