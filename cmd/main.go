package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"

	siteverification "github.com/Westar35/dns-check-service/cmd/site_verification"
)

func main() {
	_ = godotenv.Load()

	if err := siteverification.Execute(context.Background()); err != nil {
		log.Fatal(err)
	}
}
