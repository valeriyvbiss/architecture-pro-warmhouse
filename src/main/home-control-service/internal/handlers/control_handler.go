package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ControlHandler struct {
	deviceServiceURL string
}

func NewControlHandler(deviceServiceURL string) *ControlHandler {
	return &ControlHandler{deviceServiceURL: deviceServiceURL}
}

func (h *ControlHandler) SendCommand(c *gin.Context) {
	deviceID, err := strconv.ParseInt(c.Param("id"), 10, 64)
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

	// Проксируем команду в Device Service
	body, _ := json.Marshal(req)
	resp, err := http.Post(
		h.deviceServiceURL+"/devices/"+strconv.FormatInt(deviceID, 10)+"/commands",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"code": "DEVICE_SERVICE_UNAVAILABLE", "message": err.Error()})
		return
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	c.JSON(resp.StatusCode, result)
}
