# Ansible Role: SCADA-LTS ([Ludus](https://ludus.cloud))

An Ansible Role that installs [SCADA-LTS](https://github.com/SCADA-LTS/Scada-LTS) using Docker Compose.

## Requirements

This role depends on the `geerlingguy.docker` role to ensure Docker and Docker Compose are installed on the target host.

## Role Variables

Available variables are listed below, along with default values (see `defaults/main.yml`):

    # The version of SCADA-LTS to install
    ludus_gcrp_scadalts_version: "2.6.17"

    # The download URL for the docker-compose zip file
    ludus_gcrp_scadalts_download_url: "https://github.com/SCADA-LTS/Scada-LTS/releases/download/v{{ ludus_gcrp_scadalts_version }}/docker-compose.yml.zip"

    # The destination directory for the installation
    ludus_gcrp_scadalts_install_dir: "/opt/scadalts"

## Dependencies

- `geerlingguy.docker`

## Example Playbook

```yaml
- hosts: scada_hosts
  roles:
    - ludus.gcrp_scadalts
```

## Example Ludus Range Config

```yaml
ludus:
  - vm_name: "{{ range_id }}-scada"
    hostname: "{{ range_id }}-SCADA01"
    template: debian-12-x64-template
    vlan: 10
    ip_last_octet: 30
    ram_gb: 4
    cpus: 2
    roles:
      - ludus.gcrp_scadalts
```

## License

MIT

## Author Information

This role was created for [Ludus](https://ludus.cloud/).
