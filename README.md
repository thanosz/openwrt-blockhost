# OpenWRT NFT Block/Unblock Web Application

A Go web application that provides a web interface to block and unblock IP addresses using the `/usr/local/bin/blockhost.sh` script, with built-in network list scanning and DNS resolution.

## Features

- Clean, modern web interface
- **Network List Scanner**: Lists hosts on 10.11.12.0/24 network with DNS entries (like `nmap -sL`)
- **Custom IP Entry**: Special entry at the top of the list to block/unblock any IP address
- **DNS-First Display**: Shows hostname prominently with IP address below
- **Smart Button States**: Block/Unblock buttons automatically enabled/disabled based on current block status
- **Individual Host Controls**: Block/Unblock buttons for each host
- **Filtered Results**: Only displays hosts that have DNS entries
- **Alphabetical Sorting**: Hosts sorted by hostname for easy navigation
- Runs on port 8081
- Executes shell commands to block/unblock any IP address
- Visual feedback for successful/failed operations
- Concurrent DNS lookups for fast scanning
- Real-time scan results with AJAX updates
- Passive scanning - no packets sent to target hosts
- **Cache Expiration**: Scan results cached for 1 hour, then automatically cleared
- **Mobile Optimized**: Fully responsive design for smartphones and tablets

## Prerequisites

- Go 1.21 or higher
- The `/usr/local/bin/blockhost.sh` script must exist and be executable
- Sufficient permissions to run the blockhost.sh script (may require sudo)

## Installation

1. Clone or download this repository
2. Navigate to the project directory

## Running the Application

### Standard Run
```bash
go run main.go
```

### Build and Run
```bash
go build -o blockhost-web
./blockhost-web
```

### Run with sudo (if required for script execution)
```bash
sudo go run main.go
# or
sudo ./blockhost-web
```

## Usage

1. Start the application
2. Open your web browser and navigate to: `http://localhost:8081`
3. Click the **Scan Network** button to discover hosts on 10.11.12.0/24
4. Wait for the scan to complete (typically 10-30 seconds)
5. View the list of hosts:
   - **Custom IP Entry** (highlighted in blue at the top): Enter any IP address to block/unblock
   - **Scanned Hosts** (alphabetically sorted): Hostname displayed prominently with IP below
6. **To block/unblock a custom IP:**
   - Enter the IP address in the "Custom IP Address" field
   - Click **Block** or **Unblock** button
7. **To block/unblock a scanned host:**
   - Click **Block** button (enabled only if host is not blocked)
   - Click **Unblock** button (enabled only if host is already blocked)
   - Buttons automatically update after each operation

The application will display success or error messages after each operation.

## Network List Scanning

The network scanner performs a passive list scan (similar to `nmap -sL`):
- **Passive scanning**: No packets are sent to target hosts
- **DNS resolution only**: Performs reverse DNS lookup for each IP in the subnet
- **Filtered results**: Only shows hosts that have DNS entries
- **Alphabetical sorting**: Results sorted by hostname for easy navigation
- Scans all 254 possible host addresses (10.11.12.1 - 10.11.12.254)
- Displays hostname prominently with IP address below
- Concurrent DNS lookups for fast results
- Safe to use - won't trigger security alerts or firewalls
- Results are cached for 1 hour and displayed in a scrollable list
- Cache automatically expires after 1 hour - rescan required for fresh results
- Custom IP entry at the top allows blocking/unblocking any IP address
- Individual Block/Unblock buttons for each host
- **Button State Management**:
  - Queries blocked IPs using `/usr/local/bin/blockhost.sh list_blocked all`
  - Block button disabled if host is already blocked
  - Unblock button disabled if host is not blocked
  - Button states refresh automatically after each block/unblock operation
  - Blocked IPs not in the scanned list are automatically added with hostname "Unknown"

## Configuration

To modify the configuration, edit the constants in `main.go`:

```go
const (
    port          = ":8081"                     // Change the port
    scriptPath    = "/usr/local/bin/blockhost.sh"  // Change script path
    network       = "10.11.12.0/24"             // Change the network to scan
    cacheDuration = 1 * time.Hour               // Change cache expiration time
)
```

## Security Notes

- This application executes shell commands and should be run in a trusted environment
- List scanning is passive and safe - no packets sent to target hosts
- Only hosts with DNS entries will be displayed in the scan results
- DNS resolution requires proper network configuration
- Consider implementing authentication if exposing to a network
- Ensure proper file permissions on the blockhost.sh script
- Running on port 8081 typically does not require root/administrator privileges

## License

This project is provided as-is for use with OpenWRT systems.