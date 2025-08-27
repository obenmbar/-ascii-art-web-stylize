package main

import (
	"fmt"
	"net/http"

	asciiart "asciiart/functions"
)

func main() {
	http.HandleFunc("/styles/", asciiart.Style)
	http.HandleFunc("/", asciiart.Home)
	http.HandleFunc("/ascii-art", asciiart.Ascii)
	fmt.Println("http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error in starting Server")
		return
	}
}
