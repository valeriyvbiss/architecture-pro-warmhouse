package mqtt

import (
	"context"
	"encoding/json"
	"log"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"warmhouse/telemetry-service/internal/db"
)

type Subscriber struct {
	client mqtt.Client
	repo   *db.TelemetryRepo
}

func NewSubscriber(brokerURL string, repo *db.TelemetryRepo) *Subscriber {
	opts := mqtt.NewClientOptions().
		AddBroker(brokerURL).
		SetClientID("telemetry-service")

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Printf("MQTT connect error: %v", token.Error())
	}

	return &Subscriber{client: client, repo: repo}
}

func (s *Subscriber) Start() {
	token := s.client.Subscribe("telemetry/readings", 1, s.handleReading)
	token.Wait()
	if token.Error() != nil {
		log.Printf("subscribe error: %v", token.Error())
	}
	log.Println("subscribed to telemetry/readings")
}

func (s *Subscriber) handleReading(_ mqtt.Client, msg mqtt.Message) {
	var reading struct {
		DeviceID int64   `json:"device_id"`
		Metric   string  `json:"metric"`
		Value    float64 `json:"value"`
		Unit     string  `json:"unit"`
	}
	if err := json.Unmarshal(msg.Payload(), &reading); err != nil {
		log.Printf("invalid reading: %v", err)
		return
	}

	if err := s.repo.Insert(context.Background(), reading.DeviceID, reading.Metric, reading.Value, reading.Unit); err != nil {
		log.Printf("insert reading error: %v", err)
		return
	}
	log.Printf("stored reading: device=%d metric=%s value=%f", reading.DeviceID, reading.Metric, reading.Value)
}
