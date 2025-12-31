package xdefer

import (
	"sync"
)

var (
	globalDefers *DeferStack
)

func init() {
	globalDefers = newStack()
}

// Register registers a defer function
func Register(fns ...func() error) {
	globalDefers.Push(fns...)
}

// Clean cleans up
func Clean() {
	globalDefers.Clean()
}

func newStack() *DeferStack {
	return &DeferStack{
		fns: make([]func() error, 0),
		mu:  sync.RWMutex{},
	}
}

type DeferStack struct {
	fns []func() error
	mu  sync.RWMutex
}

func (ds *DeferStack) Push(fns ...func() error) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	ds.fns = append(ds.fns, fns...)
}

func (ds *DeferStack) Clean() {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	for i := len(ds.fns) - 1; i >= 0; i-- {
		_ = ds.fns[i]()
	}
}
