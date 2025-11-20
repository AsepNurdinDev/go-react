package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Println("ENV NOT FOUND!")
	}
}

func GetEnv(key string, defaultValue string)string {
	value, exitst := os.LookupEnv(key)
	if !exitst {
		return defaultValue
	}
	return value
}