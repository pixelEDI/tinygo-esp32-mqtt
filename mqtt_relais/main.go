package main

import (
	"errors"
	"machine"
	"time"

	"tinygo.org/x/drivers/netdev"
	nl "tinygo.org/x/drivers/netlink"
	link "tinygo.org/x/espradio/netlink"
)

func main() {
	machine.D1.Configure(machine.PinConfig{Mode: machine.PinOutput})
	machine.D1.Low()

	// wait a bit for serial
	time.Sleep(2 * time.Second)

	if err := connectToWifi(); err != nil {
		printMessage(err.Error())
		return
	}

	runMQTT()
}

func printMessage(msg string) {
	println(msg)
}

func connectToWifi() error {
	link := link.Esplink{}
	netdev.UseNetdev(&link)

	printMessage("Connecting to WiFi...")
	for range 3 {
		err := link.NetConnect(&nl.ConnectParams{
			Ssid:       ssid,
			Passphrase: password,
		})
		if err == nil {
			printMessage("Connected to WiFi.")
			return nil
		}
		printMessage("Failed to connect to WiFi: " + err.Error())
		time.Sleep(5 * time.Second)
	}

	return errors.New("failed to connect to WiFi after 3 attempts")
}
