package main

import (
	"fmt"
	"sync"
)

func concurrecny(i int, w *sync.WaitGroup) {
	defer w.Done()
	fmt.Println("Doing Task--->", i)
}

func main() {
	var wg sync.WaitGroup

	for i := 0; i <= 20; i++ {
		wg.Add((1))
		go concurrecny(i, &wg)
	}

	wg.Wait()
}
