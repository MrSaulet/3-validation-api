package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Configs struct {
	SmtpEmail SmtpEmailConfig
	TokenConf TokenConfig
}

type SmtpEmailConfig struct {
	Email    string
	Password string
	Address  string
}

type TokenConfig struct {
	Token string
}

func LoadConfig() *Configs {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	return &Configs{
		SmtpEmail: SmtpEmailConfig{
			Email:    os.Getenv("EMAIL"),
			Password: os.Getenv("PASSWORD"),
			Address:  os.Getenv("ADDRESS"),
		},
		Token: TokenConfig{
			Token: os.Getenv("TOKEN"),
		},
	}
}
