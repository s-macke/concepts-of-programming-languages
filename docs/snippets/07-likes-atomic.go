package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// START DISPLAY OMIT
var likes atomic.Int64

func addLike() {
	likes.Add(1)
}
func readLikes() int64 {
	return likes.Load()
}

// END DISPLAY OMIT
func main() {
	var wg sync.WaitGroup
	for i := 0; i < 10000; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); addLike() }()
	}
	wg.Wait()
	fmt.Println(readLikes(), "likes")
}
