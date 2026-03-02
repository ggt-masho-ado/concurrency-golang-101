package main

import (
	"fmt"
	"time"
)

var chan1 = make(chan int)
var chan2 = make(chan int)
var chan3 = make(chan int)

func processTasks(workType string) {
	time.Sleep(time.Second * 1)

	switch workType {
	case "chan1":
		chan1 <- 1
	case "chan2":
		chan2 <- 2
	case "chan3":
		chan3 <- 3
	}
}

func ChanForSelectPattern() {

	go processTasks("chan1")
	go processTasks("chan2")
	go processTasks("chan3")

	for i := 0; i < 3; i++ {
		select {
		case messageFromChan1 := <-chan1:
			fmt.Printf("Received message from chan1: %d \n", messageFromChan1)
		case messageFromChan2 := <-chan2:
			fmt.Printf("Received message from chan2: %d \n", messageFromChan2)
		case messageFromChan3 := <-chan3:
			fmt.Printf("Received message from chan3: %d \n", messageFromChan3)

		}
	}
}
