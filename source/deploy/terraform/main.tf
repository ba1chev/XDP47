terraform {
  required_version = ">= 1.3"
  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.32"
    }
  }
}

provider "kubernetes" {
  config_path = var.kubeconfig
}

# Namespace for the app
resource "kubernetes_namespace" "xdp47" {
  metadata {
    name = var.namespace
    labels = {
      app = "xdp47"
    }
  }
}

# (Optional) docker registry pull secret can be added later if using private registry
# resource "kubernetes_secret" "registry" { ... }
