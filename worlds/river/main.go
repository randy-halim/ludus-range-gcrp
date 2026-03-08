package main

import (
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

	// Initialize Modbus Server
	mbServer, err = common.NewModbusServer(config.ModbusPort)
	if err != nil {
		log.Fatalf("failed to create modbus server: %v", err)
	}

	// Start simulation loop
	// Start simulation loop
	go simulationLoop()

	// Start Modbus server
	go func() {
		if err := mbServer.Start(); err != nil {
			log.Fatalf("modbus server failed: %v", err)
		}
	}()

	// Start HTTP API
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

		// 1. Natural Influx
		level += config.Simulation["fill_rate"]

		// 2. Check Actuators
		isTransferring := mbServer.Server.Coils[1] == 1
		isBleeding := mbServer.Server.Coils[2] == 1

		if isBleeding {
			level -= config.Simulation["bleed_rate"]
		}

		if isTransferring {
			level -= config.Simulation["transfer_rate"]
		}

		// Clamp level
		if level < 0 {
			level = 0
		}
		if level > 100 {
			level = 100
		}

		// Update Input Register 1
		mbServer.Server.InputRegisters[1] = uint16(level)

		mu.Unlock()
	}
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	status := common.StatusNormal
	message := "Flowing smoothly."

	if level >= 90 {
		status = common.StatusWarning
		message = "River approaching overflow limits!"
	}
	if level >= 100 {
		status = common.StatusCritical
		message = "RIVER OVERFLOW! STICKY MESS EVERYWHERE!"
	}

	common.WriteJSON(w, http.StatusOK, common.APIResponse{
		Name:    config.Name,
		Status:  status,
		Message: message,
		Telemetry: map[string]interface{}{
			"level": level,
		},
		Actuators: map[string]bool{
			"Transfer Pump": mbServer.Server.Coils[1] == 1,
			"Bleed Valve":   mbServer.Server.Coils[2] == 1,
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
	// Reset actuators
	for i := range mbServer.Server.Coils {
		mbServer.Server.Coils[i] = 0
	}
	mu.Unlock()

	common.WriteJSON(w, http.StatusOK, map[string]string{"message": "Simulation reset to default values."})
}
