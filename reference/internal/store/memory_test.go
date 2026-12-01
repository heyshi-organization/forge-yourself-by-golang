package store_test

import (
	"testing"

	"example.com/rps/internal/store"
	"example.com/rps/internal/store/storetest"
)

func TestMemoryContract(t *testing.T) {
	storetest.Run(t, func(*testing.T) store.Store { return store.NewMemory() })
}
