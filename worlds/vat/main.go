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
	temperature   float64 = 25.0 // Ambient start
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

		// 1. Temperature Simulation
		isSteaming := mbServer.Server.Coils[1] == 1
		if isSteaming {
			temperature += config.Simulation["heat_rate"]
		} else {
			// Natural cooling to ambient (25)
			if temperature > 25 {
				temperature -= config.Simulation["cool_rate"]
			}
		}

		// 2. Level Simulation (Waste/Output)
		isWasting := mbServer.Server.Coils[2] == 1
		isOutputting := mbServer.Server.Coils[3] == 1

		if isWasting || isOutputting {
			level -= 5.0
		} else {
			// Poll upstream if URL is provided
			if config.UpstreamURL != "" {
				client := &http.Client{Timeout: 50 * time.Millisecond}
				resp, err := client.Get(config.UpstreamURL)
				if err == nil {
					var upstreamStatus common.APIResponse
					if err := json.NewDecoder(resp.Body).Decode(&upstreamStatus); err == nil {
						// Logic: If upstream "Transfer Pump" is ON and level > 0, we fill
						upLevel, _ := upstreamStatus.Telemetry["level"].(float64)
						if upstreamStatus.Actuators["Transfer Pump"] && upLevel > 0 {
							if level < 100 {
								level += 2.0 // Fill rate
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
		if temperature < 20 {
			temperature = 20
		}

		// Update Registers
		mbServer.Server.InputRegisters[1] = uint16(level)
		mbServer.Server.InputRegisters[2] = uint16(temperature)

		mu.Unlock()
	}
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	status := common.StatusNormal
	message := "Vat operating within parameters."

	if temperature > config.Simulation["max_temp"]*0.8 {
		status = common.StatusWarning
		message = "TEMPERATURE CRITICAL. REDUCE STEAM!"
	}
	if temperature >= config.Simulation["max_temp"] {
		status = common.StatusFailed
		message = "VAT EXPLODED. SHUTDOWN INITIATED."
	}
	if temperature < config.Simulation["ideal_min_temp"] && level > 10 {
		status = common.StatusWarning
		message = "Chocolate solidifying. Batch at risk."
	}

	common.WriteJSON(w, http.StatusOK, common.APIResponse{
		Name:    config.Name,
		Status:  status,
		Message: message,
		Telemetry: map[string]interface{}{
			"level":       level,
			"temperature": temperature,
		},
		Actuators: map[string]bool{
			"Steam Valve":  mbServer.Server.Coils[1] == 1,
			"Waste Valve":  mbServer.Server.Coils[2] == 1,
			"Output Valve": mbServer.Server.Coils[3] == 1,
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
	temperature = 25.0
	// Reset actuators
	for i := range mbServer.Server.Coils {
		mbServer.Server.Coils[i] = 0
	}
	mu.Unlock()

	common.WriteJSON(w, http.StatusOK, map[string]string{"message": "Simulation reset to default values."})
}
