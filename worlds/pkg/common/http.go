package common

import (
	"encoding/json"
	"net/http"
)

// ProcessStatus represents the "Operational Health" of a process.
type ProcessStatus string

const (
	StatusNormal   ProcessStatus = "NORMAL"
	StatusWarning  ProcessStatus = "WARNING"
	StatusCritical ProcessStatus = "CRITICAL"
	StatusFailed   ProcessStatus = "FAILED"
)

// APIResponse is the standard JSON structure for OOB monitoring.
type APIResponse struct {
	Name      string                 `json:"name"`
	Status    ProcessStatus          `json:"status"`
	Message   string                 `json:"message"`
	Telemetry map[string]interface{} `json:"telemetry"`
	Actuators map[string]bool        `json:"actuators"`
}

// WriteJSON sends a standardized JSON response with CORS headers.
func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
