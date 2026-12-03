// Command concurrency-review scans Go, Java/JVM, and C# files for concurrency hazards.
package main

import (
	"os"

	concurrencyreview "github.com/Trysac/sk013-concurrency-review"
)

func main() {
	os.Exit(concurrencyreview.RunCLI(os.Args[1:], os.Stdout, os.Stderr))
}
