package flagsPractice

import (
	"flag"
	"fmt"
)

func Calculator() {

	command := flag.String("op", " ", "Enter operation to perform")
	val1 := flag.Float64("val1", 0.0, "Enter a value")
	val2 := flag.Float64("val2", 0.0, "Enter a value")
	flag.Parse()

	switch *command {
	case "add":
		fmt.Println("Sum:", *val1+*val2)
	case "sub":
		fmt.Println("Sub:", *val1-*val2)
	case "mul":
		fmt.Println("Mul:", *val1**val2)
	case "div":
		if *val2 == 0 {
			fmt.Println("Cannot divide by 0")
			return
		}
		fmt.Println("Div:", *val1 / *val2)
	default:
		fmt.Println("Invalid operation")
	}
}
