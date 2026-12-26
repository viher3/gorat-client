package commands

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	iolib "io"
	"os"
)

type requestFilePayload struct {
	TransferID string `json:"transfer_id"`
	SourcePath string `json:"source_path"`
	ChunkSize  int    `json:"chunk_size"`
}

type transferStartPayload struct {
	TransferID string `json:"transfer_id"`
	Offset     int64  `json:"offset"`
	ChunkSize  int    `json:"chunk_size"`
}

type transferCancelPayload struct {
	TransferID string `json:"transfer_id"`
	Reason     string `json:"reason"`
}

// transferState tracks active file transfers between request_file and
// transfer_start messages. Only one transfer at a time (blocking model).
type transferState struct {
	sourcePath string
	fileSize   int64
	modTime    int64
}

var activeTransfers = make(map[string]*transferState)

func RegisterFileTransfer(d *Dispatcher) {
	d.Register("request_file", HandleRequestFile)
	d.RegisterStreaming("transfer_start", HandleTransferStart)
	d.Register("transfer_cancel", HandleTransferCancel)
}

// HandleRequestFile responds with file metadata (size, SHA-256, mtime).
func HandleRequestFile(payload json.RawMessage) (*Response, error) {
	var p requestFilePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, fmt.Errorf("invalid request_file payload: %w", err)
	}

	info, err := os.Stat(p.SourcePath)
	if err != nil {
		return &Response{
			Action: "file_metadata",
			Payload: map[string]any{
				"transfer_id": p.TransferID,
				"error":       err.Error(),
			},
		}, nil
	}

	if info.IsDir() {
		return &Response{
			Action: "file_metadata",
			Payload: map[string]any{
				"transfer_id": p.TransferID,
				"error":       "path is a directory",
			},
		}, nil
	}

	hash, err := hashFileSHA256(p.SourcePath)
	if err != nil {
		return &Response{
			Action: "file_metadata",
			Payload: map[string]any{
				"transfer_id": p.TransferID,
				"error":       "failed to hash file: " + err.Error(),
			},
		}, nil
	}

	// Save state for the upcoming transfer_start handler.
	activeTransfers[p.TransferID] = &transferState{
		sourcePath: p.SourcePath,
		fileSize:   info.Size(),
		modTime:    info.ModTime().Unix(),
	}

	return &Response{
		Action: "file_metadata",
		Payload: map[string]any{
			"transfer_id": p.TransferID,
			"size":        info.Size(),
			"sha256":      hash,
			"mod_time":    info.ModTime().Unix(),
		},
	}, nil
}

// HandleTransferStart is a streaming handler that sends file chunks.
func HandleTransferStart(payload json.RawMessage, conn MessageIO) error {
	var p transferStartPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return fmt.Errorf("invalid transfer_start payload: %w", err)
	}

	chunkSize := p.ChunkSize
	if chunkSize <= 0 {
		chunkSize = 65536
	}

	state, ok := activeTransfers[p.TransferID]
	if !ok {
		return sendTransferError(conn, p.TransferID, "unknown transfer (no prior request_file)")
	}

	f, err := os.Open(state.sourcePath)
	if err != nil {
		return sendTransferError(conn, p.TransferID, "failed to open file: "+err.Error())
	}
	defer f.Close()

	currentInfo, err := f.Stat()
	if err != nil {
		return sendTransferError(conn, p.TransferID, "failed to stat file: "+err.Error())
	}
	if currentInfo.Size() != state.fileSize || currentInfo.ModTime().Unix() != state.modTime {
		delete(activeTransfers, p.TransferID)
		return sendTransferError(conn, p.TransferID, "file changed since metadata was sent")
	}

	if p.Offset > 0 {
		if _, err := f.Seek(p.Offset, iolib.SeekStart); err != nil {
			return sendTransferError(conn, p.TransferID, "failed to seek: "+err.Error())
		}
	}

	buf := make([]byte, chunkSize)
	offset := p.Offset
	index := int64(0)

	for offset < state.fileSize {
		// Re-check file to detect modifications mid-transfer.
		checkInfo, err := os.Stat(state.sourcePath)
		if err != nil || checkInfo.Size() != state.fileSize || checkInfo.ModTime().Unix() != state.modTime {
			delete(activeTransfers, p.TransferID)
			return sendTransferError(conn, p.TransferID, "file modified during transfer")
		}

		n, readErr := f.Read(buf)
		if n > 0 {
			chunk := map[string]any{
				"action": "transfer_chunk",
				"payload": map[string]any{
					"transfer_id": p.TransferID,
					"offset":      offset,
					"size":        n,
					"data":        base64.StdEncoding.EncodeToString(buf[:n]),
					"index":       index,
				},
			}
			data, err := json.Marshal(chunk)
			if err != nil {
				return sendTransferError(conn, p.TransferID, "marshal error: "+err.Error())
			}

			if err := conn.SendMessage(string(data) + "\n"); err != nil {
				return fmt.Errorf("send chunk failed: %w", err)
			}

			// Wait for server response.
			if err := waitForChunkAck(conn, p.TransferID); err != nil {
				return err
			}

			offset += int64(n)
			index++
		}

		if readErr == iolib.EOF {
			break
		}
		if readErr != nil {
			delete(activeTransfers, p.TransferID)
			return sendTransferError(conn, p.TransferID, "read error: "+readErr.Error())
		}
	}

	delete(activeTransfers, p.TransferID)
	fmt.Printf("All chunks sent for transfer %s\n", p.TransferID)
	return nil
}

func waitForChunkAck(conn MessageIO, transferID string) error {
	for {
		raw, err := conn.ReceiveMessage()
		if err != nil {
			return fmt.Errorf("waiting for chunk_ack: %w", err)
		}

		var msg struct {
			Action  string `json:"action"`
			Payload struct {
				TransferID string `json:"transfer_id"`
				Offset     int64  `json:"offset"`
				Reason     string `json:"reason"`
				Error      string `json:"error"`
			} `json:"payload"`
		}
		if err := json.Unmarshal([]byte(raw), &msg); err != nil {
			fmt.Println("Warning: unparseable message during transfer:", raw)
			continue
		}

		switch msg.Action {
		case "chunk_ack":
			return nil
		case "transfer_cancel":
			delete(activeTransfers, transferID)
			return fmt.Errorf("transfer cancelled by server: %s", msg.Payload.Reason)
		case "transfer_completed":
			delete(activeTransfers, transferID)
			fmt.Println("Transfer completed:", transferID)
			return fmt.Errorf("transfer completed")
		case "transfer_error":
			delete(activeTransfers, transferID)
			return fmt.Errorf("server error: %s", msg.Payload.Error)
		default:
			// Non-transfer message — skip during active transfer.
			fmt.Println("Ignoring message during transfer:", msg.Action)
		}
	}
}

// HandleTransferCancel handles a cancel message from the server.
func HandleTransferCancel(payload json.RawMessage) (*Response, error) {
	var p transferCancelPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	delete(activeTransfers, p.TransferID)
	fmt.Printf("Transfer %s cancelled: %s\n", p.TransferID, p.Reason)
	return nil, nil
}

func sendTransferError(conn MessageIO, transferID, errMsg string) error {
	msg := map[string]any{
		"action": "transfer_error",
		"payload": map[string]any{
			"transfer_id": transferID,
			"error":       errMsg,
		},
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return conn.SendMessage(string(data) + "\n")
}

func hashFileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := iolib.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
