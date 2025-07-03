package geofence

import (
	"log"
	"math"
	"tj-backend-test/app/models"
)

// unused again
func IsInside(lat, lon float64, geofence models.Geofence) bool {
	const earthRadius = 6371000 // meters

	lat1 := lat * (math.Pi / 180)
	lon1 := lon * (math.Pi / 180)
	lat2 := geofence.Latitude * (math.Pi / 180)
	lon2 := geofence.Longitude * (math.Pi / 180)

	dlat := lat2 - lat1
	dlon := lon2 - lon1

	a := math.Sin(dlat/2)*math.Sin(dlat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dlon/2)*math.Sin(dlon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	distance := earthRadius * c

	log.Printf("Distance to geofence %s: %.2f meters (radius: %.2f meters)", geofence.Name, distance, geofence.Radius)
	return distance <= geofence.Radius
}
