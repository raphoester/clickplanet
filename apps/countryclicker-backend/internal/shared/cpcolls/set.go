package cpcolls

import "maps"

type Set[T comparable] struct {
	items map[T]struct{}
}

func NewSet[T comparable](items ...T) *Set[T] {
	set := &Set[T]{items: make(map[T]struct{}, len(items))}
	set.Add(items...)
	return set
}

func (s *Set[T]) Add(items ...T) {
	for _, item := range items {
		s.items[item] = struct{}{}
	}
}

func (s *Set[T]) AddSet(other *Set[T]) {
	maps.Copy(s.items, other.items)
}

func (s *Set[T]) Contains(item T) bool {
	if s == nil {
		return false
	}
	_, ok := s.items[item]
	return ok
}

func (s *Set[T]) Len() int {
	if s == nil {
		return 0
	}
	return len(s.items)
}

func (s *Set[T]) ForEach(do func(item T)) {
	if s == nil {
		return
	}
	for item := range s.items {
		do(item)
	}
}
