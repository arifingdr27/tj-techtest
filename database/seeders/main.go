package main

import (
	"log"
	"tj-backend-test/config"
	"tj-backend-test/database/seeders/vehicles"
)

func main() {
	config.ConnectDB()
	log.Println("Connected Successfully to Database")
	// vehicles.SeedVehicles()
	vehicles.SeedGeofence()
}
