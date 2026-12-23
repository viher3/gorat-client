package commands

import (
	"encoding/json"
	"fmt"
	"os"
)

type cdPayload struct {
	Path string `json:"path"`
}

func HandleCd(payload json.RawMessage) (*Response, error) {
	var p cdPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, fmt.Errorf("invalid cd payload: %w", err)
	}

	if err := os.Chdir(p.Path); err != nil {
		return &Response{
			Action:  "cd",
			Payload: map[string]string{"error": err.Error()},
		}, nil
	}

	cwd, _ := os.Getwd()
	return &Response{
		Action:  "cd",
		Payload: map[string]string{"path": cwd},
	}, nil
}
