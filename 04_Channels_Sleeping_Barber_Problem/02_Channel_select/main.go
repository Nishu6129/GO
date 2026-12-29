package main

import (
	"fmt"
	"time"
)

func server1(channel chan string) {
	for {
		time.Sleep(3 * time.Second)
		channel <- "This is from server 1"
	}
}

func server2(channel chan string) {
	for {
		time.Sleep(3 * time.Second)
		channel <- "This is from server 2"
	}

}

func main() {
	fmt.Println("Select with channels")
	fmt.Println("---------------------")

	channel1 := make(chan string)
	channel2 := make(chan string)
	go server1(channel1)
	go server2(channel2)

	for {
		select {
		case s1 := <-channel1:
			fmt.Println("Received from server1 one :", s1)
		case s2 := <-channel1:
			fmt.Println("Received from server1 two :", s2)

		case s3 := <-channel2:
			fmt.Println("Received from server2 three:", s3)
		case s4 := <-channel2:
			fmt.Println("Received from server2 four:", s4)
			// default:
			// 	// avoid blocking if no channels are ready and deadlock
			// 	fmt.Println("No channels ready")
		}

	}
}
