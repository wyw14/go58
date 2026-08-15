package breaker

import "sync"

type Breaker struct {
	mu     sync.Mutex
	open   bool
	failed bool
}

func NewOpen() *Breaker { return &Breaker{open: true} }
func (b *Breaker) ProbeDone(ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !ok {
		b.failed = true
		b.open = true
		return
	}
	if !b.failed {
		b.open = false
	}
}
func (b *Breaker) Open() bool { b.mu.Lock(); defer b.mu.Unlock(); return b.open }
