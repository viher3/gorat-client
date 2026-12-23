package commands

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type uploadPayload struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

func HandleUpload(payload json.RawMessage) (*Response, error) {
	var p uploadPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, fmt.Errorf("invalid upload payload: %w", err)
	}

	data, err := base64.StdEncoding.DecodeString(p.Content)
	if err != nil {
		return &Response{
			Action:  "upload",
			Payload: map[string]string{"error": "invalid base64: " + err.Error()},
		}, nil
	}

	dir := filepath.Dir(p.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return &Response{
			Action:  "upload",
			Payload: map[string]string{"error": err.Error()},
		}, nil
	}

	if err := os.WriteFile(p.Path, data, 0644); err != nil {
		return &Response{
			Action:  "upload",
			Payload: map[string]string{"error": err.Error()},
		}, nil
	}

	return &Response{
		Action: "upload",
		Payload: map[string]string{
			"path":   p.Path,
			"status": "ok",
			"size":   fmt.Sprintf("%d", len(data)),
		},
	}, nil
}
