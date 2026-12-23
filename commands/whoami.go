package commands

import (
	"encoding/json"
	"os"
	"os/user"
	"runtime"
)

type whoamiResult struct {
	Username string `json:"username"`
	UID      string `json:"uid"`
	GID      string `json:"gid"`
	HomeDir  string `json:"home_dir"`
	Hostname string `json:"hostname"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	CWD      string `json:"cwd"`
}

func HandleWhoami(payload json.RawMessage) (*Response, error) {
	u, err := user.Current()
	if err != nil {
		return &Response{
			Action:  "whoami",
			Payload: map[string]string{"error": err.Error()},
		}, nil
	}

	hostname, _ := os.Hostname()
	cwd, _ := os.Getwd()

	return &Response{
		Action: "whoami",
		Payload: whoamiResult{
			Username: u.Username,
			UID:      u.Uid,
			GID:      u.Gid,
			HomeDir:  u.HomeDir,
			Hostname: hostname,
			OS:       runtime.GOOS,
			Arch:     runtime.GOARCH,
			CWD:      cwd,
		},
	}, nil
}
