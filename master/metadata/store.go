package metadata

import (
	"sync"

	"github.com/Ayush-Vish/CloudSync/pkg/utils"
	"github.com/google/uuid"
)

// So i am Chunking it into 64MB chunks and then storing the ChunkIfo as well.

// -> this can be a Directory or a File
type FileNode struct {
	Path   string
	IsFile bool
	Chunks []uuid.UUID
	mu     sync.RWMutex
}

type ChunkInfo struct {
	ID        uuid.UUID
	Version   int64
	Locations map[uuid.UUID]bool
	mu        sync.RWMutex
}

type InMemoryStore struct {
	mu     sync.RWMutex
	Files  map[string]*FileNode
	Chunks map[uuid.UUID]*ChunkInfo
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		Files:  make(map[string]*FileNode),
		Chunks: make(map[uuid.UUID]*ChunkInfo),
	}
}

// --------------------------Methods-----------------------------

func (s *InMemoryStore) CreateFile(path string) (*FileNode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.Files[path]; !exists {
		return nil, utils.ErrFileNotFound

	}
	node := &FileNode{
		Path:   path,
		IsFile: true,
		Chunks: make([]uuid.UUID, 0),
	}
	s.Files[path] = node
	return node, nil
}

func (s *InMemoryStore) AddChunk(filePath string, locations []uuid.UUID) (*ChunkInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	fileNode, exists := s.Files[filePath]
	if !exists {
		return nil, utils.ErrFileNotFound
	}
	chunkId := uuid.New()
	
}
