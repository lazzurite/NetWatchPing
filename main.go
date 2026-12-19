package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/net/http2"
	//http2 is deprecated but actual net doesn't have Ping method

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/oschwald/geoip2-golang"
)

func LoadTargets(filename string) ([]Target, error) {
	// Read and decodethe JSON file
	file, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var targets []Target
	if err := json.Unmarshal(file, &targets); err != nil {
		return nil, err
	}

	return targets, nil
}

func SaveTargets(filename string, targets []Target) error {
	// Encode the targets to JSON
	data, err := json.MarshalIndent(targets, "", "  ")
	if err != nil {
		return err
	}

	// Write the JSON data to the file
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return err
	}
	return nil
}

func main() {
	Targets := []Target{{Name: "Google", Address: "google.com"}}
	loadedTargets, err := LoadTargets("targets.json")
	if err != nil {
		fmt.Println("Error loading targets: ", err)
	} else {
		Targets = loadedTargets
	}
	ticker := time.NewTicker(3 * time.Second)
	db, err := geoip2.Open("GeoIP.mmdb")
	if err != nil {
		db = nil
	}

	//Building a Fyne window
	a := app.New()
	w := a.NewWindow("NetWatchPing by lazzurite v1.3.1")
	w.Resize(fyne.NewSize(1200, 600))
	statusLabel := widget.NewLabel("Checking servers...")
	statusLabel.TextStyle = fyne.TextStyle{Monospace: true}
	infoLabel := widget.NewLabel("")
	addLabel := widget.NewLabel("Add a server\n")
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Add a server name, for example Microsoft")
	addressEntry := widget.NewEntry()
	addressEntry.SetPlaceHolder("Add a server address, for example microsoft.com")
	//Port now added right in the ConnectTCP func
	addButton := widget.NewButton("Add server", func() {
		//A button that adds a server with the nem and address you wrote below
		target := Target{
			Name:    nameEntry.Text,
			Address: addressEntry.Text,
		}
		if target.Name == "" || target.Address == "" {
			infoLabel.SetText("Please enter a valid server name and address in format <microsoft.com>")
		} else {
			Targets = append(Targets, target)
			SaveTargets("targets.json", Targets)
			infoLabel.SetText(fmt.Sprintf("Added server: %s (%s)", target.Name, target.Address))
			nameEntry.SetText("")
			addressEntry.SetText("")
		}
	})
	delLabel := widget.NewLabel("Delete a server\n")
	delEntry := widget.NewEntry()
	delEntry.SetPlaceHolder("Delete a server by name, for example Microsoft")
	delButton := widget.NewButton("Delete server", func() {
		//A button that deletes a server with the name you wrote below
		if len(Targets) > 0 {
			for i, target := range Targets {
				if target.Name == delEntry.Text {
					Targets = append(Targets[:i], Targets[i+1:]...)
					SaveTargets("targets.json", Targets)
					infoLabel.SetText(fmt.Sprintf("Deleted server: %s", delEntry.Text))
					delEntry.SetText("")
					h2Mu.Lock()
					cc, exists := h2Conns[target.Address]
					if exists {
						cc.Close()
						delete(h2Conns, target.Address)
					}
					h2Mu.Unlock()
					return
				}
			}
		} else {
			infoLabel.SetText("No servers to delete.")
		}
	})
	w.SetContent(container.NewVBox(statusLabel, addLabel, nameEntry, addressEntry, addButton, delLabel, delEntry, delButton, infoLabel))

	go func() {
		defer func() { //If a reconnection caused a crash
			if r := recover(); r != nil {
				fmt.Println("Recovered:", r)
				statusLabel.SetText(string(debug.Stack()))
			}
		}()

		// Initial check before the ticker starts
		check := CheckAll(Targets, db)
		fyne.Do(func() {
			statusLabel.SetText(check)
		})
		for range ticker.C {
			// Creating a goroutine to check the servers every 5 seconds and update the label with the results
			check = CheckAll(Targets, db)
			fyne.Do(func() {
				statusLabel.SetText(check)

				//If something stretched the window
				currentHeight := w.Canvas().Size().Height
				w.Resize(fyne.NewSize(1200, currentHeight))
			})
		}
	}()

	w.ShowAndRun()
}

