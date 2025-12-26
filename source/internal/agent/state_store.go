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
	LoadAppliedVersion() (string, error)
	SaveAppliedVersion(v string) error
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

func (s *FileStateStore) appliedPath() string {
	return filepath.Join(filepath.Dir(s.Path), "applied_version")
}

func (s *FileStateStore) LoadAppliedVersion() (string, error) {
	b, err := os.ReadFile(s.appliedPath())
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

func (s *FileStateStore) SaveAppliedVersion(v string) error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o750); err != nil {
		return err
	}
	return os.WriteFile(s.appliedPath(), []byte(strings.TrimSpace(v)+"\n"), 0o600)
}
