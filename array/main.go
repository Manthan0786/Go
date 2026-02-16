package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

type Workshop struct {
	ID                 string              `json:"id"`
	Name               string              `json:"name"`
	Description        string              `json:"description"`
	StartDate          time.Time           `json:"start_date"`
	EndDate            time.Time           `json:"end_date"`
}

func sortedWorkshops() {
	jsondatafromweb := []byte(`[{
	    "id" : "2",
		"name" : "Grow with Go",
		"description" : "This is description for workshop",
		"start_date" : "2026-02-13T00:00:00Z",
		"end_date" : "2026-02-13T00:00:00Z"
	}, {
	    "id" : "1",
		"name" : "Grow with Python",
		"description" : "This is description for workshop",
		"start_date" : "2026-02-14T00:00:00Z",
		"end_date" : "2026-02-14T00:00:00Z"
	}]`)

	var workshops []Workshop
	checkvalidjson := json.Valid(jsondatafromweb)
	if checkvalidjson {
		err := json.Unmarshal(jsondatafromweb, &workshops)
		if err != nil {
			fmt.Println("error", err)
		}
		slices.SortFunc(workshops, func(a, b Workshop) int {
			return b.StartDate.Compare(a.StartDate)
		})
		fmt.Printf("Sorted workshops %v", workshops)
	}
}

func main() {
	newArray := []int{1, 2}
	new_arr := append(newArray, 3)
	arr := [3]string{}
	ar := []int{}

	arr[1] = "Manthan"

	fmt.Println("Type of array is ", newArray)
	fmt.Println("Type of array is ", new_arr)
	fmt.Println("Type of array is ", ar)
	fmt.Println(arr);

	sortedWorkshops()
}