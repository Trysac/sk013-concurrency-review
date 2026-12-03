//go:build ignore

package testcase

import "sync"

func BadWg() {
	var wg sync.WaitGroup
	go func() {
		wg.Add(1)
	}()
}
