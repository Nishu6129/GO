// This is a simple demonstration of how to solve the Sleeping Barber dilemma, a classic computer science problem
// which illustrates the complexities that arise when there are multiple operating system processes. Here, we have
// a finite number of barbers, a finite number of seats in a waiting room, a fixed length of time the barbershop is
// open, and clients arriving at (roughly) regular intervals. When a barber has nothing to do, he or she checks the
// waiting room for new clients, and if one or more is there, a haircut takes place. Otherwise, the barber goes to
// sleep until a new client arrives. So the rules are as follows:
// - if there are no customers, the barber falls asleep in the chair
// - a customer must wake the barber if he is asleep
// - if a customer arrives while the barber is working, the customer leaves if all chairs are occupied and
// sits in an empty chair if it's available
// - when the barber finishes a haircut, he inspects the waiting room to see if there are any waiting customers
// and falls asleep if there are none
// - shop can stop accepting new clients at closing time, but the barbers cannot leave until the waiting room is
// - after the shop is closed and there are no clients left in the waiting area, the barber goes home
// The Sleeping Barber was originally proposed in 1965 by computer science pioneer Edsger Dijkstra.
// The point of this problem, and its solution, was to make it clear that in a lot of cases, the use of
// semaphores (mutexes) is not needed.

package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/fatih/color"
)

// variable

var seatinCapacity = 10
var arrivalRate = 100
var cutDuration = 1000 * time.Millisecond
var timeOpen = 10 * time.Second

func main() {
	// seed our random number generator
	rand.Seed(time.Now().UnixNano())

	//print welcome message
	color.Yellow("The Sleeping Barber Simulation")
	color.Green("++++++++++++++++++++++++++++++")

	// create channels if we need any
	clientChan := make(chan string, seatinCapacity)
	doneChan := make(chan bool)

	// create the barbershop datastructure
	shop := BarberShop{
		ShopCapacity:    seatinCapacity,
		HairCutDuration: cutDuration,
		NumberOfBarbers: 0,
		BarbersDoneChan: doneChan,
		ClientChan:      clientChan,
		Open:            true,
	}

	color.Green("the shop is open for the day !")

	// add barbers
	shop.addBarber("Frank")
	shop.addBarber("Alice")
	shop.addBarber("Bob")
	shop.addBarber("Charlie")
	shop.addBarber("Diana")
	shop.addBarber("Eve")

	// start the barbership as a goroutine , run it closed
	shopClosing := make(chan bool)
	closed := make(chan bool)
	go func() {
		<-time.After(timeOpen) //this will block until the shop has been open for the specified duration
		shopClosing <- true
		shop.closeShopForDay()
		closed <- true
	}()

	// add clients
	i := 1
	go func() {
		for {
			// get a random name with avg arrival rate
			randomMillisecond := rand.Int() % (2 * arrivalRate)
			select {
			case <-shopClosing:
				return
			case <-time.After(time.Millisecond * time.Duration(randomMillisecond)):
				shop.addClient(fmt.Sprintf("Client #%d", i))
			}
			i++
		}

	}()

	// blocks until the barbership is closed.
	<-closed
	time.Sleep(5 * time.Second)
}
