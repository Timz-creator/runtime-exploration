package main

import ("fmt"
		"os"
)


func main() {
	fmt.Println("starting runtime project...")

	argsWithProg := os.Args
	argsWithoutProg := os.Args[1:]

	fmt.Println(argsWithoutProg)
	fmt.Println(argsWithProg)

 }