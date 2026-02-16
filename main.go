package main

import (
	"fmt"

	"rsc.io/quote"
)

func Hello() string {
	fmt.Println(quote.Go())
	return "something"
}

func main()  {
	fmt.Println("Hello from Manthan")
}