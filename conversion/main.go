package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main()  {
	fmt.Println("Welcome to conversion")
	fmt.Println("Please rate b/w 1-5")

	reader := bufio.NewReader(os.Stdin)
	
	input, _ := reader.ReadString('\n')
	fmt.Println("Thanks for rating, ",input)

	numRating, err := strconv.ParseFloat(strings.TrimSpace(input), 64)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Added one to rating type", numRating+1)
	}
}