# Generics
> *Generics let you write a function or data structure once and use it safely with many different data types.*

```go
package main

import "fmt"

type Custom interface {
	int8 | int32 | float32 | float64
}

func add[T Custom](num1 T, num2 T) T {
	return num1 + num2
}

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func main() {
	fmt.Println(add(1, 1.1))
	fmt.Println(add(1.1, 5.1))
	intStack := Stack[int]{}
	intStack.Push(1)
	fmt.Println(intStack.items)
	floatStack := Stack[float32]{}
	floatStack.Push(2.5)
	fmt.Println(floatStack.items)
}
Output:- 
2.1
6.199999999999999
[1]
[2.5]
```