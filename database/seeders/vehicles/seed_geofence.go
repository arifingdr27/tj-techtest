package vehicles

import (
	"tj-backend-test/app/models"
	"tj-backend-test/config"
)

func SeedGeofence() {
	geofence := models.Geofence{
		Name:      "Terminal Pulogadung",
		Latitude:  -6.2088,
		Longitude: 106.8456,
		Radius:    50,
	}

	config.DB.Create(&geofence)

}
