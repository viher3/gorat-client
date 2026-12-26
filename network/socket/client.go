package socket

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/viher3/gorat-client/config"
)

const maxMessageSize = 10 * 1024 * 1024 // 10 MB

type Connection struct {
	Conn    net.Conn
	scanner *bufio.Scanner
	mu      sync.Mutex
}

func ConnectToServer(cnf *config.Config) (*Connection, error) {
	fmt.Println("Connecting to the server " + cnf.ServerAddress + " ...")

	timeout := time.Duration(cnf.TimeoutInSeconds) * time.Second
	var conn net.Conn
	var err error

	if cnf.TLS {
		dialer := &net.Dialer{Timeout: timeout}
		tlsCfg := &tls.Config{
			InsecureSkipVerify: cnf.TLSSkipVerify,
		}
		conn, err = tls.DialWithDialer(dialer, "tcp", cnf.ServerAddress, tlsCfg)
	} else {
		conn, err = net.DialTimeout("tcp", cnf.ServerAddress, timeout)
	}

	if err != nil {
		fmt.Println("Error connecting to the server:", err)
		return nil, err
	}

	if cnf.TLS {
		fmt.Println("Connection success (TLS).")
	} else {
		fmt.Println("Connection success.")
	}

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 0, maxMessageSize), maxMessageSize)

	return &Connection{Conn: conn, scanner: scanner}, nil
}

func SendMessage(c *Connection, message string) error {
	return c.SendMessage(message)
}

func ReceiveMessage(c *Connection) (string, error) {
	return c.ReceiveMessage()
}

// SendMessage sends a raw message over the connection (method form).
func (c *Connection) SendMessage(message string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	_, err := c.Conn.Write([]byte(message))
	if err != nil {
		fmt.Println("Error sending message:", err)
	}

	return err
}

// ReceiveMessage reads the next newline-delimited message (method form).
func (c *Connection) ReceiveMessage() (string, error) {
	if c.scanner.Scan() {
		return c.scanner.Text(), nil
	}
	if err := c.scanner.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("connection closed")
}

func SetReadDeadline(c *Connection, d time.Duration) error {
	return c.Conn.SetReadDeadline(time.Now().Add(d))
}

func CloseConnection(c *Connection) error {
	return c.Conn.Close()
}
