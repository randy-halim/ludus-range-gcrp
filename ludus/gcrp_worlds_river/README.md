# Ansible Role: River Simulation ([Ludus](https://ludus.cloud))

An Ansible Role that installs the GCRP Chocolate River simulation.

## Requirements

The `river` binary must be built locally using the `prep_roles.sh` script in the project root before deployment.

## Role Variables

Available variables are listed below, along with default values (see `defaults/main.yml`):

    # Installation directory
    ludus_gcrp_worlds_river_install_dir: "/opt/gcrp/river"

    # Modbus port
    ludus_gcrp_worlds_river_modbus_port: 502

    # HTTP port
    ludus_gcrp_worlds_river_http_port: 80

    # Default starting level
    ludus_gcrp_worlds_river_starting_level: 0.0

## Example Playbook

```yaml
- hosts: river_hosts
  roles:
    - ludus.gcrp_worlds_river
```

## License

MIT

## Author Information

This role was created for [Ludus](https://ludus.cloud/).
