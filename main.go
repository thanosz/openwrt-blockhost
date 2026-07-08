package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	port          = ":8081"
	scriptPath    = "/usr/local/bin/blockhost.sh"
	network       = "10.11.12.0/24"
	cacheDuration = 30 * time.Minute
)

type Host struct {
	IP       string `json:"ip"`
	Hostname string `json:"hostname"`
	Blocked  bool   `json:"blocked"`
}

type PageData struct {
	IP          string
	Message     string
	MessageType string
	Hosts       []Host
	Scanning    bool
}

var (
	cachedHosts    []Host
	cacheMutex     sync.RWMutex
	lastScan       time.Time
	blockedIPs     map[string]bool
	blockedMutex   sync.RWMutex
	lastBlockCheck time.Time
)

var htmlTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Host Block/Unblock</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            margin: 0;
            padding: 20px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
        }
        .container {
            background: white;
            padding: 40px;
            border-radius: 10px;
            box-shadow: 0 10px 25px rgba(0,0,0,0.2);
            text-align: center;
            width: 100%;
            max-width: 800px;
            box-sizing: border-box;
        }
        h1 {
            color: #333;
            margin-bottom: 30px;
            font-size: 24px;
        }
        h2 {
            color: #555;
            margin-top: 40px;
            margin-bottom: 20px;
            font-size: 20px;
        }
        .input-group {
            margin-bottom: 30px;
        }
        label {
            display: block;
            color: #555;
            font-weight: bold;
            margin-bottom: 10px;
            text-align: left;
        }
        input[type="text"] {
            width: 100%;
            padding: 12px;
            font-size: 16px;
            border: 2px solid #ddd;
            border-radius: 5px;
            box-sizing: border-box;
            transition: border-color 0.3s ease;
        }
        input[type="text"]:focus {
            outline: none;
            border-color: #667eea;
        }
        .scan-section {
            margin-bottom: 30px;
        }
        .scan-btn {
            padding: 15px 40px;
            font-size: 16px;
            font-weight: bold;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            transition: all 0.3s ease;
            background-color: #3498db;
            color: white;
        }
        .scan-btn:hover {
            background-color: #2980b9;
            transform: translateY(-2px);
            box-shadow: 0 5px 15px rgba(52, 152, 219, 0.4);
        }
        .scan-btn:disabled {
            opacity: 0.5;
            cursor: not-allowed;
            transform: none !important;
        }
        .message {
            margin-top: 20px;
            padding: 10px;
            border-radius: 5px;
            font-weight: bold;
        }
        .success {
            background-color: #d4edda;
            color: #155724;
        }
        .error {
            background-color: #f8d7da;
            color: #721c24;
        }
        .info {
            background-color: #d1ecf1;
            color: #0c5460;
        }
        .hosts-section {
            margin-top: 40px;
            text-align: left;
        }
        .hosts-list {
            max-height: 60vh;
            overflow-y: auto;
            border: 2px solid #ddd;
            border-radius: 5px;
            padding: 10px;
            background-color: #f8f9fa;
        }
        .host-item {
            display: flex;
            justify-content: space-between;
            align-items: center;
            padding: 12px;
            margin: 5px 0;
            background: white;
            border-radius: 5px;
            border: 1px solid #e0e0e0;
            transition: all 0.2s ease;
            flex-wrap: wrap;
            gap: 10px;
        }
        .host-item:hover {
            background-color: #f8f9fa;
        }
        .host-info {
            flex: 1;
            min-width: 150px;
        }
        .host-name {
            font-size: 16px;
            font-weight: bold;
            color: #333;
            margin-bottom: 4px;
        }
        .host-ip {
            font-family: monospace;
            font-size: 13px;
            color: #666;
        }
        .host-actions {
            display: flex;
            gap: 10px;
            flex-wrap: wrap;
        }
        .host-btn {
            padding: 8px 20px;
            font-size: 14px;
            font-weight: bold;
            border: none;
            border-radius: 4px;
            cursor: pointer;
            transition: all 0.2s ease;
            white-space: nowrap;
        }
        .host-block-btn {
            background-color: #e74c3c;
            color: white;
        }
        .host-block-btn:hover {
            background-color: #c0392b;
        }
        .host-unblock-btn {
            background-color: #27ae60;
            color: white;
        }
        .host-unblock-btn:hover {
            background-color: #229954;
        }
        .host-btn:disabled {
            opacity: 0.5;
            cursor: not-allowed;
        }
        .loading {
            text-align: center;
            padding: 20px;
            color: #666;
        }
        .spinner {
            border: 3px solid #f3f3f3;
            border-top: 3px solid #3498db;
            border-radius: 50%;
            width: 40px;
            height: 40px;
            animation: spin 1s linear infinite;
            margin: 20px auto;
        }
        @keyframes spin {
            0% { transform: rotate(0deg); }
            100% { transform: rotate(360deg); }
        }
        .scan-info {
            font-size: 12px;
            color: #666;
            margin-top: 10px;
        }
        
        /* Mobile Responsive Styles */
        @media (max-width: 768px) {
            body {
                padding: 10px;
            }
            .container {
                padding: 20px;
                min-width: unset;
            }
            h1 {
                font-size: 20px;
                margin-bottom: 20px;
            }
            h2 {
                font-size: 18px;
                margin-top: 30px;
                margin-bottom: 15px;
            }
            .scan-btn {
                padding: 12px 30px;
                font-size: 14px;
                width: 100%;
            }
            .hosts-list {
                max-height: 50vh;
                padding: 5px;
            }
            .host-item {
                padding: 10px;
                flex-direction: column;
                align-items: flex-start;
            }
            .host-info {
                width: 100%;
                margin-bottom: 10px;
            }
            .host-name {
                font-size: 14px;
            }
            .host-ip {
                font-size: 12px;
            }
            .host-actions {
                width: 100%;
                justify-content: stretch;
            }
            .host-actions form {
                flex: 1;
            }
            .host-btn {
                width: 100%;
                padding: 10px;
                font-size: 13px;
            }
            .message {
                font-size: 14px;
                padding: 8px;
            }
        }
        
        @media (max-width: 480px) {
            .container {
                padding: 15px;
            }
            h1 {
                font-size: 18px;
            }
            h2 {
                font-size: 16px;
            }
            .scan-btn {
                padding: 10px 20px;
                font-size: 13px;
            }
            .host-name {
                font-size: 13px;
            }
            .host-ip {
                font-size: 11px;
            }
            .host-btn {
                padding: 8px;
                font-size: 12px;
            }
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>Host Control Panel</h1>
        <div class="scan-section">
            <button type="button" class="scan-btn" onclick="scanNetwork()">Scan Network</button>
        </div>
        {{if .Message}}
        <div class="message {{.MessageType}}">{{.Message}}</div>
        {{end}}
        
        <div class="hosts-section">
            <h2>Network Hosts (10.11.12.0/24)</h2>
            <div id="hosts-container">
                {{if .Scanning}}
                <div class="loading">
                    <div class="spinner"></div>
                    <p>Scanning network... This may take a minute.</p>
                </div>
                {{else if .Hosts}}
                <div class="hosts-list">
                    <!-- Custom IP Entry -->
                    <div class="host-item" style="background-color: #f0f8ff; border: 2px solid #3498db;">
                        <div class="host-info">
                            <div class="host-name">Custom IP Address</div>
                            <input type="text" id="custom-ip" placeholder="Enter IP address (e.g., 192.168.1.100)"
                                   pattern="^(?:[0-9]{1,3}\.){3}[0-9]{1,3}$"
                                   style="width: 100%; padding: 6px; font-family: monospace; font-size: 13px; border: 1px solid #ddd; border-radius: 3px; margin-top: 4px;">
                        </div>
                        <div class="host-actions">
                            <button type="button" class="host-btn host-block-btn" onclick="blockCustomIP()">Block</button>
                            <button type="button" class="host-btn host-unblock-btn" onclick="unblockCustomIP()">Unblock</button>
                        </div>
                    </div>
                    {{range .Hosts}}
                    <div class="host-item">
                        <div class="host-info">
                            <div class="host-name">{{.Hostname}}</div>
                            <div class="host-ip">{{.IP}}</div>
                        </div>
                        <div class="host-actions">
                            <form method="POST" action="/block" style="display: inline;">
                                <input type="hidden" name="ip" value="{{.IP}}">
                                <button type="submit" class="host-btn host-block-btn" {{if .Blocked}}disabled{{end}}>Block</button>
                            </form>
                            <form method="POST" action="/unblock" style="display: inline;">
                                <input type="hidden" name="ip" value="{{.IP}}">
                                <button type="submit" class="host-btn host-unblock-btn" {{if not .Blocked}}disabled{{end}}>Unblock</button>
                            </form>
                        </div>
                    </div>
                    {{end}}
                </div>
                {{else}}
                <div class="message info">
                    Click "Scan Network" to discover hosts on the network
                </div>
                {{end}}
            </div>
        </div>
    </div>
    <script>
        function blockCustomIP() {
            const ip = document.getElementById('custom-ip').value.trim();
            if (!ip) {
                alert('Please enter an IP address');
                return;
            }
            const form = document.createElement('form');
            form.method = 'POST';
            form.action = '/block';
            const input = document.createElement('input');
            input.type = 'hidden';
            input.name = 'ip';
            input.value = ip;
            form.appendChild(input);
            document.body.appendChild(form);
            form.submit();
        }
        
        function unblockCustomIP() {
            const ip = document.getElementById('custom-ip').value.trim();
            if (!ip) {
                alert('Please enter an IP address');
                return;
            }
            const form = document.createElement('form');
            form.method = 'POST';
            form.action = '/unblock';
            const input = document.createElement('input');
            input.type = 'hidden';
            input.name = 'ip';
            input.value = ip;
            form.appendChild(input);
            document.body.appendChild(form);
            form.submit();
        }
        
        function scanNetwork() {
            const container = document.getElementById('hosts-container');
            container.innerHTML = '<div class="loading"><div class="spinner"></div><p>Scanning network... This may take a minute.</p></div>';
            
            fetch('/scan', {method: 'POST'})
                .then(response => response.json())
                .then(data => {
                    if (data.error) {
                        container.innerHTML = '<div class="message error">' + data.error + '</div>';
                        return;
                    }
                    
                    let html = '<div class="hosts-list">';
                    // Add custom IP entry first
                    html += '<div class="host-item" style="background-color: #f0f8ff; border: 2px solid #3498db;">';
                    html += '<div class="host-info">';
                    html += '<div class="host-name">Custom IP Address</div>';
                    html += '<input type="text" id="custom-ip" placeholder="Enter IP address (e.g., 192.168.1.100)" ';
                    html += 'pattern="^(?:[0-9]{1,3}\\.){3}[0-9]{1,3}$" ';
                    html += 'style="width: 100%; padding: 6px; font-family: monospace; font-size: 13px; border: 1px solid #ddd; border-radius: 3px; margin-top: 4px;">';
                    html += '</div>';
                    html += '<div class="host-actions">';
                    html += '<button type="button" class="host-btn host-block-btn" onclick="blockCustomIP()">Block</button>';
                    html += '<button type="button" class="host-btn host-unblock-btn" onclick="unblockCustomIP()">Unblock</button>';
                    html += '</div>';
                    html += '</div>';
                    
                    // Add scanned hosts
                    data.hosts.forEach(host => {
                        html += '<div class="host-item">';
                        html += '<div class="host-info">';
                        html += '<div class="host-name">' + host.hostname + '</div>';
                        html += '<div class="host-ip">' + host.ip + '</div>';
                        html += '</div>';
                        html += '<div class="host-actions">';
                        html += '<form method="POST" action="/block" style="display: inline;">';
                        html += '<input type="hidden" name="ip" value="' + host.ip + '">';
                        html += '<button type="submit" class="host-btn host-block-btn"' + (host.blocked ? ' disabled' : '') + '>Block</button>';
                        html += '</form>';
                        html += '<form method="POST" action="/unblock" style="display: inline;">';
                        html += '<input type="hidden" name="ip" value="' + host.ip + '">';
                        html += '<button type="submit" class="host-btn host-unblock-btn"' + (!host.blocked ? ' disabled' : '') + '>Unblock</button>';
                        html += '</form>';
                        html += '</div>';
                        html += '</div>';
                    });
                    html += '</div>';
                    container.innerHTML = html;
                })
                .catch(error => {
                    container.innerHTML = '<div class="message error">Error scanning network: ' + error + '</div>';
                });
        }
    </script>
</body>
</html>
`

// getBlockedIPs retrieves the list of currently blocked IPs
func getBlockedIPs() map[string]bool {
	blocked := make(map[string]bool)

	cmd := exec.Command(scriptPath, "list_blocked", "all")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("Error getting blocked IPs: %v - %s", err, string(output))
		return blocked
	}

	// Parse output - assuming one IP per line
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		ip := strings.TrimSpace(line)
		if ip != "" {
			blocked[ip] = true
		}
	}

	return blocked
}

// updateBlockedStatus updates the blocked status for all hosts
func updateBlockedStatus(hosts []Host) []Host {
	blockedMutex.Lock()
	defer blockedMutex.Unlock()

	// Refresh blocked IPs list
	blockedIPs = getBlockedIPs()
	lastBlockCheck = time.Now()

	// Create a map of existing host IPs for quick lookup
	existingIPs := make(map[string]bool)
	for i := range hosts {
		existingIPs[hosts[i].IP] = true
		hosts[i].Blocked = blockedIPs[hosts[i].IP]
	}

	// Add any blocked IPs that aren't in the host list
	for ip := range blockedIPs {
		if !existingIPs[ip] {
			hosts = append(hosts, Host{
				IP:       ip,
				Hostname: ip,
				Blocked:  true,
			})
		}
	}

	// Re-sort hosts alphabetically by hostname
	sort.Slice(hosts, func(i, j int) bool {
		return hosts[i].Hostname < hosts[j].Hostname
	})

	return hosts
}

// scanNetwork performs a list scan (like nmap -sL) - DNS resolution only, no probing
func scanNetwork() []Host {
	var hosts []Host
	var wg sync.WaitGroup
	var mutex sync.Mutex

	// Parse the network CIDR
	_, ipnet, err := net.ParseCIDR(network)
	if err != nil {
		log.Printf("Error parsing network: %v", err)
		return hosts
	}

	// Generate all IPs in the range
	for ip := ipnet.IP.Mask(ipnet.Mask); ipnet.Contains(ip); inc(ip) {
		// Skip network and broadcast addresses
		if ip[3] == 0 || ip[3] == 255 {
			continue
		}

		wg.Add(1)
		go func(ip string) {
			defer wg.Done()

			// Perform reverse DNS lookup (passive, no packets sent to target)
			names, err := net.LookupAddr(ip)
			if err == nil && len(names) > 0 {
				hostname := names[0]
				// Remove trailing dot if present
				if len(hostname) > 0 && hostname[len(hostname)-1] == '.' {
					hostname = hostname[:len(hostname)-1]
				}

				// Only add hosts that have DNS entries
				mutex.Lock()
				hosts = append(hosts, Host{
					IP:       ip,
					Hostname: hostname,
					Blocked:  false, // Will be updated later
				})
				mutex.Unlock()
			}
		}(ip.String())
	}

	wg.Wait()

	// Sort hosts alphabetically by hostname
	sort.Slice(hosts, func(i, j int) bool {
		return hosts[i].Hostname < hosts[j].Hostname
	})

	// Update blocked status for all hosts
	hosts = updateBlockedStatus(hosts)

	return hosts
}

// inc increments an IP address
func inc(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

func main() {
	tmpl := template.Must(template.New("index").Parse(htmlTemplate))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		cacheMutex.RLock()
		hosts := cachedHosts
		cacheAge := time.Since(lastScan)
		cacheMutex.RUnlock()

		// Clear cache if expired
		if cacheAge > cacheDuration && len(hosts) > 0 {
			cacheMutex.Lock()
			cachedHosts = nil
			lastScan = time.Time{}
			cacheMutex.Unlock()
			hosts = nil
		}

		data := PageData{
			IP:    "",
			Hosts: hosts,
		}
		tmpl.Execute(w, data)
	})

	http.HandleFunc("/scan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		log.Println("Starting network scan...")
		hosts := scanNetwork()

		cacheMutex.Lock()
		cachedHosts = hosts
		lastScan = time.Now()
		cacheMutex.Unlock()

		log.Printf("Scan complete. Found %d hosts", len(hosts))

		response := map[string]interface{}{
			"hosts": hosts,
			"count": len(hosts),
		}
		json.NewEncoder(w).Encode(response)
	})

	http.HandleFunc("/block", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		ip := r.FormValue("ip")

		cacheMutex.RLock()
		hosts := cachedHosts
		cacheAge := time.Since(lastScan)
		cacheMutex.RUnlock()

		// Clear cache if expired
		if cacheAge > cacheDuration && len(hosts) > 0 {
			cacheMutex.Lock()
			cachedHosts = nil
			lastScan = time.Time{}
			cacheMutex.Unlock()
			hosts = nil
		}

		data := PageData{
			IP:    ip,
			Hosts: hosts,
		}

		if ip == "" {
			data.Message = "Error: IP address is required"
			data.MessageType = "error"
			tmpl.Execute(w, data)
			return
		}

		cmd := exec.Command(scriptPath, "block", ip)
		output, err := cmd.CombinedOutput()

		if err != nil {
			data.Message = fmt.Sprintf("Error blocking host: %v - %s", err, string(output))
			data.MessageType = "error"
		} else {
			data.Message = fmt.Sprintf("Successfully blocked %s", ip)
			data.MessageType = "success"

			// Refresh blocked status for all hosts
			if len(hosts) > 0 {
				hosts = updateBlockedStatus(hosts)
				cacheMutex.Lock()
				cachedHosts = hosts
				cacheMutex.Unlock()
				data.Hosts = hosts
			}
		}

		tmpl.Execute(w, data)
	})

	http.HandleFunc("/unblock", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		ip := r.FormValue("ip")

		cacheMutex.RLock()
		hosts := cachedHosts
		cacheAge := time.Since(lastScan)
		cacheMutex.RUnlock()

		// Clear cache if expired
		if cacheAge > cacheDuration && len(hosts) > 0 {
			cacheMutex.Lock()
			cachedHosts = nil
			lastScan = time.Time{}
			cacheMutex.Unlock()
			hosts = nil
		}

		data := PageData{
			IP:    ip,
			Hosts: hosts,
		}

		if ip == "" {
			data.Message = "Error: IP address is required"
			data.MessageType = "error"
			tmpl.Execute(w, data)
			return
		}

		cmd := exec.Command(scriptPath, "unblock", ip)
		output, err := cmd.CombinedOutput()

		if err != nil {
			data.Message = fmt.Sprintf("Error unblocking host: %v - %s", err, string(output))
			data.MessageType = "error"
		} else {
			data.Message = fmt.Sprintf("Successfully unblocked %s", ip)
			data.MessageType = "success"

			// Refresh blocked status for all hosts
			if len(hosts) > 0 {
				hosts = updateBlockedStatus(hosts)
				cacheMutex.Lock()
				cachedHosts = hosts
				cacheMutex.Unlock()
				data.Hosts = hosts
			}
		}

		tmpl.Execute(w, data)
	})

	log.Printf("Starting server on port %s", port)
	log.Printf("Network: %s", network)
	log.Printf("Script path: %s", scriptPath)
	log.Fatal(http.ListenAndServe(port, nil))
}

// Made with Bob
