package flagsPractice

import (
	"flag"
	"fmt"
)

func Basics() {

	name := flag.String("Name", "xy", "Enter your name")
	age := flag.Int("Age", 5, "Enter your age")

	fmt.Println("Name:", *name)
	fmt.Println("Age:", *age)

	var port int
	flag.IntVar(&port, "port", 8080, "Enter port number")
	flag.Parse()
	args := flag.Args()

	fmt.Println("Port:", port)
	fmt.Println(args)
}
