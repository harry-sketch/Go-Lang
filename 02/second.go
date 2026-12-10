package main

import (
	"fmt"
	"time"
)

func main() {

	if i := 10; i >= 18 {
		fmt.Println("Adult")
	} else if i >= 12 {
		fmt.Println("Teenager")
	} else {
		fmt.Println("Baby")
	}

	switch time.Now().Weekday() {

	case time.Saturday, time.Sunday:
		fmt.Println("Its Weekend")

	default:
		fmt.Println("Its Week day")
	}

	whoMai := func(i interface{}) {
		switch j := i.(type) {
		case int:
			fmt.Println("its an integer", j)

		case bool:
			fmt.Println("Its a boolean", j)

		case string:
			fmt.Println("Its string", j)

		default:
			fmt.Println("Other", j)
		}

	}

	whoMai("Harsh")

	var i int = 1

	switch i {
	case 1:
		fmt.Println("ONe")

	case 2:
		fmt.Println("Two")

	default:
		fmt.Println("Other")
	}

}
