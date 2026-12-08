package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"sort"
	"time"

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
	ticker := time.NewTicker(5 * time.Second)
	db, err := geoip2.Open("GeoIP.mmdb")
	if err != nil {
		db = nil
	}

	//Building a Fyne window
	a := app.New()
	w := a.NewWindow("NetWatchPing by lazzurite")
	w.Resize(fyne.NewSize(1000, 600))
	statusLabel := widget.NewLabel("Checking servers...")
	statusLabel.TextStyle = fyne.TextStyle{Monospace: true}
	infoLabel := widget.NewLabel("")
	addLabel := widget.NewLabel("Add a server\n")
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Add a server name, for example Steam")
	addressEntry := widget.NewEntry()
	addressEntry.SetPlaceHolder("Add a server address, for example store.steampowered.com")
	//Port now added right in the ConnectTCP func
	addButton := widget.NewButton("Add server", func() {
		//A button that adds a server with the nem and address you wrote below
		target := Target{
			Name:    nameEntry.Text,
			Address: addressEntry.Text,
		}
		if target.Name == "" || target.Address == "" {
			infoLabel.SetText("Please enter a valid server name and address in format <store.steampowered.com>")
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
	delEntry.SetPlaceHolder("Delete a server by name, for example Steam")
	delButton := widget.NewButton("Delete server", func() {
		//A button that deletes a server with the name you wrote below
		if len(Targets) > 0 {
			for i, target := range Targets {
				if target.Name == delEntry.Text {
					Targets = append(Targets[:i], Targets[i+1:]...)
					SaveTargets("targets.json", Targets)
					infoLabel.SetText(fmt.Sprintf("Deleted server: %s", delEntry.Text))
					delEntry.SetText("")
					return
				}
			}
		} else {
			infoLabel.SetText("No servers to delete.")
		}
	})
	w.SetContent(container.NewVBox(statusLabel, addLabel, nameEntry, addressEntry, addButton, delLabel, delEntry, delButton, infoLabel))

	go func() {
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
	Target      Target
	DurationTCP time.Duration
	DurationTLS time.Duration
	ErrorTCP    error
	ErrorTLS    error
	Region      string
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

type Site struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Country string `json:"country"`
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
			var region string
			if db == nil {
				region = ""
			} else {
				region = GetCountry(db, t.Address)
			}
			resultChan <- CheckResult{
				Target:      t,
				DurationTCP: durationTCP,
				DurationTLS: durationTLS,
				ErrorTCP:    errTCP,
				ErrorTLS:    errTLS,
				Region:      region,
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
	output += fmt.Sprintf("%-20s %-30s %-10s %-8s %-15s %-15s\n", "Name", "Address", "Status", "Region", "Duration(TCP)", "Duration(TLS)")
	output += fmt.Sprintf("-----------------------------------------------------------------------------------------------------\n")
	for _, result := range results {
		region := result.Region
		if region == "" {
			region = "-"
		}
		if result.ErrorTCP != nil {
			errText := formatErr(result.ErrorTCP)
			output += fmt.Sprintf("%-20s %-30s %-10s %-8s %-15s %-15s\n", result.Target.Name, result.Target.Address, "Offline", region, errText, errText)
		} else if result.ErrorTLS != nil {
			output += fmt.Sprintf("%-20s %-30s %-10s %-8s %-15s %s\n", result.Target.Name, result.Target.Address, "Offline", region, result.DurationTCP.Round(time.Millisecond), formatErr(result.ErrorTLS))
		} else {
			output += fmt.Sprintf("%-20s %-30s %-10s %-8s %-15s %-15s\n", result.Target.Name, result.Target.Address, "Online", region, result.DurationTCP.Round(time.Millisecond), result.DurationTLS.Round(time.Millisecond))
		}
	}

	return output
}

// Formating huge timeout error to just Timeout
func formatErr(err error) string {
	//os.IsTimeout returns bool if there are signs of timeout
	if os.IsTimeout(err) {
		return "Timeout"
	}
	return err.Error()
}
