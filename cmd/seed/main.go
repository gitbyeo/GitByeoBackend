package main

import (
	"log"

	"github.com/GitByeo/GitByeoBackend/infrastructure/ent/datastore"
	"github.com/GitByeo/GitByeoBackend/pkg/config"
)

func main() {
	config.LoadEnvironmentFile(".env")

	client, err := datastore.NewClient()
	if err != nil {
		log.Fatalf("failed opening Postgres client: %v", err)
	}
	defer client.Close()

	log.Println("No seeding required - community feature has been removed")
}
