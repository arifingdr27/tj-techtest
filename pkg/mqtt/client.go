package mqtt

import (
	"fmt"
	"log"
	"time"

	"tj-backend-test/internal/subscriber"

	MQTT "github.com/eclipse/paho.mqtt.golang"
)

type Client struct {
	client MQTT.Client
}

func NewClient(brokerURL string, clientID string) (*Client, error) {
	opts := MQTT.NewClientOptions().
		AddBroker(brokerURL).
		SetClientID(clientID).
		SetCleanSession(true).
		SetAutoReconnect(true).
		SetKeepAlive(30 * time.Second)

	client := MQTT.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, fmt.Errorf("failed to connect to MQTT broker: %v", token.Error())
	}

	return &Client{client: client}, nil
}

func (c *Client) SubscribeToLocations() error {
	topic := "/fleet/vehicle/+/location"
	token := c.client.Subscribe(topic, 0, func(_ MQTT.Client, msg MQTT.Message) {
		subscriber.HandleLocationMessage(msg.Payload())
	})

	if token.Wait() && token.Error() != nil {
		return fmt.Errorf("failed to subscribe: %v", token.Error())
	}

	log.Printf("Subscribed to topic: %s", topic)
	return nil
}

func (c *Client) Close() {
	if c.client != nil && c.client.IsConnected() {
		c.client.Disconnect(250)
	}
}
