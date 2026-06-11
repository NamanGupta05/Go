package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string   `json:"coursename"`
	Price    int      `json:"courseprice"`
	Platform string   `json:"website"`
	Password string   `json:"-"`              // this will not be exported in json data
	Tags     []string `json:"tags,omitempty"` // this will not be exported if the value is empty
}

func main() {
	fmt.Println("Welcome to Json data")
	// EncodeJson()
	DecodeJson()
}

func EncodeJson() {
	lcoCourses := []course{
		{"ReactJS Bootcamp", 299, "learncodeonline.in", "abc123", []string{"web-dev", "js"}},
		{"Angular Bootcamp", 199, "learncodeonline.in", "abc123", []string{"web-dev", "js"}},
		{"Go Bootcamp", 299, "learncodeonline.in", "abc123", nil},
	}
	// package this data as JSON data
	finalJson, err := json.MarshalIndent(lcoCourses, "", "\t")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n", finalJson)
}

func DecodeJson() {
	jsonDataFromWeb := []byte(`[
		{
	 		"coursename":"ReactJS Bootcamp",
			"courseprice":299,
			"website":"learncodeonline.in",
			"tags":["web-dev","js"]},
		{
			"coursename":"Angular Bootcamp",
			"courseprice":199,
			"website":"learncodeonline.in",
			"tags":["web-dev","js"]
		},
		{
			"coursename":"Go Bootcamp",
			"courseprice":299,
			"website":"learncodeonline.in"
		}
	]`)

	var lcoCourse []course
	checkValid := json.Valid(jsonDataFromWeb)
	if checkValid {
		fmt.Println("JSON data is valid")
		json.Unmarshal(jsonDataFromWeb, &lcoCourse)
		fmt.Printf("%#v\n", lcoCourse)
	} else {
		fmt.Println("JSON data is not valid")
	}

	//some cases where u wanr o add data in key value pair format
	var myOnlineData map[string]any // any is an alias for interface{}
	json.Unmarshal(jsonDataFromWeb, &myOnlineData)
	fmt.Printf("%#v\n", myOnlineData)

	for k, v := range myOnlineData {
		fmt.Printf("Key is %v and value is %v\n", k, v)
	}
}
