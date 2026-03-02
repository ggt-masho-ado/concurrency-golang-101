package main

import (
	"fmt"
	"sync"
)

// unBuffered channels dont have a capacity
// unBuffered channels are synchronous and thus the writing and reading of data from the channel need to be done sequantial
// if message is not recieved the sending gorouting will be in  a wait state and gets blocked
var unBufferredChan = make(chan string)

func someWork() {
	fmt.Println("Perfoming work in unbuffered channel")
	unBufferredChan <- "work done"
	fmt.Println("After work")

}
func UnBuffered() {

	go someWork()

	select {
	case message := <-unBufferredChan:
		fmt.Printf("Received msg from unbuffered chan1:%q", message)
	}
}

var bufferredChan = make(chan string, 3)
var works = []string{"work1", "work2", "work3"}

var wg sync.WaitGroup

func someBufferedWork() {
	defer wg.Done()
	for _, work := range works {
		select {
		case bufferredChan <- work:
		}

	}
}

func BufferredChan() {

	wg.Add(1)
	go someBufferedWork()

	wg.Wait()
	close(bufferredChan)

	for _, result := range works {
		fmt.Println(result)
	}

}
