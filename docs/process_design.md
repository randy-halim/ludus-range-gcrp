# Industrial Control System Design: Chocolate Production Simulation

This document defines the operational requirements and simulation logic for the Chocolate Factory Range. The system is comprised of three primary industrial processes, simulated using Go-based binaries communicating via ModbusTCP and a secondary HTTP-based monitoring API.

## The Overall Architecture

- **Protocol Stack:** ModbusTCP (Operational) + HTTP JSON API (Monitoring/OOB).
- **Runtime:** Go-based binaries.
- **Physical Representation:** Each process runs a simulation loop where sensors respond to actuators over time.

---

## 1. The Chocolate River (Raw Intake)

The starting point where "raw chocolate" magically appears and must be managed.

### **Sensors (Input Registers)**
| Register | Name       | Range | Description |
|----------|------------|-------|-------------|
| IR 1     | River Level| 0-100 | Volume of chocolate in the river reservoir. |

### **Coils (Actuators)**
| Coil | Name           | Description |
|------|----------------|-------------|
| C 1  | Main Transfer  | Opens valve to move chocolate to **The Cooking Vat**. |
| C 2  | Bleed Valve    | Rapidly drains the river into the nearby waste-river. |

### **Simulation Logic**
- **Fill Rate:** Constant, non-stop influx of chocolate.
- **Drain Logic:** Bleed valve reduces level significantly faster than the fill rate.
- **Interprocess:** Transferring only works if the vat has room (communicated via API).
- **Physical State:**
    - `NORMAL`: level < 90
    - `OVERFLOW_WARNING`: level >= 90
    - `OVERFLOW_CRITICAL`: level == 100 (triggers OOB "River Overflew" event).

---

## 2. The Cooking Vat (Thermal Processing)

Where the raw slurry becomes delicious chocolate through the miracle of steam and pressure.

### **Sensors (Input Registers)**
| Register | Name           | Range | Description |
|----------|----------------|-------|-------------|
| IR 1     | Vat Level      | 0-100 | Volume of chocolate currently in the vat. |
| IR 2     | Temperature    | 0-500 | Current temperature in °C. |

### **Coils (Actuators)**
| Coil | Name           | Description |
|------|----------------|-------------|
| C 1  | Steam Valve    | Increases temperature over time. |
| C 2  | Waste Valve    | Discards the current batch (bad temperature). |
| C 3  | Main Output    | Moves cooked chocolate to **The Shaper**. |

### **Simulation Logic**
- **Heating:** Temperature goes up when Steam Valve is ON; drops when OFF.
- **Cooking Recipe:** Requires *X* seconds at *Y* temperature (e.g., 60s at 180°C).
- **Batch Quality:**
    - `TOO_COLD`: Solidifies, requires Waste Valve dump.
    - `OVERCOOKED`: Burnt batch, requires Waste Valve dump.
    - `EXPLODED`: High level + high temperature (physical failure).

---

## 3. The Shaper (Finishing & Aeration)

The final leg of the journey, where bars are formed and bubbles are added.

### **Sensors (Input Registers)**
| Register | Name           | Range | Description |
|----------|----------------|-------|-------------|
| IR 1     | Tank Level     | 0-100 | Volume of cooked chocolate in the shaper tank. |

### **Coils (Actuators)**
| Coil | Name           | Description |
|------|----------------|-------------|
| C 1  | Aeration Motor | Keeps the chocolate fluffy (must be ON for quality). |
| C 2  | Shaper Trigger | Spits one "bar" worth of chocolate onto the conveyor. |
| C 3  | Excess Dump    | Drains tank to prevent overflow. |

### **Simulation Logic**
- **Aeration:** Motor ON/OFF.
- **Dispensing:** Triggering the valve reduces Level by a fixed amount.
- **Failure Modes:**
    - `EMPTY_TANK`: If Level = 0 while the system tries to pump, the shaper "implodes/seizes".
    - `STAGNANT`: Level > 0 but Aeration Motor OFF for too long = chocolate seizes.
- **Physical Status:** Integrated OOB state to track machine health.
