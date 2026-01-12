package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <host> [command]\n", os.Args[0])
		os.Exit(1)
	}

	host := os.Args[1]
	var command []string
	if len(os.Args) > 2 {
		command = os.Args[2:]
	}

	// 1. Check for local X server
	if !checkXServer() {
		fmt.Fprintf(os.Stderr, "Warning: Local X server not detected. X11 forwarding might fail.\n")
		fmt.Fprintf(os.Stderr, "Ensure an X server (like VcXsrv or Xming) is running on localhost:0 (port 6000).\n")
	}

	// 2. Prepare SSH command
	sshCmd := "ssh"
	if runtime.GOOS == "windows" {
		sshCmd = "ssh.exe"
	}

	args := []string{"-X", "-C", host}
	if len(command) > 0 {
		args = append(args, command...)
	}

	fmt.Printf("Connecting to %s with X11 forwarding...\n", host)

	// 3. Execute SSH
	cmd := exec.Command(sshCmd, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error executing ssh: %v\n", err)
		os.Exit(1)
	}
}

func checkXServer() bool {
	// Try to connect to localhost:6000
	timeout := 100 * time.Millisecond
	conn, err := net.DialTimeout("tcp", "127.0.0.1:6000", timeout)
	if err != nil {
		// Also check if DISPLAY is set, which might point to a different port/host
		display := os.Getenv("DISPLAY")
		if display != "" {
			return true
		}
		return false
	}
	conn.Close()
	return true
}
