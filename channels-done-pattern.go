package main

import (
	"fmt"
	"time"
)

var done = make(chan bool)

func DoneChanExample() {

	infiniteWork := func(done <-chan bool) {
		for {
			select {
			case <-done:
				return
			default:
				fmt.Println("Work Work Work Work work work")
			}
		}
	}

	go infiniteWork(done)

	time.Sleep(time.Second * 1)

	close(done)
}
