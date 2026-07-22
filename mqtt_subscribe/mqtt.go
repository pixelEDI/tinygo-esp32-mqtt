package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"machine"
	"math/rand"
	"net"
	"time"

	mqtt "github.com/soypat/natiu-mqtt"
)

const mqttTopic = "tinygo"

func runMQTT() {
	clientID := "tinygo-client-" + randomString(10)
	printMessage("ClientId: " + clientID)

	conn := connectToMQTTBroker()
	if conn == nil {
		return
	}
	defer conn.Close()

	client := mqtt.NewClient(mqtt.ClientConfig{
		Decoder: mqtt.DecoderNoAlloc{make([]byte, 1500)},
		OnPub:   handleMQTTPublish,
	})

	var connect mqtt.VariablesConnect
	connect.SetDefaultMQTT([]byte(clientID))
	connect.KeepAlive = 60
	printMessage("MQTT CONNECT...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	err := client.Connect(ctx, conn, &connect)
	cancel()
	if err != nil {
		printMessage("failed to connect: " + err.Error())
		return
	}
	printMessage("MQTT CONNECT succeeded")

	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	err = client.Subscribe(ctx, mqtt.VariablesSubscribe{
		PacketIdentifier: 23,
		TopicFilters: []mqtt.SubscribeRequest{
			{TopicFilter: []byte(mqttTopic), QoS: mqtt.QoS0},
		},
	})
	cancel()
	if err != nil {
		printMessage("failed to subscribe to " + mqttTopic + ": " + err.Error())
		return
	}
	printMessage("Subscribed to " + mqttTopic)

	for {
		if !client.IsConnected() {
			if err := client.Err(); err != nil {
				printMessage("client disconnected: " + err.Error())
			} else {
				printMessage("client disconnected")
			}
			return
		}

		_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		if err := client.HandleNext(); err != nil {
			printMessage("handle next: " + err.Error())
			time.Sleep(time.Second)
		}
	}
}

func connectToMQTTBroker() net.Conn {
	printMessage("Connecting to " + mqttBroker)
	for attempt := range 5 {
		conn, err := net.Dial("tcp", mqttBroker)
		if err == nil {
			printMessage(fmt.Sprintf("TCP connected to %v", conn.RemoteAddr()))
			return conn
		}
		printMessage(fmt.Sprintf("net.Dial attempt %d failed: %s", attempt+1, err))
		time.Sleep(2 * time.Second)
	}
	printMessage("TCP connection failed")
	return nil
}

func handleMQTTPublish(_ mqtt.Header, _ mqtt.VariablesPublish, reader io.Reader) error {
	message, _ := io.ReadAll(reader)
	if bytes.Equal(bytes.TrimSpace(message), []byte("1")) {
		machine.D10.High()
		printMessage("tinygo: 1 -> D10 HIGH")
	} else {
		machine.D10.Low()
		printMessage(fmt.Sprintf("tinygo: %q -> D10 LOW", string(message)))
	}
	return nil
}

func randomString(length int) string {
	result := make([]byte, length)
	for i := range result {
		result[i] = byte(65 + rand.Intn(26))
	}
	return string(result)
}
