// master/internal/metadata/checkpoint.go
package metadata

import (
	"encoding/gob"
	"os"
	"sync"
)

type Checkpointer struct {
	mu   sync.Mutex
	path string
}

func NewCheckpointer(path string) *Checkpointer {
	return &Checkpointer{path: path}
}

// Save dumps the entire InMemoryStore to a binary file
func (c *Checkpointer) Save(store *InMemoryStore) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Atomic write: Write to temp file, then rename
	tmpPath := c.path + ".tmp"
	f, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	defer f.Close()

	store.mu.RLock() // Lock store for reading
	encoder := gob.NewEncoder(f)
	err = encoder.Encode(store.Files)
	store.mu.RUnlock()

	if err != nil {
		return err
	}

	// Rename overwrites the old checkpoint atomically
	return os.Rename(tmpPath, c.path)
}

// Load reads the checkpoint into memory
func (c *Checkpointer) Load() (map[string]*FileNode, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	f, err := os.Open(c.path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var files map[string]*FileNode
	decoder := gob.NewDecoder(f)
	err = decoder.Decode(&files)
	return files, err
}
