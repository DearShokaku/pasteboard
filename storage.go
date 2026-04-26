package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Storage struct {
	dataPath string
	mu       sync.RWMutex
	maxItems int
}

type StorageData struct {
	Items []*ClipboardItem `json:"items"`
}

func NewStorage() (*Storage, error) {
	dataPath, err := getStoragePath()
	if err != nil {
		return nil, err
	}

	storage := &Storage{
		dataPath: dataPath,
		maxItems: 1000,
	}

	// Ensure directory exists
	dir := filepath.Dir(dataPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	// Initialize storage file if it doesn't exist
	if _, err := os.Stat(dataPath); os.IsNotExist(err) {
		if err := storage.save(&StorageData{Items: []*ClipboardItem{}}); err != nil {
			return nil, err
		}
	}

	return storage, nil
}

func getStoragePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(homeDir, ".pasteboard", "history.json"), nil
}

func (s *Storage) GetAllItems() []*ClipboardItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := s.load()
	if err != nil {
		return []*ClipboardItem{}
	}

	// Return items in reverse chronological order (newest first)
	items := make([]*ClipboardItem, len(data.Items))
	for i, item := range data.Items {
		items[len(data.Items)-1-i] = item
	}

	return items
}

func (s *Storage) GetItemByID(id string) *ClipboardItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := s.load()
	if err != nil {
		return nil
	}

	for _, item := range data.Items {
		if item.ID == id {
			return item
		}
	}

	return nil
}

func (s *Storage) AddItem(item *ClipboardItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.load()
	if err != nil {
		return err
	}

	// Check for duplicate content (case-insensitive)
	for i, existingItem := range data.Items {
		if existingItem.Content == item.Content {
			// Move existing item to the end (newest)
			data.Items = append(data.Items[:i], data.Items[i+1:]...)
			existingItem.Timestamp = item.Timestamp
			data.Items = append(data.Items, existingItem)
			return s.save(data)
		}
	}

	// Add new item
	data.Items = append(data.Items, item)

	// Trim to max items
	if len(data.Items) > s.maxItems {
		data.Items = data.Items[len(data.Items)-s.maxItems:]
	}

	return s.save(data)
}

func (s *Storage) DeleteItem(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.load()
	if err != nil {
		return err
	}

	for i, item := range data.Items {
		if item.ID == id {
			data.Items = append(data.Items[:i], data.Items[i+1:]...)
			return s.save(data)
		}
	}

	return nil
}

func (s *Storage) ClearAll() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.save(&StorageData{Items: []*ClipboardItem{}})
}

func (s *Storage) load() (*StorageData, error) {
	file, err := os.ReadFile(s.dataPath)
	if err != nil {
		return nil, err
	}

	var data StorageData
	if err := json.Unmarshal(file, &data); err != nil {
		return nil, err
	}

	return &data, nil
}

func (s *Storage) save(data *StorageData) error {
	file, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.dataPath, file, 0644)
}

func generateID() string {
	return fmt.Sprintf("%d-%s", time.Now().UnixNano(), uuid.New().String()[:8])
}
