package s

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestRMutex(t *testing.T) {
	data := 100
	wg := sync.WaitGroup{}
	m := NewRMutex()
	wg.Add(7)

	go func() {
		defer wg.Done()

		m.Lock()
		fmt.Println("W1")
		defer m.Unlock()

		data++
	}()

	for range 5 {
		go func() {
			time.Sleep(time.Second)
			defer wg.Done()
			m.RLock()
			defer m.RUnlock()

			fmt.Println("data:", data)
		}()
	}

	go func() {
		defer wg.Done()

		m.Lock()
		fmt.Println("W2")
		defer m.Unlock()

		data++
	}()

	wg.Wait()
}
