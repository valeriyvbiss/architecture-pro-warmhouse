package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"warmhouse/device-service/internal/db"
	"warmhouse/device-service/internal/mqtt"
	"warmhouse/device-service/internal/services"
)

type DeviceHandler struct {
	svc       *services.DeviceService
	publisher *mqtt.Publisher
}

func NewDeviceHandler(svc *services.DeviceService, publisher *mqtt.Publisher) *DeviceHandler {
	return &DeviceHandler{svc: svc, publisher: publisher}
}

func (h *DeviceHandler) GetDevice(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_ID", "message": "некорректный id"})
		return
	}

	d, err := h.svc.GetDevice(c.Request.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"code": "DEVICE_NOT_FOUND", "message": "устройство не найдено"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, d)
}

func (h *DeviceHandler) UpdateState(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_ID", "message": "некорректный id"})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_BODY", "message": err.Error()})
		return
	}

	if req.Status != "ONLINE" && req.Status != "OFFLINE" && req.Status != "UNKNOWN" {
		c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_STATUS", "message": "допустимые статусы: ONLINE, OFFLINE, UNKNOWN"})
		return
	}

	d, err := h.svc.UpdateState(c.Request.Context(), id, req.Status)
	if errors.Is(err, db.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"code": "DEVICE_NOT_FOUND", "message": "устройство не найдено"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, d)
}

func (h *DeviceHandler) SendCommand(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_ID", "message": "некорректный id"})
		return
	}

	var req struct {
		Action  string                 `json:"action" binding:"required"`
		Payload map[string]interface{} `json:"payload"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_BODY", "message": err.Error()})
		return
	}

	// Проверяем, что устройство существует
	if _, err := h.svc.GetDevice(c.Request.Context(), id); errors.Is(err, db.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"code": "DEVICE_NOT_FOUND", "message": "устройство не найдено"})
		return
	}

	// Публикуем команду в MQTT
	if err := h.publisher.PublishCommand(id, req.Action, req.Payload); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "PUBLISH_ERROR", "message": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"device_id": id,
		"action":    req.Action,
		"status":    "SENT",
	})
}
