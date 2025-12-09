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

type FileNode struct {
	ID        string
	Name      string
	Size      uint64
	Status    FileStatus
	CreatedAt time.Time
	Chunks    []ChunkInfo
}
type ChunkInfo struct {
	ID        string
	Version   int             // for detecting Stale replicas
	Locations map[string]bool // this Field is not saved to Checkpoint -> as Discussed in the Architecture

}

type InMemoryStore struct {
	mu     sync.RWMutex
	Files  map[string]*FileNode
	Chunks map[string]*ChunkInfo
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		Files:  make(map[string]*FileNode),
		Chunks: make(map[string]*ChunkInfo),
	}
}

func (s *InMemoryStore) CreatePendingFile(fileId, fileName string, size uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Files[fileId] = &FileNode{
		ID:        fileId,
		Name:      fileName,
		Size:      size,
		Status:    StatusPending,
		CreatedAt: time.Now(),
	}
}
func (s *InMemoryStore) GetFile(fileId string) (*FileNode, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	f, exists := s.Files[fileId]
	if !exists {
		return nil, ErrFileNotFound
	}
	return f, nil
}
