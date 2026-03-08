# Ansible Role: OOB Dashboard ([Ludus](https://ludus.cloud))

An Ansible Role that installs the GCRP Out-Of-Band (OOB) Dashboard and Overseer service.

## Requirements

The dashboard files and overseer binary must be built locally using the `prep_roles.sh` script in the project root before deployment.

## Role Variables

Available variables are listed below, along with default values (see `defaults/main.yml`):

    # Installation directory
    ludus_gcrp_oob_dashboard_install_dir: "/opt/oob-dashboard"

    # Port for the dashboard (static file server)
    ludus_gcrp_oob_dashboard_port: 80

    # Port for the Overseer API
    ludus_gcrp_oob_overseer_port: 8080

    # IP for the Overseer API (optional, defaults to host IP)
    ludus_gcrp_oob_overseer_ip: "10.3.20.21"

    # IPs for SCADA components to discover
    ludus_gcrp_oob_river_ip: "10.3.20.10"
    ludus_gcrp_oob_river_http_port: 8080
    ludus_gcrp_oob_vat_ip: "10.3.20.11"
    ludus_gcrp_oob_vat_http_port: 8080
    ludus_gcrp_oob_shaper_ip: "10.3.20.12"
    ludus_gcrp_oob_shaper_http_port: 8080

## Example Playbook

```yaml
- hosts: dashboard_hosts
  roles:
    - ludus.gcrp_oob_dashboard
  vars:
    ludus_gcrp_oob_river_ip: "10.3.20.10"
    ludus_gcrp_oob_vat_ip: "10.3.20.11"
    ludus_gcrp_oob_shaper_ip: "10.3.20.12"
```

## License

MIT

## Author Information

This role was created for [Ludus](https://ludus.cloud/).
