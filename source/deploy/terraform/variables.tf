variable "kubeconfig" {
  description = "Path to kubeconfig for the target cluster"
  type        = string
  default     = "~/.kube/config"
}

variable "namespace" {
  description = "Namespace to create for xdp47"
  type        = string
  default     = "xdp47"
}
