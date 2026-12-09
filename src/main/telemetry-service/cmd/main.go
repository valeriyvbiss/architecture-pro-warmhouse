package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"warmhouse/telemetry-service/internal/db"
	"warmhouse/telemetry-service/internal/handlers"
	"warmhouse/telemetry-service/internal/mqtt"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://smarthome:smarthome@localhost:5432/smarthome"
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("unable to connect to database: %v", err)
	}
	defer pool.Close()

    mqttBroker := os.Getenv("MQTT_BROKER_URL")
    if mqttBroker == "" {
	    mqttBroker = "tcp://localhost:1883"
    }
	repo := db.NewTelemetryRepo(pool)
	subscriber := mqtt.NewSubscriber(mqttBroker, repo)
    go subscriber.Start()
	h := handlers.NewTelemetryHandler(repo)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "telemetry-service"})
	})

	r.GET("/telemetry/devices/:id/current", h.GetCurrent)
	r.GET("/telemetry/devices/:id/history", h.GetHistory)

	log.Printf("Telemetry Service listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
