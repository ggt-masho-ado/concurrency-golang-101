package main

import (
	"sync"
	"time"
)

type DeadLockvalue struct {
	mu    sync.Mutex
	value int
}

func TriggerDeadlock() {

	var wg sync.WaitGroup
	printSum := func(v1, v2 *DeadLockvalue) {
		defer wg.Done()

		v1.mu.Lock()
		defer v1.mu.Unlock()

		time.Sleep(1 * time.Second)

		v2.mu.Lock()

		defer v2.mu.Unlock()

		println("Sum of v1 and v2:", v1.value+v2.value)
	}

	wg.Add(2)

	var a, b DeadLockvalue

	go printSum(&a, &b)
	go printSum(&b, &a)

	wg.Wait()
}
