package config

import (
	"flag"
	"fmt"
	"os"

	"github.com/viher3/gorat-client/system"
	"gopkg.in/yaml.v3"
)

type Config struct {
	ServerAddress                               string `yaml:"server_address"`
	ServerConnectionMode                        string `yaml:"mode"`
	TimeoutInSeconds                            int    `yaml:"timeout"`
	WaitTimeUntilServerConnectionRetryInSeconds int    `yaml:"connection_retry_seconds"`
	WaitTimeUntilMessageReadRetryInSeconds      int    `yaml:"message_read_retry_seconds"`
	Version                                     string `yaml:"-"`
	ClientID                                    string `yaml:"-"`
	HeartbeatIntervalInSeconds                  int    `yaml:"heartbeat_interval"`
	TLS                                         bool   `yaml:"tls"`
	TLSSkipVerify                               bool   `yaml:"tls_skip_verify"`
}

const AppVersion = "0.0.1"
const configFile = "config.yml"

func NewConfig() *Config {
	if cfg, ok := loadFromYAML(); ok {
		return cfg
	}
	return loadFromFlags()
}

func loadFromYAML() (*Config, bool) {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, false
	}

	cfg := &Config{
		ServerAddress:                               DefaultServerAddress + ":" + DefaultServerAddressPort,
		ServerConnectionMode:                        ServerConnectionModeSocket,
		TimeoutInSeconds:                            DefaultTimeoutInSeconds,
		WaitTimeUntilServerConnectionRetryInSeconds: 60 * DefaulWaitTimeUntilServerConnectionRetryInMinutes,
		WaitTimeUntilMessageReadRetryInSeconds:      60 * DefaultWaitTimeUntilMessageReadRetryInMinutes,
		HeartbeatIntervalInSeconds:                  DefaultHeartbeatIntervalInSeconds,
		Version:                                     AppVersion,
		ClientID:                                    system.GetOrCreateMachineID(),
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "error parsing %s: %v\n", configFile, err)
		os.Exit(1)
	}

	return cfg, true
}

func loadFromFlags() *Config {
	serverAddress := flag.String("ip", DefaultServerAddress, "IP address to bind the server")
	port := flag.String("port", DefaultServerAddressPort, "Port to bind the server")
	serverConnectionMode := flag.String("mode", ServerConnectionModeSocket, "Server mode (socket or http)")
	useTLS := flag.Bool("tls", false, "Connect using TLS")
	tlsSkipVerify := flag.Bool("tls-skip-verify", false, "Skip TLS certificate verification (dev only)")

	flag.Parse()

	fullServerAddress := *serverAddress + ":" + *port

	return &Config{
		ServerAddress:                               fullServerAddress,
		ServerConnectionMode:                        *serverConnectionMode,
		TimeoutInSeconds:                            DefaultTimeoutInSeconds,
		WaitTimeUntilServerConnectionRetryInSeconds: 60 * DefaulWaitTimeUntilServerConnectionRetryInMinutes,
		WaitTimeUntilMessageReadRetryInSeconds:      60 * DefaultWaitTimeUntilMessageReadRetryInMinutes,
		Version:                                     AppVersion,
		ClientID:                                    system.GetOrCreateMachineID(),
		HeartbeatIntervalInSeconds:                  DefaultHeartbeatIntervalInSeconds,
		TLS:                                         *useTLS,
		TLSSkipVerify:                               *tlsSkipVerify,
	}
}
