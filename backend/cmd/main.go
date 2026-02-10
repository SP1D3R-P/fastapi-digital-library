package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	driverName := os.Getenv("DRIVERNAME")
	host := os.Getenv("HOST")
	port := os.Getenv("PORT")
	dbn := os.Getenv("DB")

	if driverName == "" ||
		host == "" ||
		port == "" ||
		dbn == "" {
		log.Fatalf("Invalid Env Var Please set Correctly.")
	}

	config := Config{
		db: DBConfig{
			dbn: dbn,
		},
		host:       host,
		port:       port,
		driverName: driverName,
	}

	app := NewApplication(config)

	if err := app.run(app.mound()); err != nil {
		log.Fatalf("Couldn't Run due to %s", err.Error())
	}

}
