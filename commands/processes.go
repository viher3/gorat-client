package commands

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

type processEntry struct {
	PID  int    `json:"pid"`
	Name string `json:"name"`
}

func HandleProcesses(payload json.RawMessage) (*Response, error) {
	if runtime.GOOS == "windows" {
		return handleProcessesWindows()
	}
	return handleProcessesLinux()
}

func handleProcessesLinux() (*Response, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return &Response{
			Action:  "processes",
			Payload: map[string]string{"error": err.Error()},
		}, nil
	}

	var procs []processEntry
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		comm, err := os.ReadFile(filepath.Join("/proc", e.Name(), "comm"))
		if err != nil {
			continue
		}
		procs = append(procs, processEntry{
			PID:  pid,
			Name: strings.TrimSpace(string(comm)),
		})
	}

	return &Response{
		Action:  "processes",
		Payload: procs,
	}, nil
}

func handleProcessesWindows() (*Response, error) {
	out, err := exec.Command("tasklist", "/FO", "CSV", "/NH").CombinedOutput()
	if err != nil {
		return &Response{
			Action:  "processes",
			Payload: map[string]string{"error": err.Error()},
		}, nil
	}

	var procs []processEntry
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ",", 3)
		if len(parts) < 2 {
			continue
		}
		name := strings.Trim(parts[0], "\"")
		pid, err := strconv.Atoi(strings.Trim(parts[1], "\""))
		if err != nil {
			continue
		}
		procs = append(procs, processEntry{PID: pid, Name: name})
	}

	return &Response{
		Action:  "processes",
		Payload: procs,
	}, nil
}
