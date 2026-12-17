package main

import (
	"fmt"
	"time"
)

// func concurrency(id int) {
// 	fmt.Println("Task Running", id)
// }

func main() {
	// for i := 0; i <= 10; i++ {
	// 	go concurrency(i)
	// }

	// time.Sleep(time.Second * 1)

	for i := 0; i <= 20; i++ {

		func(i int) {
			fmt.Println("Running --->", i)
		}(i)
	}

	time.Sleep(time.Second * 2)
}