type Target struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}
type CheckResult struct {
	Target       Target
	DurationTCP  time.Duration
	DurationTLS  time.Duration
	DurationHTTP time.Duration
	ErrorTCP     error
	ErrorTLS     error
	ErrorHTTP    error
	Region       string
}

func ConnectTCP(network, address string, timeout time.Duration) (time.Duration, error) {
	// Measure the time taken to establish a TCP connection
	start := time.Now()

	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return 0, err
	}
	duration := time.Since(start)

	defer conn.Close()

	return duration, nil
}

func ConnectTLS(address string, timeout time.Duration) (time.Duration, error) {
	//Measure the time to establish a TLS handshake
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		host = address
		port = "443"
	}
	rawConn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), timeout)
	if err != nil {
		return 0, err
	}
	tlsConn := tls.Client(rawConn, &tls.Config{
		ServerName: host,
	})
	defer tlsConn.Close()
	if err := tlsConn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return 0, err
	}

	start := time.Now()
	if err := tlsConn.Handshake(); err != nil {
		return 0, err
	}
	duration := time.Since(start)

	return duration, nil
}

var (
	//Createx a Mux tunnel for protecting connections from concurrency access
	h2Mu sync.Mutex
	//Map with existing connections
	h2Conns     = make(map[string]*http2.ClientConn)
	h2Transport = &http2.Transport{}
)

// HTTP2 here keeps the connection warm for getting the true ping
func dialHTTP2(address string, timeout time.Duration) (*http2.ClientConn, error) {
	//Helper func for establishing a connection to the server via HTTP/2
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		host = address
		port = "443"
	}

	rawConn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), timeout)
	if err != nil {
		return nil, err
	}
	tlsConn := tls.Client(rawConn, &tls.Config{
		ServerName: host,
		NextProtos: []string{"h2", "http/1.1"},
	})
	if err := tlsConn.SetDeadline(time.Now().Add(timeout)); err != nil {
		tlsConn.Close()
		return nil, err
	}
	if err := tlsConn.Handshake(); err != nil {
		tlsConn.Close()
		return nil, err
	}
	if err := tlsConn.SetDeadline(time.Time{}); err != nil {
		tlsConn.Close()
		return nil, err
	}
	if tlsConn.ConnectionState().NegotiatedProtocol != "h2" {
		tlsConn.Close()
		return nil, errors.New("No HTTP2 support")
	}

	cc, err := h2Transport.NewClientConn(tlsConn)
	if err != nil {
		tlsConn.Close()
		return nil, err
	}
	return cc, nil
}

func ConnectHTTP(address string, timeout time.Duration) (time.Duration, error) {
	//Measures time to send a ping request to the server via HTTP
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	h2Mu.Lock()
	cc, exists := h2Conns[address]
	h2Mu.Unlock()
	if exists {
		start := time.Now()
		err := cc.Ping(ctx)
		duration := time.Since(start)
		if err == nil {
			return duration, nil
		}
		if err != nil {
			h2Mu.Lock()
			delete(h2Conns, address)
			h2Mu.Unlock()
			cc.Close()
		}
	}

	//Creating a new client connection if previous's dead
	newCC, err := dialHTTP2(address, timeout)
	if err != nil {
		return 0, err
	}
	ctx2, cancel2 := context.WithTimeout(context.Background(), timeout)
	defer cancel2()
	start := time.Now()
	err = newCC.Ping(ctx2)
	duration := time.Since(start)
	if err != nil {
		h2Mu.Lock()
		delete(h2Conns, address)
		h2Mu.Unlock()
		newCC.Close()
		return 0, err
	}
	h2Mu.Lock()
	h2Conns[address] = newCC
	h2Mu.Unlock()
	return duration, nil

}

// Func for getting IP's region
func GetCountry(db *geoip2.Reader, addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}

	ip, err := net.LookupIP(host)
	if err != nil || len(ip) == 0 {
		return err.Error()
	}
	check, err := db.Country(ip[0])
	if err != nil {
		return "Error when checking the IP in database"
	}

	return check.Country.IsoCode

}

