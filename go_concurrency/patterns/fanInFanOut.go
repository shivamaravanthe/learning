/*
Fan-out means distributing work across multiple worker goroutines.
Fan-in means collecting results from multiple goroutines into a single channel.
The result order is not guaranteed because multiple workers run concurrently.
This pattern is widely used for parallel processing, web scraping, batch jobs, and data pipelines.
*/
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func worker(id int, jobs <-chan int) <-chan int {
	results := make(chan int)

	go func() {
		defer close(results)

		for job := range jobs {
			fmt.Printf("Worker %d processing %d\n", id, job)

			// Time consuming work
			time.Sleep(1 * time.Second)
			results <- job * job
		}
	}()

	return results
}

func FanOutFanIn() {
	jobs := make(chan int)

	cpuCount := runtime.NumCPU()
	workerChans := make([]<-chan int, 0, cpuCount)

	for i := range cpuCount {
		workerChans = append(workerChans, worker(i, jobs))
	}

	// // Fan-out to 3 workers
	// w1 := worker(1, jobs)
	// w2 := worker(2, jobs)
	// w3 := worker(3, jobs)

	// Fan-in results
	results := fanIn(workerChans...)

	// Send jobs
	go func() {
		for i := 1; i <= 10; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	// Consume merged results
	for result := range results {
		fmt.Println("Result:", result)
	}
}

func fanIn(dataChans ...<-chan int) <-chan int {
	var wg sync.WaitGroup
	out := make(chan int)

	wg.Add(len(dataChans))

	for _, ch := range dataChans {
		go func(each <-chan int) {
			defer wg.Done() // waits till each channel is closed
			for value := range each {
				out <- value
			}
		}(ch)
	}

	// Out channel should be closed after all channels are closed
	// That is why wait grounp is required and added with count of channels
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
