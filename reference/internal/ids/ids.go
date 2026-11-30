// Package ids は ID の生成を差し替えられるようにする。
package ids

import (
	"fmt"
	"sync/atomic"
	"uuid"
)

// Generator は新しい ID を返す。
type Generator interface {
	NewID() string
}

// UUID は UUID v4 の ID を作る本物の Generator。ゼロ値のまま使える。
type UUID struct{}

// NewID はランダムな UUID(v4)を返す。
func (UUID) NewID() string { return uuid.NewV4().String() }

// Sequence はテスト用の Generator。"<Prefix>-1", "<Prefix>-2", ... を順に返す。
// ゼロ値のまま使える(Prefix が空なら "id")。複数の goroutine から呼んでもよい。
type Sequence struct {
	Prefix string
	n      atomic.Int64
}

// @starter-begin ex03

// NewID は次の連番の ID を返す。
func (s *Sequence) NewID() string {
	prefix := s.Prefix
	if prefix == "" {
		prefix = "id"
	}
	return fmt.Sprintf("%s-%d", prefix, s.n.Add(1))
}

// @starter-else
//| // TODO(ex03): 連番の ID を返す(docs/exercises/03-interfaces.md)。
//| // 値レシーバ(s Sequence)にすると何が起きるか、試してから理由を考えること。
//|
//| // NewID は次の連番の ID を返す。
//| func (s *Sequence) NewID() string {
//| 	panic(notimpl.Ex("03"))
//| }
// @starter-end
