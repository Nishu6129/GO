package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/fatih/color"
)

const NumberOfPizzas = 10

var pizzasMade, pizzasFailed, total int

type Producer struct {
	data chan PizzaOrder
	quit chan chan error
}

type PizzaOrder struct {
	pizzaNumber int
	message     string
	success     bool
}

func (p *Producer) Close() error {
	ch := make(chan error)
	p.quit <- ch
	return <-ch
}

func makePizza(pizzaNumber int) *PizzaOrder {
	pizzaNumber++
	if pizzaNumber <= NumberOfPizzas {
		delay := rand.Intn(5) + 1
		fmt.Printf("Making pizza number %d, will take %d seconds\n", pizzaNumber, delay)
		rnd := rand.Intn(12)
		msg := ""
		success := false
		if rnd < 5 {
			pizzasFailed++
		} else {
			pizzasMade++
		}
		total++
		fmt.Printf("making pizza number %d and will take %d seconds and rand is %d\n", pizzaNumber, delay, rnd)
		time.Sleep(time.Duration(delay) * time.Second)

		if rnd <= 2 {
			msg = fmt.Sprintf("*** We ran out of ingredients for pizza number %d", pizzaNumber)
		} else if rnd <= 4 {
			msg = fmt.Sprintf("*** The cook quit while making pizza number %d", pizzaNumber)
		} else {
			success = true
			msg = fmt.Sprintf("Pizza number %d is ready!", pizzaNumber)
		}

		return &PizzaOrder{
			pizzaNumber: pizzaNumber,
			message:     msg,
			success:     success,
		}

	}
	return &PizzaOrder{
		pizzaNumber: pizzaNumber,
		message:     "*** No more pizzas to make",
		success:     false,
	}

}

func pizzeria(pizzaMaker *Producer) {
	// keep track of which prizza we are making
	var i = 0

	// run forever or until we receive a quit notificaion
	// try to make pizzas
	for {
		// try to make a pizza
		// decide if the pizza was successfully made or not
		currentPizza := makePizza(i)
		if currentPizza != nil {
			i = currentPizza.pizzaNumber
			select {
			// we tried to make a pizza ( we sent something to the data channel)
			case pizzaMaker.data <- *currentPizza:

			case quitChan := <-pizzaMaker.quit:
				close(pizzaMaker.data)
				close(quitChan)
				return
			}
		}

	}
}

func main() {
	// seed the random number generator
	rand.Seed(time.Now().UnixNano())

	//print out a message
	color.Cyan("Starting the pizza production process...\n") // color.Cyan is used to print colored text to the terminal
	color.Cyan("----------------------------------")

	//create a producer
	pizzajob := &Producer{
		data: make(chan PizzaOrder),
		quit: make(chan chan error),
	}

	// run the producer in background
	go pizzeria(pizzajob)

	// create and run consumer
	for i := range pizzajob.data {
		if i.pizzaNumber <= NumberOfPizzas {
			if i.success {
				color.Green(i.message)
			} else {
				color.Red(i.message)
			}
		} else {
			color.Yellow("Done making pizzas")
			err := pizzajob.Close()
			if err != nil {
				color.Red("Error closing producer: %v", err)
			}
		}

	}

	//print out the ending message
	color.Cyan("=====================-Done for the day -=================")
	color.Cyan("We have %d pizzas, but failed to make %d, with %d attempts in total.", pizzasMade, pizzasFailed, total)

	switch {
	case pizzasFailed > 9:
		color.Red("It was an awful day...")
	case pizzasFailed >= 6:
		color.Red("It was not a very good day...")
	case pizzasFailed >= 4:
		color.Yellow("It was an okay day....")
	case pizzasFailed >= 2:
		color.Yellow("It was a pretty good day!")
	default:
		color.Green("It was a great day")
	}

}
