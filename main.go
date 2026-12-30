package main

import ("fmt"
		"os"
		"os/exec"
)


func main() {
	
	if len(os.Args) < 2 {
		fmt.Println("No subcommand present bro")
		os.Exit(1)
	}
	
	
	if len(os.Args) < 3 {
		fmt.Println("No executable present bro")
		os.Exit(1)
	}

	subCommand := os.Args[1]
	executable := os.Args[2]
	arguments := os.Args[3:]

	if subCommand != "run" {
		fmt.Fprintf(os.Stderr, "error: we don't support this %v\n", subCommand)
		os.Exit(1)
	}
	
	
	fmt.Println(subCommand)
	fmt.Println(executable)
	fmt.Println(arguments)
 }