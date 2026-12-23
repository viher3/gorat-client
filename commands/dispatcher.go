package commands

import (
	"encoding/json"
	"fmt"
)

type CommandHandler func(payload json.RawMessage) (*Response, error)

type Dispatcher struct {
	handlers map[string]CommandHandler
}

func NewDispatcher() *Dispatcher {
	d := &Dispatcher{
		handlers: make(map[string]CommandHandler),
	}
	d.Register("ping", HandlePing)
	d.Register("sysinfo", HandleSysinfo)
	d.Register("shell", HandleShell)
	d.Register("cd", HandleCd)
	d.Register("ls", HandleLs)
	d.Register("download", HandleDownload)
	d.Register("upload", HandleUpload)
	d.Register("processes", HandleProcesses)
	d.Register("env", HandleEnv)
	d.Register("whoami", HandleWhoami)
	return d
}

func (d *Dispatcher) Register(action string, handler CommandHandler) {
	d.handlers[action] = handler
}

func (d *Dispatcher) Dispatch(raw string) (*Response, error) {
	var msg Message
	if err := json.Unmarshal([]byte(raw), &msg); err != nil {
		return nil, fmt.Errorf("invalid message: %w", err)
	}

	handler, ok := d.handlers[msg.Action]
	if !ok {
		return nil, fmt.Errorf("unknown action: %s", msg.Action)
	}

	return handler(msg.Payload)
}
