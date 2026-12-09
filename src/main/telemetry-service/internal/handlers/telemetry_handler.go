package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"warmhouse/telemetry-service/internal/db"
)

type TelemetryHandler struct {
	repo *db.TelemetryRepo
}

func NewTelemetryHandler(repo *db.TelemetryRepo) *TelemetryHandler {
	return &TelemetryHandler{repo: repo}
}

func (h *TelemetryHandler) GetCurrent(c *gin.Context) {
	deviceID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_ID", "message": "некорректный id"})
		return
	}

	t, err := h.repo.GetCurrent(c.Request.Context(), deviceID)
	if errors.Is(err, db.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"code": "TELEMETRY_NOT_FOUND", "message": "показания не найдены"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, t)
}

func (h *TelemetryHandler) GetHistory(c *gin.Context) {
	deviceID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_ID", "message": "некорректный id"})
		return
	}

	var from, to *time.Time
	if v := c.Query("from"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_FROM", "message": "некорректный формат from"})
			return
		}
		from = &t
	}
	if v := c.Query("to"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_TO", "message": "некорректный формат to"})
			return
		}
		to = &t
	}

	history, err := h.repo.GetHistory(c.Request.Context(), deviceID, from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, history)
}
