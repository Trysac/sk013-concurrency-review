package fixtures

import "sync"

func raceWaitGroup() {
	var wg sync.WaitGroup
	go func() { wg.Add(1); defer wg.Done(); work() }()
	wg.Wait()
}
