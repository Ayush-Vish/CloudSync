// master/internal/metadata/manager.go
package metadata

import (
	"encoding/json"
	"log"
	"path/filepath"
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

		}
	})

	return &Manager{
		store: store,
		opLog: opLog,
		cp:    cp,
	}, nil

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
