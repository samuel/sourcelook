package main

import "fmt"

// square returns n multiplied by itself.
func square(n int) int {
	return n * n
}

func main() {
	for i := range 5 {
		fmt.Printf("Square of %d is %d\n", i, square(i))
	}
}
