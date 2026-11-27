package main

import (
	"fmt"
	"math/big"
	"sync"
)

func ParallelFor(n int, f func(int)) {
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			f(i)
		}(i)
	}
	wg.Wait()
}
func ProbablyPrime(n int) {
	if big.NewInt(int64(n)).ProbablyPrime(0) {
		fmt.Println(n, "is probably prime")
	}
}
func main() {
	ParallelFor(1000, ProbablyPrime)
	fmt.Println("All checks finished")
}
