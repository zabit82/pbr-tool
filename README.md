# PBR Tool

A simple command-line tool for managing Policy-Based Routing (PBR) rules on Linux systems using the `netlink` library.

## Features

- Add and remove PBR rules based on source or destination IP.
- Automatically creates a dedicated routing table for the rule.
- Lists all active PBR rules with their corresponding gateways.
- Supports both IPv4 and IPv6 (via `netlink` library).

## Installation

### Option 1: Install Script (Linux)

You can download and install the latest compiled release directly to `/usr/local/bin` by running the installation script.

If you have cloned the repository, simply run:
```bash
./install.sh
```

Or you can download and run it directly with curl:
```bash
curl -sL https://raw.githubusercontent.com/zabit82/pbr-tool/main/install.sh | bash
```

### Option 2: Build from Source

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd pbr-tool
   ```

2. **Build the binary**
   ```bash
   go build -o pbr-tool main.go
   ```

## Usage

**Note:** This tool requires root privileges to modify routing tables and rules.

### Add a PBR Rule

Use the `-src` or `-dst` flag to specify the traffic criteria, and `-gw` to specify the gateway.

**Examples:**

```bash
# Route traffic from source 192.168.1.50 through gateway 10.0.0.1
sudo ./pbr-tool -src 192.168.1.50 -gw 10.0.0.1

# Route traffic to destination 8.8.8.8 through gateway 10.0.0.1
sudo ./pbr-tool -dst 8.8.8.8 -gw 10.0.0.1

# Use a custom table ID
sudo ./pbr-tool -src 192.168.1.50 -gw 10.0.0.1 -table 200
```

### List PBR Rules

```bash
# List all PBR rules
sudo ./pbr-tool -l

# List rules for a specific table
sudo ./pbr-tool -l -table 200
```

### Delete a PBR Rule

Use the `-d` flag along with the same criteria used to create the rule.

```bash
# Delete rule for source 192.168.1.50
sudo ./pbr-tool -src 192.168.1.50 -gw 10.0.0.1 -d

# Delete rule for destination 8.8.8.8
sudo ./pbr-tool -dst 8.8.8.8 -gw 10.0.0.1 -d
```

### Help

```bash
sudo ./pbr-tool -h
```
