package agent

import (
	"os"
	"path/filepath"
	"strings"
)

// StateStore persists the claimed device ID.
type StateStore interface {
	Load() (string, error)
	Save(id string) error
}

// FileStateStore saves the device ID on disk.
type FileStateStore struct {
	Path string
}

func NewFileStateStore(stateDir string) *FileStateStore {
	return &FileStateStore{Path: filepath.Join(stateDir, "device_id")}
}

func (s *FileStateStore) Load() (string, error) {
	b, err := os.ReadFile(s.Path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

func (s *FileStateStore) Save(id string) error {
	if id == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o750); err != nil {
		return err
	}
	return os.WriteFile(s.Path, []byte(id+"\n"), 0o600)
}
