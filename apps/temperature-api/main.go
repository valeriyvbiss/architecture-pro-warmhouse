package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"
)

type TemperatureResponse struct {
	Value       float64 `json:"value"`
	Unit        string  `json:"unit"`
	Timestamp   string  `json:"timestamp"`
	Location    string  `json:"location"`
	Status      string  `json:"status"`
	SensorID    string  `json:"sensor_id"`
	SensorType  string  `json:"sensor_type"`
	Description string  `json:"description"`
}

func randomTemperature() float64 {
	const min, max = 18.0, 25.0
	return min + rand.Float64()*(max-min)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode error: %v", err)
	}
}

// resolveLocationAndSensorID реализует логику из задания:
// - если location пустой → определяем по sensorID
// - если sensorID пустой → определяем по location
func resolveLocationAndSensorID(location, sensorID string) (string, string) {
	// If no location is provided, use a default based on sensor ID
	if location == "" {
		switch sensorID {
		case "1":
			location = "Living Room"
		case "2":
			location = "Bedroom"
		case "3":
			location = "Kitchen"
		default:
			location = "Unknown"
		}
	}

	// If no sensor ID is provided, generate one based on location
	if sensorID == "" {
		switch location {
		case "Living Room":
			sensorID = "1"
		case "Bedroom":
			sensorID = "2"
		case "Kitchen":
			sensorID = "3"
		default:
			sensorID = "0"
		}
	}

	return location, sensorID
}

func main() {
	rand.Seed(time.Now().UnixNano())

	addr := os.Getenv("PORT")
	if addr == "" {
		addr = "8081"
	}
	if !strings.HasPrefix(addr, ":") {
		addr = ":" + addr
	}

	mux := http.NewServeMux()

	// GET /temperature?location=...&sensorId=...
	mux.HandleFunc("/temperature", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}

		location := r.URL.Query().Get("location")
		sensorID := r.URL.Query().Get("sensorId")

		location, sensorID = resolveLocationAndSensorID(location, sensorID)

		writeJSON(w, http.StatusOK, TemperatureResponse{
			Value:       randomTemperature(),
			Unit:        "°C",
			Timestamp:   time.Now().UTC().Format(time.RFC3339),
			Location:    location,
			Status:      "active",
			SensorID:    sensorID,
			SensorType:  "temperature",
			Description: "mock temperature data",
		})
	})

	// GET /temperature/{id}
	mux.HandleFunc("/temperature/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}

		id := strings.TrimPrefix(r.URL.Path, "/temperature/")
		if id == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "sensor id required"})
			return
		}

		// Определяем location по sensorID
		location, sensorID := resolveLocationAndSensorID("", id)

		writeJSON(w, http.StatusOK, TemperatureResponse{
			Value:       randomTemperature(),
			Unit:        "°C",
			Timestamp:   time.Now().UTC().Format(time.RFC3339),
			Location:    location,
			Status:      "active",
			SensorID:    sensorID,
			SensorType:  "temperature",
			Description: "mock temperature data for sensor",
		})
	})

	log.Printf("temperature-api mock listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
