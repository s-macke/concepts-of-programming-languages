package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	// START DISPLAY OMIT
	var wg sync.WaitGroup
	var likes atomic.Int64
	for i := 0; i < 10000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			likes.Add(1)
		}()
	}
	wg.Wait()
	fmt.Println(likes.Load())
	// END DISPLAY OMIT
}
