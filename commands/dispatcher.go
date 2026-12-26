package commands

import (
	"encoding/json"
	"fmt"
)

// MessageIO abstracts the connection for handlers that need multi-step communication.
type MessageIO interface {
	SendMessage(msg string) error
	ReceiveMessage() (string, error)
}

type CommandHandler func(payload json.RawMessage) (*Response, error)

// StreamingHandler handles actions that require multi-step communication
// (sending/receiving multiple messages). It returns nil response — the
// handler manages the connection directly.
type StreamingHandler func(payload json.RawMessage, io MessageIO) error

type Dispatcher struct {
	handlers          map[string]CommandHandler
	streamingHandlers map[string]StreamingHandler
}

func NewDispatcher() *Dispatcher {
	d := &Dispatcher{
		handlers:          make(map[string]CommandHandler),
		streamingHandlers: make(map[string]StreamingHandler),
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
	RegisterFileTransfer(d)
	return d
}

func (d *Dispatcher) Register(action string, handler CommandHandler) {
	d.handlers[action] = handler
}

func (d *Dispatcher) RegisterStreaming(action string, handler StreamingHandler) {
	d.streamingHandlers[action] = handler
}

// Dispatch handles an incoming message. If the handler is a streaming handler,
// it uses the io interface directly and returns (nil, nil).
func (d *Dispatcher) Dispatch(raw string, io MessageIO) (*Response, error) {
	var msg Message
	if err := json.Unmarshal([]byte(raw), &msg); err != nil {
		return nil, fmt.Errorf("invalid message: %w", err)
	}

	if sh, ok := d.streamingHandlers[msg.Action]; ok {
		return nil, sh(msg.Payload, io)
	}

	handler, ok := d.handlers[msg.Action]
	if !ok {
		return nil, fmt.Errorf("unknown action: %s", msg.Action)
	}

	return handler(msg.Payload)
}
