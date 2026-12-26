package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/viher3/gorat-client/commands"
	"github.com/viher3/gorat-client/config"
	"github.com/viher3/gorat-client/network/socket"
)

func main() {

	conf := config.NewConfig()
	fmt.Println("############################")
	fmt.Println("### goRat client v"+conf.Version, "###")
	fmt.Println("############################")

	dispatcher := commands.NewDispatcher()
	heartbeatInterval := time.Duration(conf.HeartbeatIntervalInSeconds) * time.Second
	readDeadline := heartbeatInterval * 3

	for {
		conn, err := socket.ConnectToServer(conf)

		if err != nil {
			timeToWait := time.Duration(conf.WaitTimeUntilServerConnectionRetryInSeconds) * time.Second
			fmt.Printf("Retrying connection in %s ...\n", timeToWait)
			time.Sleep(timeToWait)
			continue
		}

		fmt.Println("Connected to server!")

		pingMsg, err := commands.NewPingMessage(conf.ClientID)
		if err != nil {
			fmt.Println("Error creating ping message:", err)
			socket.CloseConnection(conn)
			continue
		}
		socket.SendMessage(conn, pingMsg)

		done := make(chan struct{})
		go heartbeat(conn, conf.ClientID, heartbeatInterval, done)

		for {
			socket.SetReadDeadline(conn, readDeadline)

			msg, err := socket.ReceiveMessage(conn)
			if err != nil {
				fmt.Println("Connection lost:", err)
				close(done)
				socket.CloseConnection(conn)
				break
			}

			resp, err := dispatcher.Dispatch(msg, conn)
			if err != nil {
				fmt.Println("Dispatch error:", err)
				continue
			}

			// Streaming handlers return nil — they manage the connection directly.
			if resp == nil {
				continue
			}

			data, err := json.Marshal(resp)
			if err != nil {
				fmt.Println("Error marshaling response:", err)
				continue
			}

			socket.SendMessage(conn, string(data)+"\n")
		}
	}

}

func heartbeat(conn *socket.Connection, clientID string, interval time.Duration, done chan struct{}) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			msg, err := commands.NewPingMessage(clientID)
			if err != nil {
				continue
			}
			if err := socket.SendMessage(conn, msg); err != nil {
				fmt.Println("Heartbeat failed:", err)
				return
			}
			fmt.Println("Heartbeat sent")
		}
	}
}
