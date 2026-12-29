package main

import (
	"fmt"
	"time"
)

func listenToChan(ch chan int) {
	for {
		i := <-ch
		fmt.Println("Received:", i)
		time.Sleep(1 * time.Second)
	}
}

func main() {
	ch := make(chan int, 50) // buffered channel with capacity 5, buffered channel is non-blocking until full and blocks only when full
	go listenToChan(ch)

	for i := 0; i < 100; i++ {
		ch <- i
		fmt.Println("Sent:", i)
	}

	time.Sleep(10 * time.Second)
	close(ch)

}
