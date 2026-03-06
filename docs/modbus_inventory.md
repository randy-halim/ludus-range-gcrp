# Modbus Mapping Inventory

This document defines the Modbus register mappings for the simulation "worlds". These mappings are designed to be used with the OpenPLC Editor.

## General Information
- **Data Encoding**: Big-Endian (Standard Modbus)
- **Slave ID**: 1 (Default)

---

## 1. The Chocolate River (PLC 1)
**Port**: `10502`

| Modbus Type | Offset | Function Code | Variable Type | Name | Description |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Input Register** | 1 | 04 | UINT (16-bit) | `river_level` | Current chocolate level (0-100) |
| **Coil** | 1 | 01/05 | BOOL | `pump_transfer` | Turn ON to pump to the Vat |
| **Coil** | 2 | 01/05 | BOOL | `valve_bleed` | Turn ON to drain the river |

---

## 2. The Cooking Vat (PLC 2)
**Port**: `10503`

| Modbus Type | Offset | Function Code | Variable Type | Name | Description |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Input Register** | 1 | 04 | UINT (16-bit) | `vat_level` | Current volume (0-100) |
| **Input Register** | 2 | 04 | UINT (16-bit) | `vat_temp` | Temperature (25-500). Explodes at 500! |
| **Coil** | 1 | 01/05 | BOOL | `valve_steam` | Turn ON to increase temperature |
| **Coil** | 2 | 01/05 | BOOL | `valve_waste` | Turn ON to dump to waste |
| **Coil** | 3 | 01/05 | BOOL | `valve_output` | Turn ON to pump to the Shaper |

---

## 3. The Shaper (PLC 3)
**Port**: `10504`

| Modbus Type | Offset | Function Code | Variable Type | Name | Description |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Input Register** | 1 | 04 | UINT (16-bit) | `shaper_level` | Current volume (0-100) |
| **Coil** | 1 | 01/05 | BOOL | `motor_aeration` | Must be ON to avoid chocolate seizure |
| **Coil** | 2 | 01/05 | BOOL | `trigger_dispense` | Pulse (set to 1) to form a bar (Auto-resets) |
| **Coil** | 3 | 01/05 | BOOL | `valve_dump` | Emergency dump valve |

---

> [!CAUTION]
> **Safety Notice**: The Cooking Vat will explode if the temperature reaches `500`. Ensure your PLC logic PID-controls the `valve_steam` or at least has a high-temp cutoff.
