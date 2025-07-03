package subscriber

import (
	"fmt"
	"time"

	MQTT "github.com/eclipse/paho.mqtt.golang"
)

type MQTTClient struct {
	client MQTT.Client
}

func NewMQTTClient(brokerURL, clientID string) (*MQTTClient, error) {
	opts := MQTT.NewClientOptions().
		AddBroker(brokerURL).
		SetClientID(clientID).
		SetCleanSession(true).
		SetAutoReconnect(true).
		SetKeepAlive(30 * time.Second)

	client := MQTT.NewClient(opts)
	token := client.Connect()
	if token.Wait() && token.Error() != nil {
		return nil, fmt.Errorf("failed to connect to broker: %v", token.Error())
	}

	return &MQTTClient{client: client}, nil
}

func (m *MQTTClient) Subscribe(topic string, handler MQTT.MessageHandler) error {
	token := m.client.Subscribe(topic, 0, handler)
	if token.Wait() && token.Error() != nil {
		return fmt.Errorf("failed to subscribe to topic %s: %v", topic, token.Error())
	}
	return nil
}
