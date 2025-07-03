package routes

import (
	"tj-backend-test/http/controllers"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	// Add /api prefix to all routes
	api := app.Group("/api")

	// Initialize controllers
	vehicleController := &controllers.VehicleController{}
	geofenceController := &controllers.GeofenceController{}

	// Vehicle routes
	vehicles := api.Group("/vehicles")
	vehicles.Get("/", vehicleController.GetVehicles)
	vehicles.Post("/", vehicleController.CreateVehicle)
	vehicles.Get("/:id", vehicleController.GetVehicle)
	vehicles.Get("/:id/history", vehicleController.GetVehicleLocations)
	vehicles.Get("/:id/location", vehicleController.GetLastLocation)
	// vehicles.Get("/:id/location", func(c *fiber.Ctx) error {
	// 	fmt.Println("aa")
	// 	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
	// 		"error": "Error getting location history",
	// 	})
	// })

	// Geofence routes
	geofences := api.Group("/geofences")
	geofences.Get("/", geofenceController.GetGeofences)
	geofences.Post("/", geofenceController.CreateGeofence)
	geofences.Get("/:id", geofenceController.GetGeofence)
	geofences.Put("/:id", geofenceController.UpdateGeofence)
	geofences.Delete("/:id", geofenceController.DeleteGeofence)
}
