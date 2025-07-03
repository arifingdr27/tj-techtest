package main

import (
	"log"
	"tj-backend-test/config"
	"tj-backend-test/database/seeders"
)

func main() {
	config.ConnectDB()
	log.Println("Seeding vehicles and locations...")
	seeders.SeedVehicles()
	log.Println("Seeding completed.")
}
