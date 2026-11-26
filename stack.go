package gocollections

import (
	"errors"
	"fmt"
)

var ErrEmptyStack = errors.New("stack is empty")

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Peek() (T, error) {
	var zero T
	if len(s.items) == 0 {
		return zero, fmt.Errorf("cannot peek: %w", ErrEmptyStack)
	}
	return s.items[len(s.items) - 1], nil
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, error) {
	var zero T
	size := len(s.items)
	if size == 0 {
		return zero, fmt.Errorf("cannot pop: %w", ErrEmptyStack)
	}
	popped := s.items[size - 1]
	s.items = s.items[:size - 1]

	return popped, nil
}


func (s *Stack[T]) Size() int {
	return len(s.items)
}

func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

func (s *Stack[T]) Clear() {
	s.items = nil
}
