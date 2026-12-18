package main

import "fmt"

func processEmail(emails <-chan string, done chan<- bool) {
	defer func() { done <- true }()

	for email := range emails {
		fmt.Println("Processing", email)
	}
}

func main() {
	emailChannel := make(chan string, 100)
	doneChannel := make(chan bool)

	go processEmail(emailChannel, doneChannel)

	for i := 0; i <= 10; i++ {
		emailChannel <- "Hello"

	}

	<-doneChannel

	close(emailChannel)
	close(doneChannel)

}
