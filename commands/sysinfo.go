package commands

import (
	"encoding/json"

	"github.com/viher3/gorat-client/system"
)

func HandleSysinfo(payload json.RawMessage) (*Response, error) {
	return &Response{
		Action:  "sysinfo",
		Payload: system.GetFullInfo(),
	}, nil
}
