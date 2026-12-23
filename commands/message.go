package commands

import "encoding/json"

type Message struct {
	Action  string          `json:"action"`
	Payload json.RawMessage `json:"payload"`
}

type Response struct {
	Action  string      `json:"action"`
	Payload interface{} `json:"payload"`
}
