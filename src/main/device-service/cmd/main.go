package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"warmhouse/device-service/internal/db"
	"warmhouse/device-service/internal/handlers"
	"warmhouse/device-service/internal/mqtt"
	"warmhouse/device-service/internal/services"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://smarthome:smarthome@localhost:5432/smarthome"
	}
	mqttBroker := os.Getenv("MQTT_BROKER_URL")
	if mqttBroker == "" {
		mqttBroker = "tcp://localhost:1883"
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("unable to connect to database: %v", err)
	}
	defer pool.Close()

	repo := db.NewDeviceRepo(pool)
	svc := services.NewDeviceService(repo)

	publisher := mqtt.NewPublisher(mqttBroker)
	h := handlers.NewDeviceHandler(svc, publisher)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "device-service"})
	})

	r.GET("/devices/:id", h.GetDevice)
	r.PATCH("/devices/:id/state", h.UpdateState)
	r.POST("/devices/:id/commands", h.SendCommand)

	log.Printf("Device Service listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
