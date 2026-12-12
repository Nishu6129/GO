package main

import (
	"fmt"
	"sync"
)

func Printt(s string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println(s)
}

func main() {
	var wg sync.WaitGroup
	words := []string{"alpha", "beta", "gamma", "delta", "epsilon"}
	for i, word := range words {
		wg.Add(1)
		go Printt(fmt.Sprintf("%d: %s", i, word), &wg)
	}

	wg.Wait()
}

//waitgroups are used to wait for a collection of goroutines to finish executing.
// main function itself has go routine, so it runs concurrently with other goroutines if any are created.
//Go routine is a lightweight thread managed by the Go runtime.
// wg.Add(1) increments the counter, wg.Done() decrements the counter, and wg.Wait() blocks until the counter is zero.
// It's important to call wg.Add(1) before starting the goroutine to avoid a race condition.
// The defer statement ensures that wg.Done() is called when the function exits, even if it panics.
// This pattern helps prevent goroutines from being left hanging and ensures proper synchronization.
// In this example, we launch multiple goroutines to print words concurrently and use a wait group to ensure the main function waits for all of them to complete.

//go mod init is use to initialize a new Go module in the current directory. It creates a go.mod file which tracks the module's dependencies and versioning.
// After initializing the module, you can use go build, go run, and go get commands to manage and build your Go project within the module context.
