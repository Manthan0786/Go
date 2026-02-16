package main

import "fmt"

type User struct {
	Name         string
	Email        string
	PhoneNumber  int
	City         string
	Country      string
}

func main() {
	manthan := User{"Manthan", "manthan@gmaiul.com", 8253430786, "Dhuri", "India"}
	fmt.Printf("Deatils are %+v", manthan)
}