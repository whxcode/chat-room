package s

import (
	"fmt"
	"sync"
)

type Queue struct {
	// The queue of items to be processed.
	items []int
	// The maximum number of items that can be in the queue at any given time.
	maxSize int

	// 通知消费者
	consumer sync.Cond

	// 通知生产者
	producer sync.Cond

	// 互斥锁
	mutex sync.Mutex

	// 关闭
	closed bool

	// 是否有生产者添加
	pendingEnqueues int
}

func NewQueue(maxSize int) *Queue {
	q := &Queue{
		items:   make([]int, 0, maxSize),
		maxSize: maxSize,
	}

	q.consumer.L = &q.mutex
	q.producer.L = &q.mutex

	return q
}

// Enqueue adds an item to the queue, waiting while it is full.
// It returns an error if the queue is closed.
func (q *Queue) Enqueue(item int) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if q.closed {
		panic("enqueue on closed queue")
	}

	q.pendingEnqueues++
	defer func() {
		q.pendingEnqueues--
	}()

	for q.maxSize > 0 && len(q.items) >= q.maxSize && !q.closed {
		q.producer.Wait()
	}

	if q.closed {
		panic("enqueue on closed queue")
	}

	q.items = append(q.items, item)
	q.consumer.Signal()
}

// Dequeue removes and returns an item from the queue, waiting while it is empty.
func (q *Queue) Dequeue() (int, bool) {
	q.mutex.Lock()

	for len(q.items) == 0 && !q.closed {
		q.consumer.Wait()
	}

	if len(q.items) == 0 && q.closed {
		q.mutex.Unlock()
		return 0, false
	}

	item := q.items[0]
	q.items = q.items[1:]

	q.producer.Signal()
	q.mutex.Unlock()
	return item, true
}

func (q *Queue) Close() error {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if q.pendingEnqueues > 0 {
		return fmt.Errorf("there are %d pending enqueues, cannot close queue", q.pendingEnqueues)
	}

	if q.closed {
		panic("queue is already closed")
	}

	q.closed = true

	q.producer.Broadcast()
	q.consumer.Broadcast()

	return nil
}
