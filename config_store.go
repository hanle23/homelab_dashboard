package main

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// ConfigStore owns the active configuration and keeps it in sync with the
// YAML file on disk. Readers receive immutable snapshots; updates replace the
// snapshot only after the new config validates and is saved successfully.
type ConfigStore struct {
	mu      sync.Mutex
	path    string
	cfg     *AppConfig
	modTime time.Time
}

func NewConfigStore(path string, cfg *AppConfig) *ConfigStore {
	s := &ConfigStore{path: path, cfg: cfg}
	if info, err := os.Stat(path); err == nil {
		s.modTime = info.ModTime()
	}
	return s
}

func (s *ConfigStore) Get() *AppConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reloadIfChangedLocked()
	return s.cfg
}

// Update applies fn to a copy of the current config, validates the result,
// saves it to disk, and then swaps the in-memory snapshot.
func (s *ConfigStore) Update(fn func(cfg *AppConfig) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reloadIfChangedLocked()

	next, err := cloneConfig(s.cfg)
	if err != nil {
		return err
	}
	if err := fn(next); err != nil {
		return err
	}
	if _, err := widgetsFromConfig(next); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	if err := SaveConfig(s.path, next); err != nil {
		return err
	}

	s.cfg = next
	if info, err := os.Stat(s.path); err == nil {
		s.modTime = info.ModTime()
	}
	return nil
}

func (s *ConfigStore) reloadIfChangedLocked() {
	info, err := os.Stat(s.path)
	if err != nil {
		return
	}
	if info.ModTime().Equal(s.modTime) {
		return
	}
	s.modTime = info.ModTime()

	cfg, err := LoadConfig(s.path)
	if err != nil {
		log.Printf("reload config: %v", err)
		return
	}
	if _, err := widgetsFromConfig(cfg); err != nil {
		log.Printf("reload config: invalid config: %v", err)
		return
	}
	s.cfg = cfg
}

func cloneConfig(cfg *AppConfig) (*AppConfig, error) {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return nil, fmt.Errorf("clone config: %w", err)
	}
	var out AppConfig
	if err := yaml.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("clone config: %w", err)
	}
	return &out, nil
}
