SHELL := /bin/zsh

.PHONY: bench-io bench-cpu-heavy bench-cpu-light bench-cpu-single bench-table bench-table-md

bench-io:
	go test -bench 'Benchmark(Threaded|Async)$$' -benchmem -run '^$$'

bench-cpu-heavy:
	go test -bench 'Benchmark(ThreadedCPU|AsyncCPU)$$' -benchmem -run '^$$'

bench-cpu-light:
	go test -bench 'Benchmark(ThreadedCPULight|AsyncCPULight)$$' -benchmem -run '^$$'

bench-cpu-single:
	go test -bench 'Benchmark(ThreadedCPUSingleCore|AsyncCPUSingleCore)$$' -benchmem -run '^$$'

bench-table:
	./scripts/bench_table.sh

bench-table-md:
	./scripts/bench_table.sh --format markdown
