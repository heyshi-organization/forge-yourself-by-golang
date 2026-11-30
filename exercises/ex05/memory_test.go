//forge:target internal/store

package store_test

import (
	"testing"

	"example.com/rps/internal/store"
	"example.com/rps/internal/store/storetest"
)

// 契約テスト(internal/store/storetest/contract.go)を、インメモリの Store に当てる。
func TestEx05_MemoryStoreContract(t *testing.T) {
	storetest.Run(t, func(*testing.T) store.Store { return store.NewMemory() })
}
