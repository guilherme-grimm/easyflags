package memory_test

import (
	"testing"

	"easyflags/internal/storage"
	"easyflags/internal/storage/memory"
	"easyflags/internal/storage/storagetest"
)

func TestStore(t *testing.T) {
	storagetest.Run(t, func(t *testing.T) storage.Storage {
		return memory.New()
	})
}
