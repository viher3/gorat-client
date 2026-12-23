package commands

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"
)

type shellPayload struct {
	Command string `json:"command"`
}

type shellResult struct {
	Output string `json:"output"`
	Error  string `json:"error,omitempty"`
}

func HandleShell(payload json.RawMessage) (*Response, error) {
	var p shellPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, fmt.Errorf("invalid shell payload: %w", err)
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", p.Command)
	} else {
		cmd = exec.Command("sh", "-c", p.Command)
	}

	out, err := cmd.CombinedOutput()

	result := shellResult{Output: string(out)}
	if err != nil {
		result.Error = err.Error()
	}

	return &Response{
		Action:  "shell",
		Payload: result,
	}, nil
}
