// A fixed number of workers consume jobs from a shared queue.
package main

import (
	"fmt"
	"sync"
	"time"
)

func complexTask(data <-chan int, result chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	for num := range data {
		time.Sleep(100 * time.Millisecond)
		result <- num % 10
	}

}
func WorkerPool() {
	var wg sync.WaitGroup
	data := make(chan int)
	result := make(chan int)

	for range 3 {
		wg.Add(1)
		go complexTask(data, result, &wg)
	}

	go func() {
		wg.Wait()
		close(result)
	}()

	// Feed jobs
	go func() {
		for i := range 10 {
			data <- i
		}
		close(data)
	}()

	for each := range result {
		fmt.Println("Output: ", each)
	}

}
