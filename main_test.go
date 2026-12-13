package main

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"

	"golang.org/x/sync/errgroup"
)

func _TestMain(t *testing.T) {
	count := 500000
	done := make(chan string, 1)

	go func() {
		for i := 0; i < count; i++ {
			<-done
		}
	}()

	for range count {
		go func() {
			// time.Sleep(time.Second) // 模拟网络延迟
			ProcessRequest(fmt.Sprintf("user_%d", 1))
			done <- "fewafawe"
		}()
	}

	// time.Sleep(4 * time.Second) // 等 goroutine 调度起来

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// 计算 Goroutine 栈使用量
	t.Logf("Goroutines 数量: %d\n", runtime.NumGoroutine())
	t.Logf("StackInuse (栈内存): %.2f GB\n", float64(m.StackInuse)/1024/1024/1024)
	t.Logf("Total Alloc (堆+栈等): %.2f GB\n", float64(m.Sys)/1024/1024/1024)
}

func _TestErrGroupMain(t *testing.T) {
	count := 500000
	done := make(chan string, 1)

	g, _ := errgroup.WithContext(context.Background())
	g.SetLimit(1024)

	go func() {
		for i := 0; i < count; i++ {
			<-done
		}
	}()

	for range count {
		g.Go(func() error {
			time.Sleep(300 * time.Microsecond) // 模拟网络延迟
			ProcessRequest(fmt.Sprintf("user_%d", 1))
			done <- "fewafawe"
			return nil
		})
	}

	g.Wait()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// 计算 Goroutine 栈使用量
	t.Logf("Goroutines 数量: %d\n", runtime.NumGoroutine())
	t.Logf("StackInuse (栈内存): %.2f GB\n", float64(m.StackInuse)/1024/1024/1024)
	t.Logf("Total Alloc (堆+栈等): %.2f GB\n", float64(m.Sys)/1024/1024/1024)
}

func Test503(t *testing.T) {
	count := 500000
	limit := 64
	done := make(chan string, limit)

	sem := make(chan struct{}, limit)

	go func() {
		for i := 0; i < count; i++ {
			<-done
		}
	}()

	for i := range count {
		select {
		case sem <- struct{}{}:
			go func() {
				defer func() {
					<-sem
				}()

				time.Sleep(200 * time.Millisecond) // 模拟网络延迟
				ProcessRequest(fmt.Sprintf("user_%d", i))
				done <- "done"
			}()

		case <-time.After(1 * time.Millisecond):
			fmt.Println("请求过多，返回 503:你是第 ", i, "个请求")

		}
	}
}
