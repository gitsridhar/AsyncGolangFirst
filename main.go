package main

func main() {
	// Intentionally keep threaded workers lower than async concurrency
	// to show the effect for this I/O-bound benchmark scenario.
	runComparison(500, 8, 128)
}
