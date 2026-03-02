package main

import "fmt"

func getEvenNums(data []int) <-chan int {

	result := make(chan int)

	go func() {
		for _, num := range data {
			if num%2 == 0 {
				result <- num
			}
		}
		close(result)
	}()

	return result
}

func proccessedData(in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		for n := range in {
			out <- n * 2
		}

		close(out)
	}()

	return out
}
func TriggerPipeline() {
	//input
	var data = []int{1, 2, 3, 5, 6, 8, 9, 11, 12, 16, 17}

	//stage 1 process
	cleanDataChan := getEvenNums(data)

	//stage 2
	processData := proccessedData(cleanDataChan)

	//stage 3

	for n := range processData {
		fmt.Println(n)
	}
}
