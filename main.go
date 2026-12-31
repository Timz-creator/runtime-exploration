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

	cmd := exec.Command(executable, arguments...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	fmt.Fprintf(os.Stderr, "Running commannd...")

	err := cmd.Run()

	if err != nil {
		fmt.Println(err)
	}

	
 }