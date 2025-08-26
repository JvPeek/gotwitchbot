package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net"
	"net/http"
	"strings"
)

type Config struct {
	TwitchChannel string            `json:"twitch_channel"`
	Commands      map[string]string `json:"commands"`
}

func main() {
	// Read config file
	configFile, err := ioutil.ReadFile("config.json")
	if err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}

	var config Config
	err = json.Unmarshal(configFile, &config)
	if err != nil {
		log.Fatalf("Failed to unmarshal config: %v", err)
	}

	// Connect to Twitch IRC
	conn, err := net.Dial("tcp", "irc.twitch.tv:6667")
	if err != nil {
		log.Fatalf("Failed to connect to Twitch IRC: %v", err)
	}
	defer conn.Close()

	// Authenticate anonymously
	fmt.Fprintf(conn, "PASS %s\r\n", "oauth:justinfan12345")
	fmt.Fprintf(conn, "NICK %s\r\n", "justinfan12345")

	// Join channel
	fmt.Fprintf(conn, "JOIN #%s\r\n", config.TwitchChannel)

	log.Printf("Connected to Twitch IRC and joined #%s", config.TwitchChannel)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msg := scanner.Text()
		log.Println(msg)

		if strings.Contains(msg, "PRIVMSG") {
			// Extract message content
			parts := strings.SplitN(msg, ":", 3)
			if len(parts) < 3 {
				continue
			}
			messageContent := parts[2]

			// Check for commands
			for cmd, baseURL := range config.Commands {
				if strings.HasPrefix(messageContent, cmd) {
					arg := strings.TrimSpace(strings.TrimPrefix(messageContent, cmd))
					url := baseURL + arg

					log.Printf("Executing command '%s' with argument '%s'. Fetching URL: %s", cmd, arg, url)
					resp, err := http.Get(url)
					if err != nil {
						log.Printf("Error fetching URL %s: %v", url, err)
						continue
					}
					defer resp.Body.Close()

					log.Printf("Successfully fetched URL %s. Status: %s", url, resp.Status)
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Error reading from connection: %v", err)
	}
}
