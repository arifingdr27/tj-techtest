package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"tj-backend-test/config"
	"tj-backend-test/pkg/mqtt"
	"tj-backend-test/pkg/rabbitmq"
	"tj-backend-test/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found or error loading: %v", err)
	}

	config.ConnectDB()
	log.Println("Connected Successfully to Database")

	mqttClient, err := mqtt.NewClient("tcp://localhost:1883", "fleet_backend")
	if err != nil {
		log.Fatalf("MQTT connection failed: %v", err)
	}
	defer mqttClient.Close()

	if err := mqttClient.SubscribeToLocations(); err != nil {
		log.Fatalf("MQTT subscription failed: %v", err)
	}

	// Initialize RabbitMQ client
	rabbitMQURL := os.Getenv("RABBITMQ_URL")
	if rabbitMQURL == "" {
		rabbitMQURL = "amqp://guest:guest@localhost:5672/"
	}

	rmq, err := rabbitmq.NewClient(rabbitMQURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer rmq.Close()

	// Create context that will be canceled on shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start consuming location updates from RabbitMQ (jika masih digunakan)
	go rmq.ConsumeLocationUpdates(ctx)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Fleet Management API",
	})

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New())

	// Setup routes
	routes.SetupRoutes(app)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutting down gracefully...")
		cancel() // Cancel context to stop RabbitMQ consumer
		app.Shutdown()
	}()

	// Start server
	log.Fatal(app.Listen(":3000"))
}
