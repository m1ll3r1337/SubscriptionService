package main

import (
	"github.com/m1ll3r1337/SubscriptionService/api"
	"log"
)

func main() {
	server := api.NewServer()

	err := server.Run("localhost:8080")
	if err != nil {
		log.Fatal(err)
	}
}
