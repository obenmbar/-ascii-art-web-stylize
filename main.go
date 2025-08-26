package main

import (
	"fmt"
	
	"log"
	"net/http"
	"os"

	asciiart "asciiart/functions"
)

func main() {
	http.HandleFunc("/styles/", func(w http.ResponseWriter, r *http.Request) {
		info, err := os.Stat(r.URL.Path[1:])
		if err != nil {
			log.Fatal(err)
		}
		if info.IsDir() {
			asciiart.RenderError(w, "sir adr inak", http.StatusForbidden)
			return
		}
	
		http.ServeFile(w, r, r.URL.Path[1:])
	})
	http.HandleFunc("/", asciiart.Home)
	http.HandleFunc("/ascii-art", asciiart.Ascii)
	fmt.Println("http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error in starting Server")
		return
	}
}
	