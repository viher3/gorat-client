package commands

import (
	"encoding/json"
	"fmt"
	"os"
)

type lsPayload struct {
	Path string `json:"path"`
}

type fileEntry struct {
	Name  string `json:"name"`
	Size  int64  `json:"size"`
	IsDir bool   `json:"is_dir"`
	Mode  string `json:"mode"`
}

func HandleLs(payload json.RawMessage) (*Response, error) {
	var p lsPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, fmt.Errorf("invalid ls payload: %w", err)
	}

	if p.Path == "" {
		p.Path = "."
	}

	entries, err := os.ReadDir(p.Path)
	if err != nil {
		return &Response{
			Action:  "ls",
			Payload: map[string]string{"error": err.Error()},
		}, nil
	}

	files := make([]fileEntry, 0, len(entries))
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, fileEntry{
			Name:  e.Name(),
			Size:  info.Size(),
			IsDir: e.IsDir(),
			Mode:  info.Mode().String(),
		})
	}

	return &Response{
		Action:  "ls",
		Payload: files,
	}, nil
}
