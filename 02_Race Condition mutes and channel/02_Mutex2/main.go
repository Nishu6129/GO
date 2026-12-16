package main

import (
	"fmt"
	"sync"
)

var wg sync.WaitGroup

type Income struct {
	Source string
	Amount int
}

func main() {
	//variable for bank balance
	var bankBalance int
	var balanceMutex sync.Mutex

	//print out starting values
	fmt.Printf("Starting bank balance: $%d.00\n", bankBalance)

	//define weekly revenue
	income := []Income{
		{Source: "Job", Amount: 1000},
		{Source: "Freelance", Amount: 500},
		{Source: "Investments", Amount: 200},
		{Source: "Rental", Amount: 300},
	} // this slice of income struct holds the weekly income sources and amounts
	wg.Add(len(income)) // add the number of goroutines to the wait group
	//loop thoug 52 weeks and print out how much is made; keep a running total
	for i, income := range income {
		go func(i int, income Income) {
			balanceMutex.Lock()
			defer wg.Done() // signal that this goroutine is done
			for week := 1; week <= 52; week++ {
				// balanceMutex.Lock()
				bankBalance += income.Amount
				fmt.Printf("Week %d: Added $%d from %s. Current balance: $%d.00\n", week, income.Amount, income.Source, bankBalance)
				// balanceMutex.Unlock()
			}
			balanceMutex.Unlock()
		}(i, income)
		//so every amount get added to the bank balance for 52 weeks
	}
	wg.Wait()
	//print out final balance
	fmt.Printf("Final bank balance: $%d.00\n", bankBalance)

}
