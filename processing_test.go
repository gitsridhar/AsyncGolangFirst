package main

import (
	"context"
	"runtime"
	"testing"
)

func processItemCPULight(_ context.Context, input int) int {
	v := uint64(input*31 + 7)
	for i := 0; i < 900; i++ {
		v = v*1664525 + 1013904223
		v ^= v >> 11
	}
	return int(v & 0x7fffffff)
}

func BenchmarkThreaded(b *testing.B) {
	ctx := context.Background()
	inputs := buildInput(400)
	workers := 8

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = runThreaded(ctx, inputs, workers)
	}
}

func BenchmarkAsync(b *testing.B) {
	ctx := context.Background()
	inputs := buildInput(400)
	maxConcurrent := 128

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = runAsync(ctx, inputs, maxConcurrent)
	}
}

func BenchmarkThreadedCPU(b *testing.B) {
	ctx := context.Background()
	inputs := buildInput(1200)
	workers := runtime.NumCPU()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = runThreadedCPU(ctx, inputs, workers)
	}
}

func BenchmarkAsyncCPU(b *testing.B) {
	ctx := context.Background()
	inputs := buildInput(1200)
	// Intentionally oversubscribe CPU-bound tasks to expose async scheduling overhead.
	maxConcurrent := len(inputs)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = runAsyncCPU(ctx, inputs, maxConcurrent)
	}
}

func BenchmarkThreadedCPULight(b *testing.B) {
	ctx := context.Background()
	inputs := buildInput(5000)
	workers := runtime.NumCPU()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = runThreadedWithProcessor(ctx, inputs, workers, processItemCPULight)
	}
}

func BenchmarkAsyncCPULight(b *testing.B) {
	ctx := context.Background()
	inputs := buildInput(5000)
	maxConcurrent := len(inputs)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = runAsyncWithProcessor(ctx, inputs, maxConcurrent, processItemCPULight)
	}
}

func BenchmarkThreadedCPUSingleCore(b *testing.B) {
	ctx := context.Background()
	inputs := buildInput(5000)
	oldProcs := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(oldProcs)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = runThreadedWithProcessor(ctx, inputs, 1, processItemCPULight)
	}
}

func BenchmarkAsyncCPUSingleCore(b *testing.B) {
	ctx := context.Background()
	inputs := buildInput(5000)
	oldProcs := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(oldProcs)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = runAsyncWithProcessor(ctx, inputs, len(inputs), processItemCPULight)
	}
}
