# Dimag - Remember Your Terminal Commands

Dimag (दिमाग - meaning "brain" in Hindi) is a CLI tool that helps you save and remember important terminal commands with descriptive messages for future reference.

## Features

- 📝 Save your last terminal command with a message
- 📋 List all saved commands (list/ls)
- 🔍 Search through saved commands
- 📊 View statistics about your command usage
- 🔃 Use saved commands by ID
- 🗑️ Remove commands from history
- ✏️ Manually add commands with messages

## Installation

### Quick Install with curl

```bash
curl -sSL https://raw.githubusercontent.com/dhpradeep/dimag/main/install.sh | bash
```

### Quick Install with wget

```bash
wget -qO- https://raw.githubusercontent.com/dhpradeep/dimag/main/install.sh | bash
```

### Manual Installation

#### Option 1: Download pre-built binary
Download the latest release from [GitHub Releases](https://github.com/dhpradeep/dimag/releases) for your platform.

#### Option 2: Build from source
```bash
git clone https://github.com/dhpradeep/dimag.git
cd dimag
go build -o dimag main.go
sudo mv dimag /usr/local/bin/
```

## Usage

### Save the last command you typed

Dimag captures the previous command you executed in your terminal. Here's how it works:

```bash
# First, run any command in your terminal
$ docker-compose up -d

# Then immediately use dimag to save it with a description
$ dimag "start all containers in background"
✓ Command saved successfully!
Command: docker-compose up -d
Message: start all containers in background
```

Another example:
```bash
# Run a complex git command
$ git log --graph --pretty=format:'%Cred%h%Creset -%C(yellow)%d%Creset %s %Cgreen(%cr) %C(bold blue)<%an>%Creset' --abbrev-commit

# Save it for future reference
$ dimag "beautiful git log with graph"
✓ Command saved successfully!
Command: git log --graph --pretty=format:'%Cred%h%Creset -%C(yellow)%d%Creset %s %Cgreen(%cr) %C(bold blue)<%an>%Creset' --abbrev-commit
Message: beautiful git log with graph
```

### List all saved commands
```bash
$ dimag list
# or use the shorter alias
$ dimag ls
+------+------------------+--------------------------------+------------------------------+
|   ID | Time             | Command                        | Message                      |
+======+==================+================================+==============================+
|    3 | 2024-01-15 14:30 | git log --graph --pretty=fo... | beautiful git log with graph |
+------+------------------+--------------------------------+------------------------------+
|    2 | 2024-01-15 14:25 | docker-compose up -d           | start all containers in b... |
+------+------------------+--------------------------------+------------------------------+
|    1 | 2024-01-15 14:20 | kubectl get pods -A            | check all pods in cluster    |
+------+------------------+--------------------------------+------------------------------+

Total commands: 3
```

### Search for specific commands
```bash
$ dimag search docker
Found 1 matching commands (showing last 10):

+------+------------------+----------------------+---------------------------------+
|   ID | Time             | Command              | Message                         |
+======+==================+======================+=================================+
|    2 | 2024-01-15 14:25 | docker-compose up -d | start all containers in back... |
+------+------------------+----------------------+---------------------------------+
```

### View statistics
```bash
$ dimag stats
==================================================
DIMAG STATISTICS
==================================================
Total commands saved: 25
Days active: 7
Average commands/day: 3.6

Top 10 Commands:
------------------------------
 1. git                8 [████████████████    ] 32.0%
 2. docker             5 [██████████          ] 20.0%
 3. kubectl            4 [████████            ] 16.0%
 4. npm                3 [██████              ] 12.0%
 5. python             2 [████                ] 8.0%
```

### Manually add a command
If you want to save a command without executing it first:
```bash
$ dimag --command "rsync -avz --progress source/ destination/" --message "sync with progress"
✓ Command saved successfully!
Command: rsync -avz --progress source/ destination/
Message: sync with progress
```

### Use a saved command
Retrieve and use a command by its ID:
```bash
# Print command for easy copy/paste (default)
$ dimag use 3
Command: git log --graph --pretty=format:'%Cred%h%Creset -%C(yellow)%d%Creset %s %Cgreen(%cr) %C(bold blue)<%an>%Creset' --abbrev-commit
Message: beautiful git log with graph

✓ Command ready (copy and paste):

git log --graph --pretty=format:'%Cred%h%Creset -%C(yellow)%d%Creset %s %Cgreen(%cr) %C(bold blue)<%an>%Creset' --abbrev-commit

# Execute the command directly
$ dimag use 3 -e
Command: git log --graph --pretty=format:'%Cred%h%Creset -%C(yellow)%d%Creset %s %Cgreen(%cr) %C(bold blue)<%an>%Creset' --abbrev-commit
Message: beautiful git log with graph

Executing command...
[command output appears here]
```

### Remove a saved command
Delete a command from your history by ID:
```bash
$ dimag rm 2
✗ Command removed:
  [2] docker-compose up -d - start all containers in background
```

Note: After removal, all remaining commands are reindexed to maintain sequential IDs.

## How it Works

Dimag reads your shell history to capture the last command you executed. It stores all commands with their messages in a JSON file located at `~/.dimag/commands.json`.

## Requirements

No requirements! Dimag is distributed as a single binary with no dependencies.

## Data Storage

All your saved commands are stored locally in `~/.dimag/commands.json`. This file is created automatically when you first use dimag.

## Building from Source

### Prerequisites
- Go 1.21 or higher

### Build for current platform
```bash
go build -o dimag main.go
```

### Build for multiple platforms
```bash
make release
```

### Other useful commands
```bash
make build    # Build for current platform
make install  # Build and install locally
make clean    # Remove build artifacts
make test     # Run tests
make help     # Show all available commands
```

This will create binaries for:
- Linux (amd64, arm64)
- macOS (amd64, arm64)  
- Windows (amd64)

## Uninstallation

If you want to completely remove dimag from your system:

### Remove the binary
```bash
# Remove the dimag binary
sudo rm /usr/local/bin/dimag
```

### Remove saved data (optional)
```bash
# Remove all saved commands and configuration
rm -rf ~/.dimag
```

### Complete uninstallation in one command
```bash
# Remove both binary and data
sudo rm /usr/local/bin/dimag && rm -rf ~/.dimag
```

That's it! Dimag is completely removed from your system.

## Contributing

Feel free to open issues or submit pull requests!

For maintainers and contributors, see [GIT.md](GIT.md) for:
- Complete Git workflow
- How to create releases and tags
- Version management
- Commit conventions

## License

MIT License
