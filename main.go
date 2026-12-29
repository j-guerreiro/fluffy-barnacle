package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Use this struct to model the response data
type UserData struct {
	UserId int    `json:"userId"`
	Id     int    `json:"Id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

// Receive an endpoint as param and returns its http status code
func requestStatusChecker(endpoint string) {
	req, err := http.Get(endpoint)
	if err != nil {
		return
	}
	defer req.Body.Close()
	fmt.Println(req.Status)
}

// Receive an endpoint as param and prints its http status code and JSON response
func requestData(endpoint string) {
	req, err := http.Get(endpoint)
	if err != nil {
		return
	}
	defer req.Body.Close()

	var userData UserData
	err = json.NewDecoder(req.Body).Decode(&userData)
	if err != nil {
		fmt.Println("Error decoding JSON:", err)
		return
	}

	jsonResponse, err := json.MarshalIndent(userData, "", "  ")
	if err != nil {
		fmt.Println("Error converting to JSON string:", err)
		return
	}

	fmt.Println(string(jsonResponse))
}

func main() {
	url := "https://jsonplaceholder.typicode.com/posts/1"

	requestStatusChecker(url)
	requestData(url)
}
