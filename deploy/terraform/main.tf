terraform {
  required_version = ">= 1.0"
  required_providers {
    proxmox = {
      source  = "bpg/proxmox"
      version = "0.70.1"
    }
  }
}

provider "proxmox" {
  endpoint  = var.proxmox_api_url
  api_token = var.proxmox_api_token
  insecure  = true
}

resource "proxmox_virtual_environment_container" "meldbox" {
  description  = "Meldbox shared paste buffer"
  node_name    = var.proxmox_node
  vm_id        = var.vm_id
  unprivileged = true

  operating_system {
    type             = "ubuntu"
    template_file_id = var.template_file_id
  }

  initialization {
    hostname = var.hostname

    ip_config {
      ipv4 {
        address = "${var.ip_address}/${var.cidr_bits}"
        gateway = var.network_gateway
      }
    }

    dns {
      servers = var.network_dns
    }

    user_account {
      keys = var.ssh_public_keys
    }
  }

  network_interface {
    name   = "eth0"
    bridge = var.network_bridge
  }

  disk {
    datastore_id = var.storage_pool
    size         = var.disk_gb
  }

  cpu {
    cores = var.cpu_cores
  }

  memory {
    dedicated = var.memory_mb
  }

  features {
    nesting = true
  }

  tags          = ["iac", "app", "meldbox", "lxc"]
  start_on_boot = true
  started       = true
}

output "meldbox_ip" {
  value = var.ip_address
}

output "meldbox_hostname" {
  value = var.hostname
}

output "ansible_inventory" {
  value = "[meldbox]\n${var.hostname} ansible_host=${var.ip_address} ansible_user=root\n"
}
