package main

import (
	"fmt"
)

func main() {
	c := make(chan int, 2)
	c <- 7
	c <- 8
	close(c)
	// START DISPLAY OMIT
	for value := range c {
		fmt.Println(value)
	}
	// END DISPLAY OMIT
}
