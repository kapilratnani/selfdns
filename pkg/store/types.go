package store

import (
	"context"
	"errors"
	"time"
)

// CurrentVersion is the current Entry schema version.
var CurrentVersion = 1

// Entry holds basic ip to hostname mapping.
type Entry struct {
	Version   int       `json:"version"`
	IP        string    `json:"ip"`
	Hostname  string    `json:"hostname"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Store interface. Defines behaviour of a Storage backend for DNS entries.
type Store interface {
	// ReadAll Entries in Store.
	ReadAll(context.Context) ([]*Entry, error)
	// Return an Entry which matches the hostname.
	FindByHostname(ctx context.Context, hostname string) (*Entry, error)
	// Write a new Entry in Store.
	Write(context.Context, *Entry) error
	// Name of the Store.
	Name() string
	// Close the underlying resources.
	Close() error
}

// ErrNotFound indicates the entry was not found.
var ErrNotFound = errors.New("not found")

// ErrAuthExpired indicates authentication expired.
var ErrAuthExpired = errors.New("auth expired")

// ErrQuotaExceeded indicates quota exceeded.
var ErrQuotaExceeded = errors.New("quota exceeded")

// ErrInvalidVersion indicates invalid entry version.
var ErrInvalidVersion = errors.New("invalid version")

// ErrEmptyIP indicates empty IP.
var ErrEmptyIP = errors.New("empty IP")

// ErrEmptyHostname indicates empty hostname.
var ErrEmptyHostname = errors.New("empty Hostname")

// ErrZeroTime indicates zero or nil time.
var ErrZeroTime = errors.New("zero or nil time")
