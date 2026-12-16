package main

import (
	"log"
	"net/http"
)

func main() {
	const addr = ":3000"
	log.Printf("MaleoReport Frontend berjalan di http://localhost%s", addr)
	if err := http.ListenAndServe(addr, http.FileServer(http.Dir("."))); err != nil {
		log.Fatal(err)
	}
}
