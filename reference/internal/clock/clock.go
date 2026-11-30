// Package clock は「現在時刻」を差し替えられるようにする。
// time.Now() を直接呼ぶと、テストで時刻を固定できない。
package clock

import (
	"sync"
	"time"
)

// Clock は現在時刻を返す。使う側(service など)はこのインターフェースだけに依存する。
type Clock interface {
	Now() time.Time
}

// System は本物の時計。ゼロ値のまま使える。
type System struct{}

// Now は現在時刻(UTC)を返す。
func (System) Now() time.Time { return time.Now().UTC() }

// Fake はテスト用の時計。時刻は Set / Advance でだけ進む。
// 複数の goroutine から使われてもよいように、mu で保護する。
type Fake struct {
	mu  sync.Mutex
	now time.Time
}

// NewFake は t を現在時刻とする Fake を作る。
func NewFake(t time.Time) *Fake {
	return &Fake{now: t.UTC()}
}

// @starter-begin ex03

// Now は Fake の現在時刻を返す。
func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// Set は現在時刻を t にする。
func (f *Fake) Set(t time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = t.UTC()
}

// Advance は現在時刻を d だけ進める。
func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}

// @starter-else
//| // TODO(ex03): Fake のメソッドを実装する(docs/exercises/03-interfaces.md)。
//| // ポインタレシーバ(*Fake)にする理由を説明できるように。mu の使い方は課題文のヒントを参照。
//|
//| // Now は Fake の現在時刻を返す。
//| func (f *Fake) Now() time.Time {
//| 	panic(notimpl.Ex("03"))
//| }
//|
//| // Set は現在時刻を t にする。
//| func (f *Fake) Set(t time.Time) {
//| 	panic(notimpl.Ex("03"))
//| }
//|
//| // Advance は現在時刻を d だけ進める。
//| func (f *Fake) Advance(d time.Duration) {
//| 	panic(notimpl.Ex("03"))
//| }
// @starter-end
