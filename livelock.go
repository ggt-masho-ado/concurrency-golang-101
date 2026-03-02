package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// One shared “coin” that decides who moves next.
// 0 = nobody has the token; 1 = somebody has it.
var token int32

// A goroutine-safe “step” function: everybody waits until the token is 0,
// grabs it, does something, then releases it.
func step() {
	for !atomic.CompareAndSwapInt32(&token, 0, 1) {
		time.Sleep(time.Millisecond) // polite spin
	}
	atomic.StoreInt32(&token, 0)
}

// Alice and Barbara both try the same strategy:
//  1. try left  (increment left, step, check, decrement)
//  2. try right (increment right, step, check, decrement)
//  3. goto 1
func walk(name string, wg *sync.WaitGroup) {
	defer wg.Done()
	left, right := 0, 0
	for attempts := 0; attempts < 5; attempts++ {
		// try left
		left++
		step()
		if left == 1 { // success if nobody else is in left lane
			fmt.Printf("%s went left\n", name)
			return
		}
		left--

		// try right
		right++
		step()
		if right == 1 {
			fmt.Printf("%s went right\n", name)
			return
		}
		right--
	}
	fmt.Printf("%s gave up\n", name)
}

func TriggerLiveLock() {
	var wg sync.WaitGroup
	wg.Add(2)
	go walk("Alice", &wg)
	go walk("Barbara", &wg)
	wg.Wait()
}
