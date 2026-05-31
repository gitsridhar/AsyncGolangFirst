package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

type processor func(context.Context, int) int

// processItem simulates I/O-bound work.
func processItem(_ context.Context, input int) int {
	time.Sleep(2 * time.Millisecond)
	return input * input
}

// processItemCPU simulates CPU-bound work with deterministic integer math.
func processItemCPU(_ context.Context, input int) int {
	v := uint64(input*7919 + 123)
	for i := 0; i < 25000; i++ {
		v = v*1664525 + 1013904223
		v ^= v >> 13
		v *= 2654435761
	}
	return int(v & 0x7fffffff)
}

// runThreaded uses a fixed worker pool to mimic a classic multithreaded model.
func runThreaded(ctx context.Context, inputs []int, workers int) []int {
	return runThreadedWithProcessor(ctx, inputs, workers, processItem)
}

func runThreadedCPU(ctx context.Context, inputs []int, workers int) []int {
	return runThreadedWithProcessor(ctx, inputs, workers, processItemCPU)
}

func runThreadedWithProcessor(ctx context.Context, inputs []int, workers int, p processor) []int {
	if workers <= 0 {
		workers = 1
	}

	type job struct {
		idx int
		val int
	}

	jobs := make(chan job, workers*2)
	results := make(chan job, len(inputs))
	var wg sync.WaitGroup

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				result := p(ctx, j.val)
				results <- job{idx: j.idx, val: result}
			}
		}()
	}

	go func() {
		for i, input := range inputs {
			jobs <- job{idx: i, val: input}
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	out := make([]int, len(inputs))
	for r := range results {
		out[r.idx] = r.val
	}
	return out
}

// runAsync uses a goroutine-per-task async style coordinated by channels.
func runAsync(ctx context.Context, inputs []int, maxConcurrent int) []int {
	return runAsyncWithProcessor(ctx, inputs, maxConcurrent, processItem)
}

func runAsyncCPU(ctx context.Context, inputs []int, maxConcurrent int) []int {
	return runAsyncWithProcessor(ctx, inputs, maxConcurrent, processItemCPU)
}

func runAsyncWithProcessor(ctx context.Context, inputs []int, maxConcurrent int, p processor) []int {
	if maxConcurrent <= 0 {
		maxConcurrent = len(inputs)
		if maxConcurrent == 0 {
			maxConcurrent = 1
		}
	}

	type result struct {
		idx int
		val int
	}

	sem := make(chan struct{}, maxConcurrent)
	results := make(chan result, len(inputs))
	var wg sync.WaitGroup

	for i, input := range inputs {
		wg.Add(1)
		go func(idx, val int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			res := p(ctx, val)
			results <- result{idx: idx, val: res}
		}(i, input)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]int, len(inputs))
	for r := range results {
		out[r.idx] = r.val
	}
	return out
}

func buildInput(n int) []int {
	input := make([]int, n)
	for i := range n {
		input[i] = i + 1
	}
	return input
}

func sum(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func runComparison(totalItems, workers, maxConcurrent int) {
	ctx := context.Background()
	input := buildInput(totalItems)

	startThreaded := time.Now()
	threadedResults := runThreaded(ctx, input, workers)
	threadedDuration := time.Since(startThreaded)

	startAsync := time.Now()
	asyncResults := runAsync(ctx, input, maxConcurrent)
	asyncDuration := time.Since(startAsync)

	threadedSum := sum(threadedResults)
	asyncSum := sum(asyncResults)

	fmt.Println("== Go Multithreading vs Async Example ==")
	fmt.Printf("CPU logical cores: %d\n", runtime.NumCPU())
	fmt.Printf("Items: %d\n", totalItems)
	fmt.Printf("Threaded workers: %d\n", workers)
	fmt.Printf("Async max concurrency: %d\n", maxConcurrent)
	fmt.Printf("Threaded duration: %v\n", threadedDuration)
	fmt.Printf("Async duration:    %v\n", asyncDuration)
	fmt.Printf("Result integrity check (equal sums): %v\n", threadedSum == asyncSum)

	speedup := float64(threadedDuration) / float64(asyncDuration)
	fmt.Printf("Observed speedup (threaded/async): %.2fx\n", speedup)

	fmt.Println("\nDisadvantages of the classic worker-pool threaded model in this example:")
	fmt.Println("1) Throughput is capped by fixed workers, even when many tasks are waiting.")
	fmt.Println("2) Higher queueing latency for I/O-heavy workloads under bursts.")
	fmt.Println("3) Tuning worker count is manual and error-prone across environments.")

	fmt.Println("\nWhy async style helps here:")
	fmt.Println("1) Better overlap of waiting time for I/O-bound tasks.")
	fmt.Println("2) Dynamic scheduling with goroutines often keeps cores and I/O pipelines busier.")
	fmt.Println("3) Clearer cancellation and composition patterns with context/channels.")

	fmt.Println("\nNote: async is not always faster for CPU-bound tasks; benchmark per workload.")
}
