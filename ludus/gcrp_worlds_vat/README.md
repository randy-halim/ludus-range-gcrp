# Ansible Role: Vat Simulation ([Ludus](https://ludus.cloud))

An Ansible Role that installs the GCRP Cooking Vat simulation.

## Requirements

The `vat` binary must be built locally using the `prep_roles.sh` script in the project root before deployment.

## Role Variables

Available variables are listed below, along with default values (see `defaults/main.yml`):

    # Installation directory
    ludus_gcrp_worlds_vat_install_dir: "/opt/gcrp/vat"

    # Modbus port
    ludus_gcrp_worlds_vat_modbus_port: 502

    ludus_gcrp_worlds_vat_http_port: 80

    # Default starting level
    ludus_gcrp_worlds_vat_starting_level: 0.0

    # Upstream status URL (River)
    ludus_gcrp_worlds_vat_upstream_url: "http://localhost:80/status"

## Example Playbook

```yaml
- hosts: vat_hosts
  roles:
    - ludus.gcrp_worlds_vat
```

## License

MIT

## Author Information

This role was created for [Ludus](https://ludus.cloud/).
