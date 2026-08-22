// Package store provides storage interfaces and implementations for DNS entries.
package store

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
)

type memstore struct {
	file       *os.File
	allEntries []*Entry
	mu         sync.RWMutex
}

// NewFakeStore creates a new file-backed fake store for testing.
func NewFakeStore(filename string) (Store, error) {
	// #nosec G304 - filename is controlled by test caller
	f, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}

	m := &memstore{
		file: f,
	}

	runtime.SetFinalizer(m, func(m *memstore) {
		if m.file != nil {
			_ = m.file.Close()
		}
	})

	return m, nil
}

// ReadAll Entries in Store
func (m *memstore) ReadAll(_ context.Context) ([]*Entry, error) {
	if m.file == nil {
		return nil, ErrNotFound
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.allEntries != nil {
		return m.allEntries, nil
	}

	var entries []*Entry
	err := json.NewDecoder(m.file).Decode(&entries)

	// empty file
	if err == io.EOF {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("decode entries: %w", err)
	}

	m.allEntries = entries
	return entries, nil
}

// FindByHostname returns an Entry which matches the hostname.
func (m *memstore) FindByHostname(ctx context.Context, hostname string) (*Entry, error) {
	entries, err := m.ReadAll(ctx)
	if err != nil {
		return nil, err
	}

	for _, e := range entries {
		if e.Hostname == hostname {
			return e, nil
		}
	}

	return nil, ErrNotFound
}

func validate(e *Entry) error {
	if e.Hostname == "" {
		return ErrEmptyHostname
	}

	if e.IP == "" {
		return ErrEmptyIP
	}

	if e.Version != CurrentVersion {
		return ErrInvalidVersion
	}

	if e.UpdatedAt.IsZero() {
		return ErrZeroTime
	}
	return nil
}

// Write anew Entry in Store
func (m *memstore) Write(ctx context.Context, e *Entry) error {
	err := validate(e)
	if err != nil {
		return err
	}

	entries, err := m.ReadAll(ctx)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	entries = append(entries, e)

	m.allEntries = entries

	if _, err := m.file.Seek(0, 0); err != nil {
		return fmt.Errorf("seek file: %w", err)
	}

	if err := m.file.Truncate(0); err != nil {
		return fmt.Errorf("truncate file: %w", err)
	}

	encoder := json.NewEncoder(m.file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(entries); err != nil {
		return fmt.Errorf("encode entries: %w", err)
	}
	return nil
}

// Name of the Store
func (m *memstore) Name() string {
	return "fake"
}

func (m *memstore) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.file == nil {
		return nil
	}
	if err := m.file.Close(); err != nil {
		return fmt.Errorf("close file: %w", err)
	}
	m.file = nil
	return nil
}
