package vehicles

import (
	"log"
	"time"
	"tj-backend-test/app/models"
	"tj-backend-test/config"
)

func SeedVehicles() {
	vehicles := []models.Vehicle{
		{Name: "B1234XYZ"}, // Match the vehicle ID from MQTT publisher
		{Name: "Vehicle 2"},
	}

	for _, v := range vehicles {
		// Insert kendaraan
		// result := config.DB.Create(&v)
		result := config.DB.Create(&v)
		if result.Error != nil {
			log.Printf("Failed to seed vehicle: %v", result.Error)
			continue
		}

		// Insert lokasi dummy untuk kendaraan ini
		locations := []models.VehicleLocation{
			{
				VehicleID: uint64(v.ID),
				Latitude:  -6.200000,
				Longitude: 106.816666,
				Timestamp: time.Now().Add(-24 * time.Hour),
			},
			{
				VehicleID: uint64(v.ID),
				Latitude:  -6.201000,
				Longitude: 106.817666,
				Timestamp: time.Now().Add(-12 * time.Hour),
			},
			{
				VehicleID: uint64(v.ID),
				Latitude:  -6.202000,
				Longitude: 106.818666,
				Timestamp: time.Now(),
			},
		}

		for _, loc := range locations {
			if err := config.DB.Create(&loc).Error; err != nil {
				log.Printf("Failed to seed vehicle location: %v", err)
			}
		}
	}
}
