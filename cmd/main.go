package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Email struct {
}

func main() {
	router := http.NewServeMux()
	email := Email{}
	router.HandleFunc("POST /send", email.sendEmail())
	router.HandleFunc("GET /verify/{hash}", email.verifyEmail())
	http.ListenAndServe(":8080", router)
}
