package fixtures

func concurrentMapWrite() {
	scores := make(map[string]int)
	go func() {
		scores["alice"] = 1
	}()
}
