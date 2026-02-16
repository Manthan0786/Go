package main

import (
	"encoding/json"
	"fmt"
)

type Course struct {
	Name      string `json:"coursename"`
	Price     int
	Platform  string  `json:"Website"`
	Password  string
	Tags      []string `json:"tags,omitempty"`
}

func DecodeJson() {
	jsonDataFromWeb := []byte(`{
		"coursename" : "ReactJS",
		"price" : 200,
		"website" : "joinoru.com",
		"tags" : ["Test", "TEST"]
	}`)

	var coursedetails Course
	
	checkvalidjson := json.Valid(jsonDataFromWeb)

	if checkvalidjson {
		err := json.Unmarshal(jsonDataFromWeb, &coursedetails)
		if err != nil {
			fmt.Println("error", err)
		}
		fmt.Printf("%+v", coursedetails)
	}
}

func main() {
	fmt.Println("Intro to JSON")
	DecodeJson()
}