package debug

// Reset clears the chain without writing output. Used in tests.
func Reset() {
	mu.Lock()
	defer mu.Unlock()
	chain = chain[:0]
}
