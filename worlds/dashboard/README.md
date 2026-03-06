# GCRP Industries: Out-of-Band (OOB) Dashboard

The GCRP (Global Cocoa Refined Processing) OOB Dashboard is a monitoring interface designed to provide real-time visibility into the industrial processes of the chocolate production simulation. It serves as the primary "human-in-the-loop" interface for operators to monitor the health and status of the factory floor without relying on direct ModbusTCP interaction.

## Overview

This dashboard communicates with the Overseer API to aggregate telemetry from three primary industrial units:
- Chocolate River (Raw Intake)
- Cooking Vat (Thermal Processing)
- The Shaper (Finishing and Aeration)

It is designed with a retro-industrial aesthetic to simulate an aging yet functional OT (Operational Technology) workstation.

## Quickstart

### Prerequisites
- Node.js (Latest LTS)
- Access to an active Overseer API instance (typically on port 18080)

### Development Environment

To run the dashboard in development mode with Hot Module Replacement (HMR):

```bash
# Navigate to the dashboard directory
cd worlds/dashboard

# Install dependencies
npm install

# Start the development server
npm run dev
```

The dashboard will be available at http://localhost:5173 by default.

### Production Build

To generate the static assets for deployment:

```bash
# Build the project
npm run build
```

The output will be located in the `dist` directory. These assets are typically served by a simple HTTP server or deployed via the project's Ansible roles.

## Integration Details

The dashboard polls the Overseer API endpoint at `http://localhost:18080/api/v1/factory/status` every 1000ms. It expects a JSON structure containing process statuses (OPERATIONAL, WARNING, CRITICAL) and specific telemetry data points like levels, temperatures, and aeration percentages.

## Deployment Notes

In a full Ludus range deployment, this dashboard is automatically built and deployed as part of the `gcrp_oob_dashboard` Ansible role. For manual preparation of deployment artifacts, use the `prep_roles.sh` script found at the repository root.
