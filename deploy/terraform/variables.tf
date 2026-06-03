variable "proxmox_api_url" {
  type        = string
  description = "Proxmox API endpoint"
}

variable "proxmox_api_token" {
  type        = string
  description = "Proxmox API token"
  sensitive   = true
}

variable "proxmox_node" {
  type        = string
  description = "Target Proxmox node"
}

variable "vm_id" {
  type        = number
  description = "LXC VM ID"
  default     = 324
}

variable "hostname" {
  type        = string
  default     = "meldbox"
}

variable "template_file_id" {
  type        = string
  default     = "local:vztmpl/ubuntu-24.04-standard_24.04-2_amd64.tar.zst"
}

variable "ip_address" {
  type        = string
  default     = "10.8.8.210"
}

variable "cidr_bits" {
  type    = number
  default = 22
}

variable "network_gateway" {
  type    = string
  default = "10.8.8.1"
}

variable "network_dns" {
  type    = list(string)
  default = ["10.8.8.1"]
}

variable "network_bridge" {
  type    = string
  default = "vmbr0"
}

variable "storage_pool" {
  type    = string
  default = "local-lvm"
}

variable "ssh_public_keys" {
  type = list(string)
}

variable "disk_gb" {
  type    = number
  default = 8
}

variable "cpu_cores" {
  type    = number
  default = 1
}

variable "memory_mb" {
  type    = number
  default = 512
}
