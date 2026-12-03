// Package runcache keeps what analyzers work out once per run, such as an
// index of a module's source read from disk.
//
// A driver such as golangci-lint builds an analyzer once and runs it on
// every package, possibly at the same time, and a long-running process may
// run it many times. A cache an analyzer holds for its whole life would then
// serve one run's answers to the next. A run loads its packages into one
// token.FileSet, so this package keys the cache on that FileSet, and drops
// it once the FileSet is garbage.
package runcache

import (
	"go/token"
	"runtime"
	"sync"
	"weak"
)

// PerRun holds one value of type V for each run, made by the function given
// to [New] the first time a run asks for it.
type PerRun[V any] struct {
	newValue func() *V

	mu   sync.Mutex
	runs map[weak.Pointer[token.FileSet]]*V
}

// New returns a cache whose values newValue creates.
func New[V any](newValue func() *V) *PerRun[V] {
	return &PerRun[V]{newValue: newValue, runs: map[weak.Pointer[token.FileSet]]*V{}}
}

// Get returns the value of the run that loaded its packages into fset.
func (p *PerRun[V]) Get(fset *token.FileSet) *V {
	key := weak.Make(fset)
	p.mu.Lock()
	defer p.mu.Unlock()
	if value, ok := p.runs[key]; ok {
		return value
	}
	value := p.newValue()
	p.runs[key] = value
	runtime.AddCleanup(fset, p.forget, key)
	return value
}

// forget drops the value of a run whose FileSet is garbage.
func (p *PerRun[V]) forget(key weak.Pointer[token.FileSet]) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.runs, key)
}

// Len returns the number of runs with a value, for tests.
func (p *PerRun[V]) Len() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.runs)
}
