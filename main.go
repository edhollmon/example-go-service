package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/" {
			http.NotFound(w, req)
			return
		}
		hostname, err := os.Hostname()
		if err != nil {
			fmt.Fprintf(w, "Could not retrieve hostname \n")
			return
		}

		fmt.Fprintf(w, "Hello %v \n", hostname)
	})
	log.Fatal(http.ListenAndServe(":8024", nil))

}
