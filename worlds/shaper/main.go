package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/randy-halim/ludus-range-gcrp/worlds/pkg/common"
)

var (
	level         float64 = 0.0
	startingLevel float64 = 0.0
	aeration      float64 = 100.0 // Quality of aeration (0-100)
	mu            sync.Mutex
	config        *common.ProcessConfig
	mbServer      *common.ModbusServer
)

func main() {
	var err error
	// Load Config
	config, err = common.LoadConfig("config.yml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Set starting level
	mu.Lock()
	if sl, ok := config.Simulation["starting_level"]; ok {
		startingLevel = sl
	}
	level = startingLevel
	mu.Unlock()

	mbServer, err = common.NewModbusServer(config.ModbusPort)
	if err != nil {
		log.Fatalf("failed to create modbus server: %v", err)
	}

	// Start simulation loop
	go simulationLoop()

	go func() {
		if err := mbServer.Start(); err != nil {
			log.Fatalf("modbus server failed: %v", err)
		}
	}()

	http.HandleFunc("/status", statusHandler)
	http.HandleFunc("/reset", resetHandler)
	log.Printf("Starting HTTP API on :%d", config.HTTPPort)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", config.HTTPPort), nil))
}

func simulationLoop() {
	tick := time.Duration(config.Simulation["tick_ms"]) * time.Millisecond
	for {
		time.Sleep(tick)
		mu.Lock()

		// 1. Aeration Logic
		isAerating := mbServer.Server.Coils[1] == 1
		if isAerating {
			if aeration < 100 {
				aeration += 1.0
			}
		} else {
			if aeration > 0 {
				aeration -= config.Simulation["aeration_drain"]
			}
		}

		// 2. Dispensing Logic
		isTriggered := mbServer.Server.Coils[2] == 1
		if isTriggered {
			if level >= config.Simulation["dispense_volume"] {
				level -= config.Simulation["dispense_volume"]
				// Auto-reset trigger (acts like a pulse)
				mbServer.Server.Coils[2] = 0
			}
		}

		// 3. Level Management
		isDumping := mbServer.Server.Coils[3] == 1
		if isDumping {
			level -= 5.0
		} else {
			// Poll upstream if URL is provided
			if config.UpstreamURL != "" {
				client := &http.Client{Timeout: 50 * time.Millisecond}
				resp, err := client.Get(config.UpstreamURL)
				if err == nil {
					var upstreamStatus common.APIResponse
					if err := json.NewDecoder(resp.Body).Decode(&upstreamStatus); err == nil {
						// Logic: If upstream "Output Valve" is OPEN and level > 0, we fill
						upLevel, _ := upstreamStatus.Telemetry["level"].(float64)
						if upstreamStatus.Actuators["Output Valve"] && upLevel > 0 {
							if level < 100 {
								level += config.Simulation["fill_rate"]
							}
						}
					}
					resp.Body.Close()
				}
			}
		}

		// Clamp
		if level < 0 {
			level = 0
		}

		// Update Registers
		mbServer.Server.InputRegisters[1] = uint16(level)

		mu.Unlock()
	}
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	status := common.StatusNormal
	message := "Forming perfect chocolate bars."

	if aeration < 50 {
		status = common.StatusWarning
		message = "Low aeration detected. Quality degradation imminent."
	}
	if level == 0 {
		status = common.StatusWarning
		message = "Tank empty. Shaper paused."
	}
	if aeration <= 0 && level > 0 {
		status = common.StatusFailed
		message = "CHOCOLATE SEIZED. Aeration motor failure cleanup required."
	}

	common.WriteJSON(w, http.StatusOK, common.APIResponse{
		Name:    config.Name,
		Status:  status,
		Message: message,
		Telemetry: map[string]interface{}{
			"level":    level,
			"aeration": aeration,
		},
		Actuators: map[string]bool{
			"Aeration Motor":   mbServer.Server.Coils[1] == 1,
			"Dispense Trigger": mbServer.Server.Coils[2] == 1,
			"Dump Valve":       mbServer.Server.Coils[3] == 1,
		},
	})
}
func resetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	mu.Lock()
	level = startingLevel
	aeration = 100.0
	// Reset actuators
	for i := range mbServer.Server.Coils {
		mbServer.Server.Coils[i] = 0
	}
	mu.Unlock()

	common.WriteJSON(w, http.StatusOK, map[string]string{"message": "Simulation reset to default values."})
}
