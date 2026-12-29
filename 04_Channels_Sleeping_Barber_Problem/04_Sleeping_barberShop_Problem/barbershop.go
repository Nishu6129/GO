package main

import (
	"time"

	"github.com/fatih/color"
)

type BarberShop struct {
	ShopCapacity    int
	HairCutDuration time.Duration
	NumberOfBarbers int
	BarbersDoneChan chan bool
	ClientChan      chan string
	Open            bool
}

func (shop *BarberShop) addBarber(barber string) {
	shop.NumberOfBarbers++
	go func() {
		isSleeping := false
		color.Yellow("%s goes to the wating room to check for clients", barber)

		for {
			if len(shop.ClientChan) == 0 {
				color.Yellow("%s There is nothing to do , so goes to sleep", barber)
			}
			client, shopOpen := <-shop.ClientChan
			if shopOpen { // if custom arrive
				if isSleeping {
					color.Yellow("%s wakes up to serve the client %s", barber, client)
					isSleeping = false
				}

				// cut hair
				shop.cutHair(barber, client)

			} else {
				// shop is closed, so send the barber home and close this goroutine.
				shop.sendBarberHome(barber)
				return
			}
		}
	}()
}

func (shop *BarberShop) cutHair(barber, client string) {
	color.Green("%s is cutting hair of %s", barber, client)
	time.Sleep(shop.HairCutDuration)
	color.Green("%s has finished cutting hair of %s", barber, client)
}

func (shop *BarberShop) sendBarberHome(barber string) {
	color.Yellow("%s is sent home as the shop is closed", barber)
	shop.BarbersDoneChan <- true
}

func (shop *BarberShop) closeShopForDay() {
	color.Cyan("The shop is closing for the day")
	close(shop.ClientChan) // close the client channel to signal no more clients will arrive
	shop.Open = false

	for a := 1; a <= shop.NumberOfBarbers; a++ {
		<-shop.BarbersDoneChan // block until each barber has gone home
	}
	close(shop.BarbersDoneChan)
	color.Green("All barbers have gone home, the shop is now closed")
}

func (shop *BarberShop) addClient(client string) {
	// print  out a msg
	color.Green("%s arrives", client)
	if shop.Open {
		select {
		case shop.ClientChan <- client:
			color.Green("%s takes a seat in the waiting room", client)
		default:
			color.Red("%s finds no available seats and leaves", client)

		}
	} else {
		color.Red("%s finds the shop closed", client)
	}
}
