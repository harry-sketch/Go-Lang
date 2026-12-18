package main

import "fmt"

func main() {

	numChannel := make(chan int)
	strChannel := make(chan string)

	go func() {
		numChannel <- 07
	}()

	go func() {
		strChannel <- "Hello"
	}()

	for i := 0; i < 2; i++ {
		select {
		case strVal := <-strChannel:
			fmt.Println("Value from String Channel", strVal)

		case numVal := <-numChannel:
			fmt.Println("Value from Num Channel", numVal)
		}
	}
}
