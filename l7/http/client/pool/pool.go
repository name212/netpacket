// Copyright 2026
// license that can be found in the LICENSE file.

package pool

import "sync"

// Pool is a type-safe generic wrapper around [sync.Pool].
// Pool is safe for concurrent use by multiple goroutines.
type Pool[T any] struct {
	sync.Pool
}

// Get retrieves an item of type T from the pool or allocates one via the constructor function.
func (p *Pool[T]) Get() T {
	return p.Pool.Get().(T)
}

// Put returns x to the pool for future reuse.
func (p *Pool[T]) Put(x T) {
	p.Pool.Put(x)
}

// NewPool creates a [Pool] that uses newF to allocate new values when the pool is empty.
func NewPool[T any](newF func() T) *Pool[T] {
	return &Pool[T]{
		Pool: sync.Pool{
			New: func() interface{} {
				return newF()
			},
		},
	}
}
