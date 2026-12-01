package domain

import (
	"slices"
)

// @starter-begin ex02

// SortedTopics は topics を辞書順に並べた「新しい」スライスを返す。引数の topics は変更しない。
// 空(nil を含む)なら、長さ0の nil でないスライスを返す。
func SortedTopics(topics []string) []string {
	sorted := make([]string, len(topics))
	copy(sorted, topics)
	slices.Sort(sorted)
	return sorted
}

// HasDuplicate は、スライスに同じ値が2回以上現れるかを返す。
func HasDuplicate[T comparable](items []T) bool {
	seen := make(map[T]struct{}, len(items))
	for _, item := range items {
		if _, ok := seen[item]; ok {
			return true
		}
		seen[item] = struct{}{}
	}
	return false
}

// Clone は r の深いコピーを返す。
// スライスとポインタの先までコピーするので、コピーを書き換えても r には影響しない(逆も同じ)。
// nil のスライス・ポインタは nil のままにする。
func (r RepositoryRequest) Clone() RepositoryRequest {
	c := r // 構造体の代入は「浅いコピー」。スライスとポインタは同じものを指したまま
	c.Spec.Topics = slices.Clone(r.Spec.Topics)
	c.Spec.Description = clonePtr(r.Spec.Description)
	c.StartedAt = clonePtr(r.StartedAt)
	c.FinishedAt = clonePtr(r.FinishedAt)
	c.Repository = clonePtr(r.Repository)
	c.Warnings = slices.Clone(r.Warnings)
	c.Error = clonePtr(r.Error)
	return c
}

func clonePtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// @starter-else
//| // TODO(ex02): スライスとマップを使った関数を実装する(docs/exercises/02-slices-maps-generics.md)
//|
//| // SortedTopics は topics を辞書順に並べた「新しい」スライスを返す。引数の topics は変更しない。
//| // 空(nil を含む)なら、長さ0の nil でないスライスを返す。
//| func SortedTopics(topics []string) []string {
//| 	panic(notimpl.Ex("02"))
//| }
//|
//| // HasDuplicate は、スライスに同じ値が2回以上現れるかを返す。
//| func HasDuplicate[T comparable](items []T) bool {
//| 	panic(notimpl.Ex("02"))
//| }
//|
//| // Clone は r の深いコピーを返す。
//| // スライスとポインタの先までコピーするので、コピーを書き換えても r には影響しない(逆も同じ)。
//| // nil のスライス・ポインタは nil のままにする。
//| func (r RepositoryRequest) Clone() RepositoryRequest {
//| 	panic(notimpl.Ex("02"))
//| }
// @starter-end
