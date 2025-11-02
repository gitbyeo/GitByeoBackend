package main

import (
	"context"
	"log"

	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/migrate"
	"github.com/janghanul090801/GitByeo/ent/rootcommunity"
	"github.com/janghanul090801/GitByeo/infrastructure/ent/datastore"
	"github.com/janghanul090801/GitByeo/pkg/config"
)

// Programming languages for the community
var languages = []string{
	"Go",
	"JavaScript",
	"Python",
	"English",
}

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

	log.Println("Seeding initial languages...")
	seedLanguages(client)
	log.Println("Language seeding completed!")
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

func seedLanguages(client *ent.Client) {
	ctx := context.Background()

	for _, lang := range languages {
		// Check if language already exists
		exists, err := client.RootCommunity.
			Query().
			Where(rootcommunity.Language(lang)).
			Exist(ctx)

		if err != nil {
			log.Printf("Error checking if %s exists: %v", lang, err)
			continue
		}

		if exists {
			log.Printf("Language %s already exists, skipping...", lang)
			continue
		}

		// Create new language
		_, err = client.RootCommunity.
			Create().
			SetLanguage(lang).
			Save(ctx)

		if err != nil {
			log.Printf("Error creating language %s: %v", lang, err)
			continue
		}

		log.Printf("✓ Created language: %s", lang)
	}
}

