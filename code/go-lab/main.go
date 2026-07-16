package main

import (
	"fmt"
	"sync"
	"time"
)

// ─── goroutine 基础 ───

func basicGoroutine() {
	fmt.Println("=== goroutine 基础 ===")

	go func() {
		fmt.Println("Hello from goroutine!")
	}()

	// 主 goroutine 等待一小段时间，让子 goroutine 有机会执行
	time.Sleep(50 * time.Millisecond)
}

func goroutineWithClosure() {
	fmt.Println("\n=== goroutine 闭包陷阱与解决 ===")

	// 陷阱：循环变量捕获
	fmt.Println("错误写法（闭包捕获循环变量）:")
	for i := 0; i < 3; i++ {
		go func() {
			fmt.Printf("  i = %d\n", i) // 结果不确定：可能全是 3
		}()
	}
	time.Sleep(100 * time.Millisecond)

	// 解决方式1：参数传递
	fmt.Println("正确写法1（传参）:")
	for i := 0; i < 3; i++ {
		go func(n int) {
			fmt.Printf("  n = %d\n", n)
		}(i)
	}
	time.Sleep(100 * time.Millisecond)

	// 解决方式2：循环内局部变量（Go 1.22+ for 循环语义已修复此问题）
	fmt.Println("正确写法2（局部变量）:")
	for i := 0; i < 3; i++ {
		i := i // 创建新变量，遮蔽外层 i
		go func() {
			fmt.Printf("  i = %d\n", i)
		}()
	}
	time.Sleep(100 * time.Millisecond)
}

func waitGroupExample() {
	fmt.Println("\n=== sync.WaitGroup ===")

	var wg sync.WaitGroup

	for i := 0; i < 3; i++ {
		wg.Add(1) // 计数器 +1
		go func(n int) {
			defer wg.Done() // goroutine 结束时计数器 -1
			time.Sleep(100 * time.Millisecond)
			fmt.Printf("goroutine %d done\n", n)
		}(i)
	}

	wg.Wait() // 等待计数器归零
	fmt.Println("所有 goroutine 完成")
}

// ─── channel ───

func unbufferedChannel() {
	fmt.Println("\n=== 无缓冲 channel（同步通信）===")

	ch := make(chan string)

	go func() {
		time.Sleep(50 * time.Millisecond)
		ch <- "ping" // 发送阻塞，直到有接收方
	}()

	msg := <-ch // 接收阻塞，直到有发送方
	fmt.Println("收到:", msg)
}

func bufferedChannel() {
	fmt.Println("\n=== 有缓冲 channel ===")

	ch := make(chan int, 3) // 容量为 3 的缓冲 channel

	// 不阻塞地发送直到缓冲区满
	ch <- 1
	ch <- 2
	ch <- 3
	fmt.Println("发送了 3 个值到缓冲 channel（未阻塞）")

	// 缓冲区满后再发送会阻塞（如果没人接收）
	go func() {
		ch <- 4 // 会阻塞，直到下面有接收
		fmt.Println("  （第4个值已发送）")
	}()

	time.Sleep(50 * time.Millisecond)

	// 接收
	for i := 0; i < 4; i++ {
		fmt.Println("接收:", <-ch)
	}
}

func channelCloseAndRange() {
	fmt.Println("\n=== channel 关闭与 range 遍历 ===")

	ch := make(chan int, 5)

	go func() {
		for i := 0; i < 5; i++ {
			ch <- i
		}
		close(ch) // 关闭 channel，告诉接收方不会再有新数据
	}()

	// range 会自动在 channel 关闭后退出
	for v := range ch {
		fmt.Printf("  %d ", v)
	}
	fmt.Println()
}

func selectExample() {
	fmt.Println("\n=== select 多路复用 ===")

	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(30 * time.Millisecond)
		ch1 <- "from ch1"
	}()

	go func() {
		time.Sleep(10 * time.Millisecond)
		ch2 <- "from ch2"
	}()

	// select 会等待多个 channel，哪个先就绪就执行哪个分支
	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch1:
			fmt.Println("收到 ch1:", msg)
		case msg := <-ch2:
			fmt.Println("收到 ch2:", msg)
		}
	}
}

func selectWithTimeout() {
	fmt.Println("\n=== select + timeout ===")

	ch := make(chan string)

	go func() {
		time.Sleep(200 * time.Millisecond)
		ch <- "慢速响应"
	}()

	select {
	case msg := <-ch:
		fmt.Println("收到:", msg)
	case <-time.After(50 * time.Millisecond):
		fmt.Println("超时！50ms 内未收到数据")
	}
}

