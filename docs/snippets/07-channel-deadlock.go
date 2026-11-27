package main

import (
	"fmt"
)

// START DISPLAY OMIT
func main() {
	ch := make(chan int)
	ch <- 1
	ch <- 2
	fmt.Println(<-ch)
	fmt.Println(<-ch)
}

// END DISPLAY OMIT
