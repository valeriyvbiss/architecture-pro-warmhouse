package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"warmhouse/automation-service/internal/db"
)

type Subscriber struct {
	client mqtt.Client
	repo   *db.AutomationRepo
}

func NewSubscriber(brokerURL string, repo *db.AutomationRepo) *Subscriber {
	opts := mqtt.NewClientOptions().
		AddBroker(brokerURL).
		SetClientID("automation-service")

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
	log.Println("automation subscribed to telemetry/readings")
}

func (s *Subscriber) handleReading(_ mqtt.Client, msg mqtt.Message) {
	var reading struct {
		DeviceID int64   `json:"device_id"`
		Metric   string  `json:"metric"`
		Value    float64 `json:"value"`
	}
	if err := json.Unmarshal(msg.Payload(), &reading); err != nil {
		log.Printf("invalid reading: %v", err)
		return
	}

	rules, err := s.repo.GetRulesByDevice(context.Background(), reading.DeviceID)
	if err != nil {
		log.Printf("get rules error: %v", err)
		return
	}

	for _, rule := range rules {
		if evaluateCondition(rule.Condition, reading.Value) {
			log.Printf("rule %d triggered: device=%d action=%v", rule.ID, reading.DeviceID, rule.Action)
			s.publishCommand(reading.DeviceID, rule.Action)
		}
	}
}

func (s *Subscriber) publishCommand(deviceID int64, action map[string]interface{}) {
	actionName, _ := action["action"].(string)
	if actionName == "" {
		log.Printf("rule action has no 'action' field: %v", action)
		return
	}

	cmd := map[string]interface{}{
		"device_id": deviceID,
		"action":    actionName,
		"payload":   action,
	}
	data, err := json.Marshal(cmd)
	if err != nil {
		log.Printf("marshal command error: %v", err)
		return
	}

	topic := fmt.Sprintf("devices/%d/commands", deviceID)
	token := s.client.Publish(topic, 1, false, data)
	token.Wait()
	if token.Error() != nil {
		log.Printf("publish command error: %v", token.Error())
		return
	}
	log.Printf("published command to %s: %s", topic, string(data))
}

func evaluateCondition(condition map[string]interface{}, value float64) bool {
	op, _ := condition["operator"].(string)
	threshold, _ := condition["threshold"].(float64)

	switch op {
	case ">":
		return value > threshold
	case "<":
		return value < threshold
	case ">=":
		return value >= threshold
	case "<=":
		return value <= threshold
	case "==":
		return value == threshold
	}
	return false
}
