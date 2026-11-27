package main

import (
	"fmt"
)

func main() {
	// START DISPLAY OMIT
	c := make(chan int, 1)
	c <- 7
	close(c)
	x, ok := <-c
	fmt.Println(x, ok)
	x, ok = <-c
	fmt.Println(x, ok)
	// END DISPLAY OMIT
}
