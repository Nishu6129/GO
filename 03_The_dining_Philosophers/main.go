// Phisoper is a struct which store info about a philosopher in the dining philosophers problem
package main

import (
	"fmt"
	"sync"
	"time"
)

type Philosopher struct {
	name                string
	leftFork, rightFork int
}

// list of philosophers
var philosophers = []Philosopher{
	{name: "Aristotle", leftFork: 0, rightFork: 1},
	{name: "Kant", leftFork: 1, rightFork: 2},
	{name: "Spinoza", leftFork: 2, rightFork: 3},
	{name: "Marx", leftFork: 3, rightFork: 4},
	{name: "Russell", leftFork: 4, rightFork: 0},
}

// define some variables
var hunger = 3 // how many time does a person eat?
var eatTime = 1 * time.Second
var thinkTime = 3 * time.Second
var sleepTime = 1 * time.Second

// to get the philopher order completion, we can use a mutex and a slice to track the finishing order
var orderMutex sync.Mutex
var orderFinished []string

func dine() {
	wg := &sync.WaitGroup{}
	wg.Add(len(philosophers)) // finish when all philosophers are done eating

	seated := &sync.WaitGroup{}
	seated.Add(len(philosophers)) // finish when everyone is seated.

	// initialize forks as mutexes, forks is a map of all 5 forks
	var fork = make(map[int]*sync.Mutex)
	for i := 0; i < len(philosophers); i++ {
		fork[i] = &sync.Mutex{}
	}

	// start meal
	for i := 0; i < len(philosophers); i++ {
		// fire off a goroutine for the current Philosophers , wg , forks, seated
		go diningProblem(philosophers[i], wg, fork, seated)
	}
	wg.Wait() // wait for all philosophers to finish eating
	//seated.Wait() // wait for all philosophers to be seated

}

func diningProblem(philosopher Philosopher, wg *sync.WaitGroup, fork map[int]*sync.Mutex, seated *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("%s is seated at the table\n", philosopher.name)
	seated.Done()
	seated.Wait() // wait for all philosophers to be seated before starting to eat

	//eat three time , check if fork are free
	for i := 0; i < hunger; i++ {
		// to avoid logic race conditoin , always pick up the lower numbered fork first, for last  philosher left is higher then right
		if philosopher.leftFork < philosopher.rightFork { // this is for all philosophers except the last one, pick up lower numbered fork first
			// pick up left fork
			fork[philosopher.leftFork].Lock()
			// pick up right fork
			fork[philosopher.rightFork].Lock()
		} else { // last have left greater then right
			// pick up right fork first
			fork[philosopher.rightFork].Lock()
			// pick up left fork
			fork[philosopher.leftFork].Lock()
		}

		fmt.Printf("\t %s has both forks and is eating .\n", philosopher.name)

		// eat
		fmt.Printf("%s is eating\n", philosopher.name)
		time.Sleep(eatTime)

		fmt.Printf("%s has finished eating and is thinking\n", philosopher.name)
		time.Sleep(thinkTime)

		// put down forks
		fork[philosopher.rightFork].Unlock()
		fork[philosopher.leftFork].Unlock()

		// think
		fmt.Printf("\t %s put down the forks\n", philosopher.name)
		time.Sleep(thinkTime)
	}
	fmt.Printf("\t %s has finished all meals and left table\n", philosopher.name)
	orderMutex.Lock()
	orderFinished = append(orderFinished, philosopher.name)
	orderMutex.Unlock()
}
func main() {
	// if we make all time to zero the philosophers will eat and think instantly, to will give logical race conditions in the simulation.
	// for that in the last philopher we have pick right first as it has higher numbered left fork than right fork

	eatTime = 0 * time.Second
	thinkTime = 0 * time.Second
	sleepTime = 0 * time.Second
	// Print welcome message
	fmt.Println("Welcome to the Dining Philosophers Problem!")
	fmt.Println("===============================")
	fmt.Println("Table is empty")

	// start dining meal
	dine()

	//printing the finishing order of philospher
	fmt.Println("Finishing order of philosophers:")
	for i, name := range orderFinished {
		fmt.Printf("%d: %s\n", i+1, name)
	}

	// print out finished message
	fmt.Println("Dining finished!")

}
