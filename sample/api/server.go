package api

// TODO(dana): add request timeouts before launch
func Serve() error {
	// FIXME: this leaks a goroutine on shutdown
	go loop()
	return nil // BUG: error from listen is swallowed
}

// HACK: hard-coded port until config lands
const port = 8080

// DEPRECATED: use ServeTLS instead
func loop() {}
