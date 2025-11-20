package storage

import (
	"bufio"
	"encoding/json"
	"os"
	"sync"

	"hiddencomp/internal/models"
)

type Storage struct {
	filepath string
	mu       sync.Mutex
}

func NewStorage(path string) *Storage {
	return &Storage{filepath: path}
}

// Append записывает задачу в JSONL
func (s *Storage) Append(task *models.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := os.OpenFile(s.filepath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	return enc.Encode(task)
}

// LoadAll загружает все задачи, вызывая callback
func (s *Storage) LoadAll(onLoad func(*models.Task) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := os.OpenFile(s.filepath, os.O_CREATE|os.O_RDONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Bytes()
		var t models.Task
		if err := json.Unmarshal(line, &t); err != nil {
			continue
		}
		if err := onLoad(&t); err != nil {
			return err
		}
	}

	return scanner.Err()
}

// Cleanup очищает файл
func (s *Storage) Cleanup() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := os.OpenFile(s.filepath, os.O_TRUNC|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	return f.Close()
}
