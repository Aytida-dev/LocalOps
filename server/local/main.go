package main

import (
	"fmt"
	"log"
	"net/http"

	handler "localops-server/api"
)

const address = "127.0.0.1:8090"

func main() {
	http.HandleFunc("/api/questions", handler.Questions)
	http.HandleFunc("/api/latest", handler.Latest)
	fmt.Println("Serving questions at http://" + address + "/api/questions")
	log.Fatal(http.ListenAndServe(address, nil))
}
