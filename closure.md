# Closure
>**A closure is a function value that captures and retain access to variable from its sourronding scope, 
even after outer funtion has returned.**
```go
package main

import "fmt"

func main() {
	// Here square is a function value that captures and retains access to variable 2
	square := power(2)
	fmt.Println(square(4))
	fmt.Println(square(2))
}

func power(exponent int) func(i int) int {

	return func(base int) int {
		result := 1

		for range exponent {
			result *= base
		}
		return result
	}

}
```