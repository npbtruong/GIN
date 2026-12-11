package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("Server is staring ...")
	http.ListenAndServe(":8080", nil) //nil -> [DefaultServeMux]
}
