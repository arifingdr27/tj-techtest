package subscriber

import (
	"encoding/json"
	"log"
	"math"
	"os"
	"time"

	"tj-backend-test/app/models"
	"tj-backend-test/config"
	"tj-backend-test/pkg/rabbitmq"
)

type LocationMessage struct {
	VehicleID string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp int64   `json:"timestamp"`
}

// HandleLocationMessage handles the incoming MQTT message payload
func HandleLocationMessage(payload []byte) {
	var loc LocationMessage
	if err := json.Unmarshal(payload, &loc); err != nil {
		log.Printf("Failed to parse location message: %v", err)
		return
	}

	// Get vehicle by name
	var vehicle models.Vehicle
	if err := config.DB.Where("name = ?", loc.VehicleID).First(&vehicle).Error; err != nil {
		log.Printf("Vehicle not found: %v", err)
		return
	}

	// Save location
	location := models.VehicleLocation{
		VehicleID: vehicle.ID,
		Latitude:  loc.Latitude,
		Longitude: loc.Longitude,
		Timestamp: time.Unix(loc.Timestamp, 0),
	}

	if err := config.DB.Create(&location).Error; err != nil {
		log.Printf("Failed to save location: %v", err)
		return
	}

	// Check geofence
	var geofences []models.Geofence
	if err := config.DB.Find(&geofences).Error; err != nil {
		log.Printf("Failed to get geofences: %v", err)
		return
	}

	for _, geofence := range geofences {
		if isInsideGeofence(loc.Latitude, loc.Longitude, geofence) {
			log.Printf("Vehicle %s entered geofence %s", loc.VehicleID, geofence.Name)
			publishGeofenceEvent(loc, geofence)
		}
	}
}

// isInsideGeofence calculates if location is within geofence radius using Haversine formula
func isInsideGeofence(lat, lon float64, g models.Geofence) bool {
	const earthRadius = 6371000 // in meters

	// Convert degrees to radians
	lat1 := lat * math.Pi / 180
	lon1 := lon * math.Pi / 180
	lat2 := g.Latitude * math.Pi / 180
	lon2 := g.Longitude * math.Pi / 180

	dlat := lat2 - lat1
	dlon := lon2 - lon1

	a := math.Sin(dlat/2)*math.Sin(dlat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dlon/2)*math.Sin(dlon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	distance := earthRadius * c

	return distance <= g.Radius
}

// publishGeofenceEvent sends a geofence entry event to RabbitMQ
func publishGeofenceEvent(loc LocationMessage, g models.Geofence) {
	rmqURL := os.Getenv("RABBITMQ_URL")
	if rmqURL == "" {
		rmqURL = "amqp://guest:guest@localhost:5672/"
	}

	rmq, err := rabbitmq.NewClient(rmqURL)
	if err != nil {
		log.Printf("Failed to connect to RabbitMQ: %v", err)
		return
	}
	defer rmq.Close()

	event := rabbitmq.GeofenceEvent{
		VehicleID: loc.VehicleID,
		Event:     "geofence_entry",
		Location: struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		}{
			Latitude:  loc.Latitude,
			Longitude: loc.Longitude,
		},
		Timestamp: time.Now().Unix(),
	}

	if err := rmq.PublishGeofenceEvent(event); err != nil {
		log.Printf("Failed to publish geofence event: %v", err)
	}
}
