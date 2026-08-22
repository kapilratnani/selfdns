package store

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewFakeStore(t *testing.T) {
	store, err := NewFakeStore(t.TempDir() + "/test.json")
	assert.NotNil(t, store)
	assert.Nil(t, err)
}

func TestOperations(t *testing.T) {
	testFile := t.TempDir() + "/test.json"
	store, err := NewFakeStore(testFile)
	assert.NotNil(t, store)
	assert.Nil(t, err)

	ctx := context.Background()

	err = store.Write(ctx, &Entry{
		Version:   1,
		IP:        "192.168.2.2",
		Hostname:  "test.com",
		UpdatedAt: time.Now(),
	})
	assert.NoError(t, err)

	err = store.Close()
	assert.NoError(t, err)

	// reopen file
	store, err = NewFakeStore(testFile)
	assert.NotNil(t, store)
	assert.Nil(t, err)

	entries, err := store.ReadAll(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, entries)
	assert.True(t, len(entries) == 1)

	entry, err := store.FindByHostname(ctx, "test.com")
	assert.NoError(t, err)
	assert.NotNil(t, entry)
}
