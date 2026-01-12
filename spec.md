# X11 Over SSH Wrapper Specification

## Overview
`x11-over-ssh-wrapper` is a utility designed to simplify the process of running GUI applications on a remote server via SSH with X11 forwarding. It automates the setup, verification, and execution of X11-enabled SSH sessions.

## Goals
- Provide a seamless "one-command" experience for running remote GUI apps.
- Ensure security by only using SSH's built-in X11 forwarding.
- Automatically handle common pitfalls like missing `DISPLAY` or `.Xauthority` issues.

## Functional Requirements

### 1. Simple Command Execution
The wrapper should allow users to run a command on a remote host with X11 forwarding enabled.
**Syntax:** `xssh <host> [command]`
If no command is provided, it should open an interactive shell.

### 2. Automatic Configuration
- Automatically append `-X` (or `-Y` for trusted forwarding) to the SSH command.
- Optionally enable compression (`-C`).
- Check if a local X server is running before attempting to connect.

### 3. Verification
- Verify that X11 forwarding is actually working on the remote end by checking the `DISPLAY` variable.
- Provide clear error messages if forwarding fails.

### 4. Persistence
- If the connection drops, it should ideally attempt to reconnect or at least notify the user clearly.

## Technical Details

### Implementation Language
Go (Golang) for robust cross-platform support and easy static linking.

### Build System
Bazel, using `rules_go` and `gazelle`.

### Target Platform
Windows (statically cross-compiled).

### Dependencies
- OpenSSH client (or equivalent on Windows like `ssh.exe`).
- A running X server on the local machine (e.g., VcXsrv, Xming).

## User Interface
A CLI tool named `xssh`.

### Example Usage
```bash
# Run firefox on remote host
xssh my-server firefox

# Open interactive shell with X11 forwarding
xssh my-server
```
