package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
    "net/url"
	"github.com/jessevdk/go-flags"

)

type Configuration struct {
	Token  string
	ChatID string
}

func readConfig() Configuration {
	file, err := os.Open("config.json")
	if err != nil {
		log.Fatalf("Error opening config file: %v", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	configuration := Configuration{}

	err = decoder.Decode(&configuration)
	if err != nil {
		log.Fatalf("Error reading configuration: %v", err)
	}

	return configuration
}

var token, chatID string

type options struct {
	Interval  int    `short:"i" long:"interval" default:"60" description:"Interval in seconds for checking disk usage"`
	Path      string `short:"p" long:"path" default:"/" description:"Path to monitor disk usage"`
	Threshold int    `short:"t" long:"threshold" default:"90" description:"Threshold for disk usage percentage"`
}

func main() {

	fmt.Println("========================================")
	fmt.Println(" SERVER DISK SPACE MONITORING TOOL")
	fmt.Println("========================================")

	config := readConfig()
	token = config.Token
	chatID = config.ChatID

	var opts options
	_, err := flags.Parse(&opts)
	if err != nil {
		log.Fatalf("Error parsing options: %v", err)
	}

	fmt.Printf("Monitoring Path : %s\n", opts.Path)
	fmt.Printf("Threshold       : %d%%\n", opts.Threshold)
	fmt.Printf("Interval        : %d seconds\n", opts.Interval)
	fmt.Println("Monitoring Started...")
	fmt.Println()
    
	for {

		output, err := exec.Command("df", "-h", opts.Path).Output()
		if err != nil {
			log.Fatalf("Error running df command: %v", err)
		}

		lines := strings.Split(string(output), "\n")
		if len(lines) < 2 {
			log.Fatal("Unexpected df output")
		}

		fields := strings.Fields(lines[1])
		if len(fields) < 5 {
			log.Fatal("Unexpected df output")
		}

		usage, err := strconv.Atoi(strings.TrimSuffix(fields[4], "%"))
		if err != nil {
			log.Fatalf("Error parsing usage: %v", err)
		}

		currentTime := time.Now().Format("2006-01-02 15:04:05")

		if usage >= opts.Threshold {

			fmt.Printf("[%s] ALERT | Disk Usage : %d%%\n", currentTime, usage)

			logMessage := fmt.Sprintf("%s | Path: %s | Usage: %d%% | Status: ALERT",
				currentTime, opts.Path, usage)

			writeLog(logMessage)

			sendTelegramAlert(opts.Threshold, usage)

		} else {

			fmt.Printf("[%s] OK | Disk Usage : %d%%\n", currentTime, usage)

			logMessage := fmt.Sprintf("%s | Path: %s | Usage: %d%% | Status: OK",
				currentTime, opts.Path, usage)

			writeLog(logMessage)
		}

		time.Sleep(time.Duration(opts.Interval) * time.Second)
	}
}
func writeLog(message string) {
	file, err := os.OpenFile("disk_monitor.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Println("Error opening log file:", err)
		return
	}
	defer file.Close()

	_, err = file.WriteString(message + "\n")
	if err != nil {
		log.Println("Error writing to log file:", err)
	}
}

func sendTelegramAlert(threshold int, usage int) {
	

	msg := fmt.Sprintf(
		"Disk usage exceeded threshold!\nThreshold: %d%%\nCurrent Usage: %d%%",
		threshold,
		usage,
	)

	apiURL := fmt.Sprintf(
		"https://api.telegram.org/bot%s/sendMessage?chat_id=%s&text=%s",
		token,
		chatID,
		url.QueryEscape(msg),
	)

	

	resp, err := http.Get(apiURL)
	if err != nil {
		log.Printf("Error sending Telegram message: %v", err)
		return
	}
	defer resp.Body.Close()
	

	

	fmt.Println("Telegram Status:", resp.Status)
	fmt.Println("Telegram alert sent successfully.")
}