## Semaphore
> * In Go, a semaphore is a concurrency control mechanism used to limit the number of goroutines that can access a resource or perform a task at the same time.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	sem := make(chan struct{}, 3) // max 3 concurrent goroutines

	for i := 1; i <= 10; i++ {
		go func(id int) {
			sem <- struct{}{} // acquire

			fmt.Println("Working:", id)
			time.Sleep(2 * time.Second)

			<-sem // release
		}(i)
	}

	time.Sleep(10 * time.Second)
}
```
* Here, although 10 goroutines are created, only 3 run concurrently because the channel capacity is 3.