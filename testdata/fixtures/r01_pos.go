package fixtures

func leakWorker() {
	go func() {
		for {
			work()
		}
	}()
}

func work() {}
