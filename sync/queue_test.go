package s

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func _TestQueue(t *testing.T) {
	q := NewQueue(5)
	wg := sync.WaitGroup{}

	// 启动生产者

	wg.Add(5)
	for j := range 5 {
		go func(j int) {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				fmt.Printf("第 [%d] 个生产者,生产: %d\n", j, i)
				q.Enqueue(i)
				time.Sleep(time.Millisecond * 100)
			}
		}(j)
	}

	/*
		for i := range 10 {
			go func(i int) {
				for {
					item, ok := q.Dequeue()
					if !ok {
						fmt.Printf("消费者 [%d] 退出: %v\n", i, ok)
						return
					}
					fmt.Printf("消费者 [%d] 消费: %d\n", i, item)
					// time.Sleep(time.Millisecond * 200)
				}
			}(i)
		}
	*/

	time.Sleep(time.Second * 2)

	fmt.Println("---")
	fmt.Println(q.Close())
	fmt.Println(q.Close())

	wg.Wait()
}
