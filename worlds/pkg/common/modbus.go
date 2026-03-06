package common

import (
	"fmt"
	"log"

	"github.com/tbrandon/mbserver"
)

// ModbusServer wraps the mbserver for cleaner initialization.
type ModbusServer struct {
	Server *mbserver.Server
}

func NewModbusServer(port int) (*ModbusServer, error) {
	srv := mbserver.NewServer()
	err := srv.ListenTCP(fmt.Sprintf("0.0.0.0:%d", port))
	if err != nil {
		return nil, err
	}

	return &ModbusServer{Server: srv}, nil
}

func (m *ModbusServer) Start() error {
	log.Printf("Starting Modbus server...")
	return nil // mbserver starts on ListenTCP
}

func (m *ModbusServer) Stop() {
	m.Server.Close()
}
