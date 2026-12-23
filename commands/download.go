package commands

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
)

type downloadPayload struct {
	Path string `json:"path"`
}

type downloadResult struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	Size    int64  `json:"size"`
	Error   string `json:"error,omitempty"`
}

func HandleDownload(payload json.RawMessage) (*Response, error) {
	var p downloadPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, fmt.Errorf("invalid download payload: %w", err)
	}

	data, err := os.ReadFile(p.Path)
	if err != nil {
		return &Response{
			Action:  "download",
			Payload: downloadResult{Path: p.Path, Error: err.Error()},
		}, nil
	}

	return &Response{
		Action: "download",
		Payload: downloadResult{
			Path:    p.Path,
			Content: base64.StdEncoding.EncodeToString(data),
			Size:    int64(len(data)),
		},
	}, nil
}
