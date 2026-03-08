package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/randy-halim/ludus-range-gcrp/worlds/pkg/common"
)

type FactoryState struct {
	Processes map[string]common.APIResponse `json:"processes"`
	UpdatedAt time.Time                     `json:"updated_at"`
}

var (
	state  FactoryState
	mu     sync.Mutex
	config *common.ProcessConfig
)

func main() {
	var err error
	config, err = common.LoadConfig("config.yml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	state.Processes = make(map[string]common.APIResponse)

	// Start polling loop
	go pollLoop()

	// Aggregator API
	http.HandleFunc("/api/v1/factory/status", factoryStatusHandler)
	http.HandleFunc("/api/v1/factory/reset", factoryResetHandler)
	log.Printf("Starting Overseer API on :%d", config.HTTPPort)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", config.HTTPPort), nil))
}

func pollLoop() {
	interval := time.Duration(config.Simulation["poll_interval_ms"]) * time.Millisecond
	client := &http.Client{Timeout: 200 * time.Millisecond}

	for {
		for name, url := range config.Discovery {
			go func(n string, u string) {
				resp, err := client.Get(u)
				if err != nil {
					updateProcessStatus(n, common.APIResponse{
						Name:    n,
						Status:  common.StatusFailed,
						Message: fmt.Sprintf("Offline: %v", err),
					})
					return
				}
				defer resp.Body.Close()

				var status common.APIResponse
				if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
					updateProcessStatus(n, common.APIResponse{
						Name:    n,
						Status:  common.StatusFailed,
						Message: "Invalid response from process.",
					})
					return
				}
				updateProcessStatus(n, status)
			}(name, url)
		}
		time.Sleep(interval)
	}
}

func updateProcessStatus(name string, resp common.APIResponse) {
	mu.Lock()
	defer mu.Unlock()
	state.Processes[name] = resp
	state.UpdatedAt = time.Now()
}

func factoryStatusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	mu.Lock()
	defer mu.Unlock()
	common.WriteJSON(w, http.StatusOK, state)
}
func factoryResetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	client := &http.Client{Timeout: 500 * time.Millisecond}
	var wg sync.WaitGroup

	for name, url := range config.Discovery {
		// Convert /status to /reset
		// Assuming URLs end with /status based on overseer_config.yml.j2
		resetURL := strings.Replace(url, "/status", "/reset", 1)

		wg.Add(1)
		go func(n string, u string) {
			defer wg.Done()
			_, err := client.Post(u, "application/json", nil)
			if err != nil {
				log.Printf("failed to reset %s: %v", n, err)
			}
		}(name, resetURL)
	}

	wg.Wait()
	common.WriteJSON(w, http.StatusOK, map[string]string{"message": "All simulations reset."})
}
