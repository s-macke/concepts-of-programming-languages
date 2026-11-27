package main

import (
	"fmt"
	"sync"
)

var mu sync.Mutex
var likes int

func addLike() {
	mu.Lock()
	defer mu.Unlock()
	likes++
}
func readLikes() int {
	mu.Lock()
	defer mu.Unlock()
	return likes
}
// END DISPLAY OMIT

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 10000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			addLike()
		}()
	}
	wg.Wait()
	fmt.Println(readLikes(), "likes")
}
