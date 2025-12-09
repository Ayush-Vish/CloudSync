// master/internal/metadata/checkpoint.go
package metadata

import (
	"encoding/gob"
	"os"
	"sync"
)

type Checkpointer struct {
	path string
	mu   sync.Mutex // Why not RWMutex?
	// Because we want to lock the entire store while saving.
	// If we use RWMutex, we might end up with a partial checkpoint.
}

func NewCheckpointer(path string) *Checkpointer {
	return &Checkpointer{
		path: path,
	}
}

// Save the curr State of the InMeory Store in Disk as a Binary file.
func (c *Checkpointer) Save(store *InMemoryStore) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	tempPath := c.path + ".tmp"
	f, err := os.Create(tempPath)
	if err != nil {
		return err
	}
	defer f.Close()
	// Why RLock?
	// 1. We want to lock the entire store while saving.
	// 2. If we use RWMutex, we might end up with a partial checkpoint.
	store.mu.RLock()
	encoder := gob.NewEncoder(f)
	err = encoder.Encode(store.Files)
	store.mu.RUnlock()

	if err != nil {
		return err
	}

	return os.Rename(tempPath, c.path)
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
