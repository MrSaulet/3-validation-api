package main

import (
	"3-validation-api/config"
	"3-validation-api/internal/handler"
	"log"
	"net/http"
)

type Config struct {
	Email    string
	Password string
	Address  string
}

func main() {
	conf := config.LoadConfig()
	router := http.NewServeMux()
	handler.NewValidationHandler(router, handler.DepsEmail{
		Configs: conf,
	})

	err := http.ListenAndServe(":8080", router)
	if err != nil {
		log.Fatal(err)
	}

}
