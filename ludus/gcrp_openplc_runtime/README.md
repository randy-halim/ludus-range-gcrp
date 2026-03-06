# Ansible Role: OpenPLC Runtime ([Ludus](https://ludus.cloud))

An Ansible Role that installs [OpenPLC Runtime](https://autonomylogic.com/runtime) natively on Linux.

## Requirements

The role is designed for Linux distributions (Ubuntu/Debian/Fedora/etc.) that use `systemd`.

## Role Variables

Available variables are listed below, along with default values (see `defaults/main.yml`):

    # The git repository for OpenPLC runtime
    ludus_gcrp_openplc_runtime_git_repo: "https://github.com/Autonomy-Logic/openplc-runtime.git"

    # The destination directory for the installation
    ludus_gcrp_openplc_runtime_dest: "/opt/openplc-runtime"

    # The name of the systemd service
    ludus_gcrp_openplc_runtime_service_name: "openplc-runtime"

    # Initial bootstrap username
    ludus_gcrp_openplc_runtime_username: "openplc"

    # Initial bootstrap password
    ludus_gcrp_openplc_runtime_password: "openplc"

## Dependencies

None.

## Example Playbook

```yaml
- hosts: plc_hosts
  roles:
    - ludus.gcrp_openplc_runtime
```

## Example Ludus Range Config

```yaml
ludus:
  - vm_name: "{{ range_id }}-plc"
    hostname: "{{ range_id }}-PLC01"
    template: debian-12-x64-template
    vlan: 10
    ip_last_octet: 20
    ram_gb: 2
    cpus: 2
    roles:
      - ludus.gcrp_openplc_runtime
```

## License

MIT

## Author Information

This role was created for [Ludus](https://ludus.cloud/).
