package handlers

import (
	"encoding/json"
	"log"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type MQTTPublisher struct {
	client mqtt.Client
}

func NewMQTTPublisher(brokerURL string) *MQTTPublisher {
	opts := mqtt.NewClientOptions().
		AddBroker(brokerURL).
		SetClientID("smart_home_monolith").
		SetAutoReconnect(true).
		SetConnectRetry(true)

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Printf("MQTT connection error: %v", token.Error())
		return &MQTTPublisher{client: nil}
	}

	log.Printf("Connected to MQTT broker: %s", brokerURL)
	return &MQTTPublisher{client: client}
}

func (p *MQTTPublisher) PublishReading(sensorID int64, location string, value float64) {
	if p.client == nil || !p.client.IsConnected() {
		log.Printf("MQTT not connected, skipping publish")
		return
	}

	reading := map[string]interface{}{
		"device_id": sensorID,
		"metric":    "temperature",
		"value":     value,
		"unit":      "celsius",
		"location":  location,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}

	payload, err := json.Marshal(reading)
	if err != nil {
		log.Printf("marshal error: %v", err)
		return
	}

	token := p.client.Publish("telemetry/readings", 0, false, payload)
	token.Wait()
	if token.Error() != nil {
		log.Printf("publish error: %v", token.Error())
		return
	}

	log.Printf("published reading to telemetry/readings: sensor=%d value=%.2f", sensorID, value)
}
