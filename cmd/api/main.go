package main

import (
	"context"
	"log"
	"os"

	"github.com/geneowak/cinehold/internal/api"
	"github.com/geneowak/cinehold/internal/database"
	"github.com/geneowak/cinehold/internal/validator"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		log.Fatal("DB_URL env variable has not been set")
	}
	platform := os.Getenv("PLATFORM")
	if platform == "" {
		log.Fatal("PLATFORM env variable has not been set")
	}
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET env variable has not been set")
	}

	db, err := pgxpool.New(context.Background(), dbUrl)
	if err != nil {
		log.Fatal("Failed to open the DB", err)
	}
	defer db.Close()

	port := "8080"
	if envPort := os.Getenv("PORT"); envPort != "" {
		port = envPort
	}

	v := validator.New(database.New(db))

	app := api.Application{
		DB:        database.New(db),
		Pool:      db,
		Platform:  platform,
		JwtSecret: jwtSecret,
		Validate:  v,
	}

	server := app.SetupServer(port)

	log.Println("Listening on port:", port)
	log.Fatal(server.ListenAndServe())
}
