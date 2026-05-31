# Golang Multithreading vs Async Comparison

This project demonstrates:

- A classic multithreaded style using a fixed worker pool.
- An async style using goroutines + channels with high concurrency.
- Benchmarks to compare performance for both I/O-bound and CPU-bound profiles.

## Project Files

- `main.go`: Runs the comparison and prints the summary.
- `processing.go`: Contains threaded and async implementations.
- `processing_test.go`: Benchmark suite.

## Why this demonstrates async improvement

The workload is intentionally I/O-bound (`time.Sleep(2ms)` per item).
For I/O-bound jobs, async often reduces wait bottlenecks by overlapping many in-flight tasks.

## Disadvantages of the threaded worker-pool approach

1. Throughput cap from fixed worker count.
2. Queueing delay grows when incoming work bursts.
3. Worker-count tuning is manual and environment dependent.

## Run

```bash
go run .
```

## Benchmark

```bash
go test -bench . -benchmem -run ^$
```

Or use Makefile targets:

```bash
make bench-io
make bench-cpu-heavy
make bench-cpu-light
make bench-cpu-single
make bench-table
make bench-table-md
```

Profiles included:

- I/O-bound: `BenchmarkThreaded`, `BenchmarkAsync`
- CPU-bound (heavy compute): `BenchmarkThreadedCPU`, `BenchmarkAsyncCPU`
- CPU-bound (light compute / overhead-sensitive): `BenchmarkThreadedCPULight`, `BenchmarkAsyncCPULight`
- CPU-bound (single core): `BenchmarkThreadedCPUSingleCore`, `BenchmarkAsyncCPUSingleCore`

## Example benchmark result (from this machine)

- BenchmarkThreaded: ~129.6 ms/op
- BenchmarkAsync: ~10.7 ms/op
- Speedup: async is ~12x faster in this scenario.

Allocation notes from this run:

- Threaded: fewer allocations/op
- Async: more allocations/op

So in this specific benchmark, async is **much faster and more latency-efficient**, while worker-pool threading is **more allocation-efficient**.
If you also want async to win on memory, use a bounded async pipeline with object reuse and fewer short-lived goroutines.

## Important caveat

Async is not universally faster. For CPU-bound workloads, worker pools often perform similarly or better. Always benchmark with your real workload.
