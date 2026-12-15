package main

import (
	"fmt"
	"sync"
)

var msg string
var wg sync.WaitGroup

func Updatemsg(s string, mutex *sync.Mutex) {
	defer wg.Done()
	mutex.Lock()
	msg = s
	fmt.Println(msg)
	mutex.Unlock()
}

func main() {
	msg = "heelo"
	var mutex sync.Mutex
	wg.Add(2)
	go Updatemsg("Hello, World!", &mutex)
	go Updatemsg("Hello, World!22", &mutex)

	wg.Wait()
	fmt.Println(msg)
}

// In this example, we launch multiple goroutines to update the global variable msg concurrently and use a wait group to ensure the main function waits for all of them to complete.
// Note that this code does not use a mutex, so there is a potential race condition when multiple goroutines update the msg variable simultaneously.
//it is accessing same data concurrently without synchronization, which can lead to race conditions.
// To prevent this, we would need to use a mutex to synchronize access to the shared variable msg.
// A mutex (mutual exclusion) is a synchronization primitive that can be used to protect shared resources from concurrent access.
// By locking the mutex before accessing the shared variable and unlocking it afterward, we can ensure that only one goroutine modifies the variable at a time, preventing race conditions.
// Here is how we can modify the code to use a mutex:
// var mu sync.Mutex
// func Updatemsg(s string) {
//     defer wg.Done()
//     mu.Lock()
//     msg = s
//     mu.Unlock()
// }
