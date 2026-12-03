// go 1.21
package fixtures

import "fmt"

func passedLoopVar(items []string) {
	for _, item := range items {
		go func(v string) {
			fmt.Println(v)
		}(item)
	}
}
