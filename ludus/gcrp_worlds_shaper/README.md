# Ansible Role: Shaper Simulation ([Ludus](https://ludus.cloud))

An Ansible Role that installs the GCRP Shaper simulation.

## Requirements

The `shaper` binary must be built locally using the `prep_roles.sh` script in the project root before deployment.

## Role Variables

Available variables are listed below, along with default values (see `defaults/main.yml`):

    # Installation directory
    ludus_gcrp_worlds_shaper_install_dir: "/opt/gcrp/shaper"

    # Modbus port
    ludus_gcrp_worlds_shaper_modbus_port: 10504

    # HTTP port
    ludus_gcrp_worlds_shaper_http_port: 18083

    # Upstream status URL (Vat)
    ludus_gcrp_worlds_shaper_upstream_url: "http://localhost:18082/status"

## Example Playbook

```yaml
- hosts: shaper_hosts
  roles:
    - ludus.gcrp_worlds_shaper
```

## License

MIT

## Author Information

This role was created for [Ludus](https://ludus.cloud/).