func CheckAll(Targets []Target, db *geoip2.Reader) string {
	resultChan := make(chan CheckResult, len(Targets))
	for _, target := range Targets {
		go func(t Target) {
			durationTCP, errTCP := ConnectTCP("tcp", t.Address+":443", 5*time.Second)
			var durationTLS time.Duration
			var errTLS error
			if errTCP == nil {
				durationTLS, errTLS = ConnectTLS(t.Address, 5*time.Second)
			}
			var durationHTTP time.Duration
			var errHTTP error
			if errTCP == nil && errTLS == nil {
				durationHTTP, errHTTP = ConnectHTTP(t.Address, 5*time.Second)
			}
			var region string
			if db == nil {
				region = ""
			} else {
				region = GetCountry(db, t.Address)
			}
			resultChan <- CheckResult{
				Target:       t,
				DurationTCP:  durationTCP,
				DurationTLS:  durationTLS,
				DurationHTTP: durationHTTP,
				ErrorTCP:     errTCP,
				ErrorTLS:     errTLS,
				ErrorHTTP:    errHTTP,
				Region:       region,
			}
		}(target)
	}
	var results []CheckResult

	for i := 0; i < len(Targets); i++ {
		results = append(results, <-resultChan)
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].Target.Name < results[j].Target.Name
	})

	var output string
	// Put the output into a string so Fyne can display it in a label
	output += fmt.Sprintf("Last check at: %s\n", time.Now().Format("15:04:05"))
	output += fmt.Sprintf("%-20s %-30s %-10s %-8s %-15s %-15s %-15s\n", "Name", "Address", "Status", "Region", "Duration(TCP)", "Duration(TLS)", "Duration(HTTP)")
	output += fmt.Sprintf("-----------------------------------------------------------------------------------------------------------------------------------------\n")
	for _, result := range results {
		region := result.Region
		if region == "" {
			region = "-"
		}
		if result.ErrorTCP != nil {
			errText := formatErr(result.ErrorTCP)
			output += fmt.Sprintf("%-20s %-30s %-10s %-8s %-15s %-15s %-15s\n", result.Target.Name, result.Target.Address, "Offline", region, errText, errText, errText)
		} else if result.ErrorTLS != nil {
			if isConnReset(result.ErrorTLS) {
				output += fmt.Sprintf("%-20s %-30s %-10s %-8s %-15s %-15s %-15s\n", result.Target.Name, result.Target.Address, "Online", region, result.DurationTCP.Round(time.Millisecond), "Reconnecting", formatErr(result.ErrorHTTP))
			} else {
				output += fmt.Sprintf("%-20s %-30s %-10s %-8s %-15s %-15s %-15s\n", result.Target.Name, result.Target.Address, "Offline", region, result.DurationTCP.Round(time.Millisecond), formatErr(result.ErrorTLS), formatErr(result.ErrorHTTP))
			}
		} else if result.ErrorHTTP != nil {
			output += fmt.Sprintf("%-20s %-30s %-10s %-8s %-15s %-15s %-15s\n", result.Target.Name, result.Target.Address, "Online", region, result.DurationTCP.Round(time.Millisecond), result.DurationTLS.Round(time.Millisecond), formatErr(result.ErrorHTTP))
		} else {
			output += fmt.Sprintf("%-20s %-30s %-10s %-8s %-15s %-15s %-15s\n", result.Target.Name, result.Target.Address, "Online", region, result.DurationTCP.Round(time.Millisecond), result.DurationTLS.Round(time.Millisecond), result.DurationHTTP.Round(time.Millisecond))
		}
	}

	return output
}

// Formating huge timeout error to just Timeout
func formatErr(err error) string {
	//os.IsTimeout returns bool if there are signs of timeout
	if err == nil {
		return "-"
	}
	if os.IsTimeout(err) {
		return "Timeout"
	}
	return err.Error()
}

func isConnReset(err error) bool {
	return errors.Is(err, syscall.ECONNRESET) || strings.Contains(strings.ToLower(err.Error()), "connection reset") ||
		strings.Contains(strings.ToLower(err.Error()), "forcibly closed") ||
		strings.Contains(strings.ToLower(err.Error()), "protocol error") ||
		strings.Contains(strings.ToLower(err.Error()), "EOF") ||
		strings.Contains(strings.ToLower(err.Error()), "handshake") ||
		strings.Contains(strings.ToLower(err.Error()), ">")
}
