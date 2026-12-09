package handlers

import (
	"log"
	"net/http"
	"strconv"

	"smarthome/db"
	"smarthome/models"
	"smarthome/services"

	"github.com/gin-gonic/gin"
)

// SensorHandler handles sensor-related HTTP requests
type SensorHandler struct {
	db        *db.DB
	tempSvc   *services.TemperatureService
	publisher *MQTTPublisher
}

// NewSensorHandler creates a new SensorHandler
func NewSensorHandler(database *db.DB, tempSvc *services.TemperatureService, publisher *MQTTPublisher) *SensorHandler {
	return &SensorHandler{
		db:        database,
		tempSvc:   tempSvc,
		publisher: publisher,
	}
}

// RegisterRoutes registers sensor routes
func (h *SensorHandler) RegisterRoutes(apiRoutes *gin.RouterGroup) {
	sensors := apiRoutes.Group("/sensors")
	{
		sensors.GET("", h.GetSensors)
		sensors.GET("/:id", h.GetSensorByID)
		sensors.POST("", h.CreateSensor)
		sensors.PUT("/:id", h.UpdateSensor)
		sensors.DELETE("/:id", h.DeleteSensor)
		sensors.PATCH("/:id/value", h.UpdateSensorValue)
		sensors.GET("/temperature/:location", h.GetTemperatureByLocation)
	}
}

// GetSensors returns all sensors with their current temperature
func (h *SensorHandler) GetSensors(c *gin.Context) {
	sensors, err := h.db.GetSensors(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Update temperature data from external API for each sensor
	for i := range sensors {
		temp, err := h.tempSvc.GetTemperatureByID(strconv.Itoa(sensors[i].ID))
		if err != nil {
			log.Printf("Failed to get temperature for sensor %d: %v", sensors[i].ID, err)
			continue
		}
		sensors[i].Value = temp.Value

		// Publish reading to MQTT
		if h.publisher != nil {
			h.publisher.PublishReading(int64(sensors[i].ID), sensors[i].Location, temp.Value)
		}
	}

	c.JSON(http.StatusOK, sensors)
}

// GetSensorByID returns a single sensor by ID
func (h *SensorHandler) GetSensorByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sensor id"})
		return
	}

	sensor, err := h.db.GetSensorByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "sensor not found"})
		return
	}

	// Update temperature data from external API
	temp, err := h.tempSvc.GetTemperatureByID(strconv.Itoa(sensor.ID))
	if err == nil {
		sensor.Value = temp.Value

		// Publish reading to MQTT
		if h.publisher != nil {
			h.publisher.PublishReading(int64(sensor.ID), sensor.Location, temp.Value)
		}
	}

	c.JSON(http.StatusOK, sensor)
}

// CreateSensor creates a new sensor
func (h *SensorHandler) CreateSensor(c *gin.Context) {
	var sensor models.SensorCreate
	if err := c.ShouldBindJSON(&sensor); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	created, err := h.db.CreateSensor(c.Request.Context(), sensor)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, created)
}

// UpdateSensor updates an existing sensor
func (h *SensorHandler) UpdateSensor(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sensor id"})
		return
	}

	var sensor models.SensorUpdate
	if err := c.ShouldBindJSON(&sensor); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.db.UpdateSensor(c.Request.Context(), id, sensor)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updated)
}

// DeleteSensor deletes a sensor
func (h *SensorHandler) DeleteSensor(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sensor id"})
		return
	}

	if err := h.db.DeleteSensor(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sensor deleted successfully"})
}

// UpdateSensorValue updates the value of a sensor
func (h *SensorHandler) UpdateSensorValue(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sensor id"})
		return
	}

	var req struct {
		Value  float64 `json:"value"`
		Status string  `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.db.UpdateSensorValue(c.Request.Context(), id, req.Value, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Publish updated value to MQTT
	if h.publisher != nil {
		sensor, err := h.db.GetSensorByID(c.Request.Context(), id)
		if err == nil {
			h.publisher.PublishReading(int64(sensor.ID), sensor.Location, req.Value)
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sensor value updated successfully"})
}

// GetTemperatureByLocation returns temperature for a location
func (h *SensorHandler) GetTemperatureByLocation(c *gin.Context) {
	location := c.Param("location")

	temp, err := h.tempSvc.GetTemperature(location)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"location":    location,
		"value":       temp.Value,
		"unit":        "°C",
		"sensor_type": "temperature",
	})
}
