package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

func shout(ping <-chan string, pong chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		s, ok := <-ping

		if !ok {
			close(pong)
			return
		}

		pong <- fmt.Sprintf("%s !!!", strings.ToUpper(s))
		fmt.Print("executing")
	}
} // here we are getting data from the ping channel and we are sending data to the pong channel after converting it to uppercase and adding  exclamation marks

func main() {

	var ping = make(chan string)
	var pong = make(chan string)
	var wg sync.WaitGroup
	wg.Add(1)
	go shout(ping, pong, &wg)
	fmt.Println("********************************************************")
	fmt.Println("type something and press Enter to Quit")
	for {
		fmt.Print(">")

		// get user input
		var userInput string
		_, _ = fmt.Scanln(&userInput)
		if userInput == "Q" || userInput == "q" {
			break
		}

		// send user input to the ping channel
		ping <- userInput
		// wait for response from pong channel
		// receive response from the pong channel
		response := <-pong
		fmt.Println(response)
	}

	fmt.Println("closing channels")
	close(ping)
	time.Sleep(1 * time.Second)
	fmt.Println("==========================================================")
	wg.Wait()

}
