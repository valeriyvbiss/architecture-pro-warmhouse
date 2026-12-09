package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	identityURL := envOr("IDENTITY_SERVICE_URL", "http://localhost:8081")
	deviceURL := envOr("DEVICE_SERVICE_URL", "http://localhost:8082")
	controlURL := envOr("CONTROL_SERVICE_URL", "http://localhost:8083")
	telemetryURL := envOr("TELEMETRY_SERVICE_URL", "http://localhost:8085")

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "api-gateway"})
	})

	// Проксирование к сервисам
	r.Any("/users/*path", proxy(identityURL))
	r.Any("/houses/*path", proxy(identityURL))
	r.Any("/devices/*path", proxy(deviceURL))
	r.Any("/control/*path", proxy(controlURL))
	r.Any("/telemetry/*path", proxy(telemetryURL))

	log.Printf("API Gateway listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func proxy(target string) gin.HandlerFunc {
	return func(c *gin.Context) {
		remote, err := url.Parse(target)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid target"})
			return
		}
		proxy := httputil.NewSingleHostReverseProxy(remote)
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}
