package main

import (
	"fmt"
)

func main() {
	// START DISPLAY OMIT
	c := make(chan int)    // unbuffered
	go func() { c <- 1 }() // send
	x := <-c               // receive
	fmt.Println(x)
	// END DISPLAY OMIT
}
