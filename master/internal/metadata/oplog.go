// master/internal/metadata/oplog.go
package metadata

import (
	"bufio"
	"encoding/json"
	"os"
	"sync"
	"time"
)

type OpType string

const (
	OpCreateFile OpType = "CREATE_FILE"
	OpCommitFile OpType = "COMMIT_FILE"
	OpAddChunk   OpType = "ADD_CHUNK"
	OpDeleteFile OpType = "DELETE_FILE"
)

type LogEntry struct {
	Type      OpType          `json:"type"`
	TimeStamp time.Time       `json:"timestamp"`
	Data      json.RawMessage `json:"data"`
}

type OperationLog struct {
	mu   sync.Mutex
	file *os.File
}

func NewOperationLog(path string) (*OperationLog, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	return &OperationLog{file: f}, nil
}

func (l *OperationLog) Append(opType OpType, data interface{}) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	entry := LogEntry{
		Type:      opType,
		TimeStamp: time.Now(),
		Data:      payload, // in bytes
	}
	line, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	if _, err := l.file.Write(append(line, '\n')); err != nil {
		return err
	}
	return l.file.Sync()

}

func (l *OperationLog) Replay(callback func(LogEntry)) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	readFile, err := os.Open(l.file.Name())
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer readFile.Close()

	scanner := bufio.NewScanner(readFile)
	for scanner.Scan() {
		var entry LogEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err == nil {
			callback(entry)
		}
	}
	return scanner.Err()
}

func (l *OperationLog) Truncate() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.file.Truncate(0)
}
