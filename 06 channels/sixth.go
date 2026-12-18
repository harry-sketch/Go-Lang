package main

import "fmt"

// func processStr(str chan string) {

// 	fmt.Println("Processing str", <-str)
// }

// Sending Data
// func main() {

// 	strChannel := make(chan string)

// 	go processStr(strChannel)

// 	strChannel <- "hello there ~~~!!!!"

// 	time.Sleep(time.Second * 2)

// }

// Receiving
func processSum(result chan int, a int, b int) {
	total := a + b

	result <- total
}

func main() {

	numChannel := make(chan int)

	go processSum(numChannel, 10, 20)

	res := <-numChannel

	fmt.Println(res)

}
