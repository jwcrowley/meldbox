# Meldbox Ansible Role

This role installs Meldbox on a Linux host using Docker Compose by default.

Expected secrets:

- `meldbox_session_secret`
- `meldbox_ui_password_hash`
- `meldbox_api_key_read`
- `meldbox_api_key_write`
- `meldbox_api_key_admin`

Example:

```sh
ansible-playbook -i inventory.yml playbook.yml
```
