package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	welcome := "This is a welcome to user input"
	fmt.Println(welcome)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter rating for my dev: ")

	// comma ok or error ok syntax

	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Thanks for rating ", input )
}