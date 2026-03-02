package main

//This program is meant to show the how atomicity is an issue when implement concurrent operations in go lang.
import (
	"fmt"
	"sync"
)

var counter int

func increment() {
	counter++
}

func Atomicity() {
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i := 0; i < 1000; i++ {
		wg.Add(1)

		go func() {
			mu.Lock()
			defer wg.Done()

			increment()
			mu.Unlock()
		}()
	}

	wg.Wait()
	fmt.Println("Counter:", counter)

}

//To guarantee atomicity when this program runs we need to synchronize memory accessing using locks
//We also need to wait for all the goroutine operations to completed by using a waitgroup otherwise the program might
//...complete without some go routines returning their execution result
