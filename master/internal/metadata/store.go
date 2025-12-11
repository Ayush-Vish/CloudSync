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
	Chunks    []string
}

type ChunkInfo struct {
	ID        string
	Version   int             // for detecting Stale replicas
	Locations map[string]bool // this Field is not saved to Checkpoint -> as Discussed in the Architecture

}

func (s *InMemoryStore) GetChunk(chunkID string) (*ChunkInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	chunk, exists := s.Chunks[chunkID]
	if !exists {
		// Use a standard error or create a new one
		return nil, errors.New("chunk not found")
	}
	return chunk, nil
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

func (s *InMemoryStore) ListFiles() []*FileNode {
	s.mu.Lock()
	defer s.mu.Unlock()
	files := make([]*FileNode, 0, len(s.Files))
	for _, file := range s.Files {
		files = append(files, file)

	}
	return files
}

// AddChunkToFile links a ChunkID to a FileID
func (s *InMemoryStore) AddChunkToFile(fileID, chunkID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	file, exists := s.Files[fileID]
	if !exists {
		return ErrFileNotFound
	}

	// Add to File's list
	file.Chunks = append(file.Chunks, chunkID)

	// Initialize the ChunkInfo entry
	// Note: 'Locations' will still be empty until agents send block reports!
	if _, exists := s.Chunks[chunkID]; !exists {
		s.Chunks[chunkID] = &ChunkInfo{
			ID:        chunkID,
			Version:   1,
			Locations: make(map[string]bool),
		}
	}
	return nil
}
func (s *InMemoryStore) MarKFileAvailable(fileId string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, exists := s.Files[fileId]
	if !exists {
		return ErrFileNotFound
	}
	file.Status = StatusAvailable
	return nil
}
func (s *InMemoryStore) RegisterChunkLocation(chunkID, agentID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	chunk, exists := s.Chunks[chunkID]
	if !exists {
		// If the Master doesn't know this chunk exists, we typically ignore it
		// or log a warning. For now, just return.
		return
	}

	// Initialize the map if it's nil (safety check)
	if chunk.Locations == nil {
		chunk.Locations = make(map[string]bool)
	}

	// Add the agent to the set
	chunk.Locations[agentID] = true
}
func (s *InMemoryStore) DeleteFile(fileID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Files, fileID)
	// TODO: Remove chunks from s.Chunks
	// Also Some shit About the Garbage Collection
}

