package commands

import (
	"encoding/json"
)

type pingPayload struct {
	ClientID string `json:"client_id"`
}

func NewPingMessage(clientID string) (string, error) {
	resp := Response{
		Action: "ping",
		Payload: pingPayload{
			ClientID: clientID,
		},
	}
	data, err := json.Marshal(resp)
	if err != nil {
		return "", err
	}
	return string(data) + "\n", nil
}

func HandlePing(payload json.RawMessage) (*Response, error) {
	return &Response{
		Action:  "pong",
		Payload: map[string]string{"status": "alive"},
	}, nil
}
