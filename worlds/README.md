# World Simulation Environment

This directory contains the "Physical World" simulation for the Chocolate Factory range. Each subdirectory represents a standalone process that simulates industrial hardware.

## How it Works

Each process:
1.  **Reads Configuration**: Loads a `config.yml` on startup to define simulation speeds, thresholds, and ports.
2.  **Runs a Simulation Loop**: A background goroutine updates physical sensors (Modbus Input Registers) based on the state of actuators (Modbus Coils).
3.  **Exposes ModbusTCP**: Allows PLCs or HMIs to interact with the simulation as if it were a real Modbus-enabled field device.
4.  **Exposes HTTP API**: An "Out-of-Band" (OOB) interface for the Looking Glass dashboard to see the actual "Physical State" (e.g., if a vat exploded).

## Process Breakdown

-   `/river`: The raw chocolate intake. Constantly fills; must be drained or transferred.
-   `/vat`: Thermal processing. Simulates heating, cooling, and batch quality based on recipe.
-   `/shaper`: Aeration and forming. Simulates mechanical motors and conveyor belt logic.
-   `/overseer`: An OOB aggregator that polls the other processes and provides a unified "Factory View" for the dashboard.

## Running Locally

To run the entire factory locally for development:
```bash
# In separate terminals, or use a process manager
go run ./worlds/river
go run ./worlds/vat
go run ./worlds/shaper
go run ./worlds/overseer
```

## Protocol Mapping

| Tool | Port (Default) | Role |
| :--- | :--- | :--- |
| ModbusTCP | 502 (varies) | Actuator control and sensor reading. |
| HTTP JSON | 8080 (varies) | Read-only OOB status monitoring. |
