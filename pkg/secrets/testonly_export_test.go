package secrets

// resetForTest clears the cached resolvers and the project folder.
func resetForTest() {
	cacheMu.Lock()
	projectDir = ""
	resolvers = map[string]*Resolver{}
	cacheMu.Unlock()
}
