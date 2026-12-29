package main

import (
	"context"
	"log"

	"github.com/GitByeo/GitByeoBackend/ent"
	"github.com/GitByeo/GitByeoBackend/ent/migrate"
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

	log.Println("Running database migration...")
	createDBSchema(client)
	log.Println("Database migration completed!")
}

func createDBSchema(client *ent.Client) {
	if err := client.Schema.Create(
		context.Background(),
		migrate.WithDropIndex(true),
		migrate.WithDropColumn(true),
		migrate.WithForeignKeys(true),
	); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}
}
