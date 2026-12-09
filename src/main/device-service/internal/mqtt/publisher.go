package mqtt

import (
	"encoding/json"
	"fmt"
	"log"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type Publisher struct {
	client mqtt.Client
}

func NewPublisher(brokerURL string) *Publisher {
	opts := mqtt.NewClientOptions().
		AddBroker(brokerURL).
		SetClientID("device-service")

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Printf("MQTT connect error: %v", token.Error())
	}

	return &Publisher{client: client}
}

func (p *Publisher) PublishCommand(deviceID int64, action string, payload map[string]interface{}) error {
	msg := map[string]interface{}{
		"device_id": deviceID,
		"action":    action,
		"payload":   payload,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	topic := fmt.Sprintf("devices/%d/commands", deviceID)
	token := p.client.Publish(topic, 1, false, data)
	token.Wait()
	return token.Error()
}
