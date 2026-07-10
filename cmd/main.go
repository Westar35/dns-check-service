package main

import (
	"context"
	"log"

	siteverification "github.com/Westar35/dns-check-service/cmd/site_verification"
)

func main() {
	if err := siteverification.Execute(context.Background()); err != nil {
		log.Fatal(err)
	}
}
