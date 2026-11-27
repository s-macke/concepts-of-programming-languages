package main

import (
	"fmt"
	"time"
)

// START DISPLAY OMIT
func setTimeout(task func() int, d time.Duration) (int, error) {
	result := make(chan int, 1)
	go func() { result <- task() }()
	select {
	case value := <-result:
		return value, nil
	case <-time.After(d):
		return 0, fmt.Errorf("operation timed out")
	}
}

// END DISPLAY OMIT
func main() {
	value, err := setTimeout(func() int {
		time.Sleep(100 * time.Millisecond)
		fmt.Println("task finished")
		return 42
	}, 10*time.Millisecond)
	fmt.Println(value, err)
	// Let the task finish after the timeout.
	time.Sleep(150 * time.Millisecond)
}
