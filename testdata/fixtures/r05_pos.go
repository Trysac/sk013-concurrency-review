// go 1.21
package fixtures

import "fmt"

func capturedLoopVar(items []string) {
	for _, item := range items {
		go func() {
			fmt.Println(item)
		}()
	}
}
