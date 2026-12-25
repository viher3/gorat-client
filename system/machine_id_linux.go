//go:build linux
// +build linux

package system

func readOSMachineID() string {
	if id := readMachineIDFile("/etc/machine-id"); id != "" {
		return id
	}
	return readMachineIDFile("/var/lib/dbus/machine-id")
}