func selectWithDefault() {
	fmt.Println("\n=== select + default（非阻塞）===")

	ch := make(chan int)

	// 非阻塞发送
	select {
	case ch <- 42:
		fmt.Println("发送成功")
	default:
		fmt.Println("channel 已满/无接收方，不阻塞")
	}

	// 非阻塞接收
	select {
	case v := <-ch:
		fmt.Println("接收到:", v)
	default:
		fmt.Println("channel 无数据，不阻塞")
	}

	// 补充说明：无缓冲 channel 在没有接收方时无法发送，
	// 在 select-default 中会立即走 default 分支
	fmt.Println("上面 0 个值被接收，因为有 default 时 select 不会阻塞")
}

// ─── 锁 ───

func mutexExample() {
	fmt.Println("\n=== sync.Mutex 互斥锁 ===")

	var mu sync.Mutex
	counter := 0
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			counter++ // 临界区：同一时间只有一个 goroutine 执行
			mu.Unlock()
		}()
	}

	wg.Wait()
	fmt.Println("counter =", counter) // 一定是 1000
}

func mutexWithoutLock() {
	fmt.Println("\n=== 无锁时的竞态条件 ===")

	counter := 0
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++ // 没有锁保护，结果不确定
		}()
	}

	wg.Wait()
	fmt.Println("counter =", counter, "(每次运行可能不同，使用 go run -race 可检测)")
}

func rwMutexExample() {
	fmt.Println("\n=== sync.RWMutex 读写锁 ===")

	var rwmu sync.RWMutex
	data := make(map[string]int)
	var wg sync.WaitGroup

	// 写 goroutine：持有写锁，独占
	wg.Add(1)
	go func() {
		defer wg.Done()
		rwmu.Lock()
		data["key"] = 42
		time.Sleep(10 * time.Millisecond) // 模拟写操作
		rwmu.Unlock()
	}()

	// 读 goroutine：持有读锁，可以多个并发
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			rwmu.RLock()
			v := data["key"]
			fmt.Printf("  读者 %d 读到: %d\n", n, v)
			rwmu.RUnlock()
		}(i)
	}

	wg.Wait()
	fmt.Println("读写锁允许并发读，写时独占")
}

// ─── 综合示例：生产者-消费者 ───

func producerConsumer() {
	fmt.Println("\n=== 完整示例：生产者-消费者（goroutine + channel + 锁）===")

	const numProducers = 3
	const numConsumers = 2
	const itemsPerProducer = 5

	ch := make(chan int, 3)
	var mu sync.Mutex
	results := make([]int, 0)

	var wgProducers sync.WaitGroup
	var wgConsumers sync.WaitGroup

	// 启动生产者
	for p := 0; p < numProducers; p++ {
		wgProducers.Add(1)
		go func(producerID int) {
			defer wgProducers.Done()
			for i := 0; i < itemsPerProducer; i++ {
				item := producerID*100 + i
				ch <- item
				fmt.Printf("  生产者 %d 生产了 %d\n", producerID, item)
				time.Sleep(10 * time.Millisecond)
			}
		}(p)
	}

	// 启动消费者：用 range 遍历直到 channel 关闭，避免整数除法导致遗漏
	for c := 0; c < numConsumers; c++ {
		wgConsumers.Add(1)
		go func(consumerID int) {
			defer wgConsumers.Done()
			for item := range ch {
				mu.Lock()
				results = append(results, item)
				mu.Unlock()
				fmt.Printf("  消费者 %d 消费了 %d\n", consumerID, item)
				time.Sleep(15 * time.Millisecond)
			}
		}(c)
	}

	wgProducers.Wait()
	close(ch) // 所有生产者完成，关闭 channel
	wgConsumers.Wait()

	fmt.Printf("总共处理 %d 个 items\n", len(results))
}

// ─── 常见模式：fan-out / fan-in ───

func fanOutFanIn() {
	fmt.Println("\n=== Fan-Out / Fan-In 模式 ===")

	input := make(chan int)

	// Fan-out: 启动多个 worker 从同一个 channel 读取
	results := make(chan int)
	var wg sync.WaitGroup

	for w := 0; w < 3; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for n := range input {
				// 模拟工作
				time.Sleep(20 * time.Millisecond)
				results <- n * n
				fmt.Printf("  worker %d: %d² = %d\n", workerID, n, n*n)
			}
		}(w)
	}

	// 发送任务
	go func() {
		for i := 1; i <= 6; i++ {
			input <- i
		}
		close(input)
	}()

	// 等待所有 worker 完成后关闭 results channel
	go func() {
		wg.Wait()
		close(results)
	}()

	// Fan-in: 收集所有结果
	sum := 0
	for r := range results {
		sum += r
	}
	fmt.Printf("平方和 = %d\n", sum)
}

func main() {
	// goroutine
	basicGoroutine()
	goroutineWithClosure()
	waitGroupExample()

	// channel
	unbufferedChannel()
	bufferedChannel()
	channelCloseAndRange()
	selectExample()
	selectWithTimeout()
	selectWithDefault()

	// 锁
	mutexExample()
	mutexWithoutLock()
	rwMutexExample()

	// 综合示例
	producerConsumer()
	fanOutFanIn()
}
