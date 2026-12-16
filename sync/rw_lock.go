package s

import (
	"fmt"
	"sync"
)

type RWMutex struct {
	mu    sync.Mutex
	wcond sync.Cond
	rcond sync.Cond

	// 当前正在读取数据的读者
	reading int
	// 0,1 else panic
	writerCount int

	// 正在排队等候的读者
	useWriter bool
}

func NewRMutex() *RWMutex {
	r := &RWMutex{}
	r.wcond.L = &r.mu
	r.rcond.L = &r.mu

	return r
}

func (m *RWMutex) RLock() {
	/*
		if m.readerCount > 0 {
			panic("RLock of locked mutex")
		}
	*/

	m.mu.Lock()
	defer m.mu.Unlock()

	for m.writerCount > 0 || m.useWriter {
		fmt.Printf("W [%d]\n", m.writerCount)
		m.rcond.Wait()
	}

	m.reading++
}

func (m *RWMutex) RUnlock() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reading--

	// 如果没有读者了; 唤醒一个写者
	if m.reading == 0 {
		m.wcond.Broadcast()
	}
}

// Lock locks m for reading. It should not be used for recursive read locking; a blocked Lock call excludes new readers from acquiring the lock.
func (m *RWMutex) Lock() {
	// 多个 goroutine 会有竞争关系
	m.useWriter = true

	m.mu.Lock()
	defer m.mu.Unlock()

	for m.reading > 0 || m.writerCount > 0 {
		fmt.Printf("R [%d]\n", m.reading)
		m.wcond.Wait()
		// 等待
	}

	// 只能是 0 1
	m.writerCount++
}

// Unlock unlocks m for reading. It is a run-time error if m is not locked for reading on entry to Unlock.
func (m *RWMutex) Unlock() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writerCount--

	if m.writerCount == 0 {
		m.rcond.Broadcast()
		m.wcond.Signal()
		m.useWriter = false
	} else {
		panic("unlock of unlocked mutex")
	}
}
