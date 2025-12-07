// master/internal/metadata/store.go
package metadata

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrFileExists   = errors.New("file already exists")
	ErrFileNotFound = errors.New("file not found")
)

type FileStatus string

const (
	StatusPending   FileStatus = "Pending"
	StatusAvailable FileStatus = "Available"
	StatusDeleted   FileStatus = "Deleted"
)

// FileNode represents a file in the system
type FileNode struct {
	ID        string
	Name      string
	Size      uint64
	Status    FileStatus
	CreatedAt time.Time
	// In the future, this will hold the list of ChunkIDs
	// Chunks []ChunkInfo
}

// InMemoryStore is the thread-safe database living in RAM
type InMemoryStore struct {
	mu    sync.RWMutex
	Files map[string]*FileNode // Key: FileID (UUID)
	// We might also want a map by Filename for lookups:
	// Names map[string]string // Key: Filename -> Value: FileID
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		Files: make(map[string]*FileNode),
	}
}

// CreatePendingFile adds a file entry marked as Pending
func (s *InMemoryStore) CreatePendingFile(fileID, filename string, size uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Files[fileID] = &FileNode{
		ID:        fileID,
		Name:      filename,
		Size:      size,
		Status:    StatusPending,
		CreatedAt: time.Now(),
	}
}

// GetFile retrieves a file node
func (s *InMemoryStore) GetFile(fileID string) (*FileNode, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	f, exists := s.Files[fileID]
	if !exists {
		return nil, ErrFileNotFound
	}
	return f, nil
}
