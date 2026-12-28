terraform {
  required_version = ">= 1.0"

  required_providers {
    nimisto = {
      source  = "nimisto/nimisto"
      version = "~> 1.0"
    }
  }
}

# Both settings may also come from the environment, as NIMISTO_API_URL and
# NIMISTO_API_TOKEN, which keeps the token out of the configuration entirely.
provider "nimisto" {
  api_url   = "https://api.dns.example.com/v1"
  api_token = var.nimisto_api_token
}

variable "nimisto_api_token" {
  description = "Nimisto API token with the zones.read/zones.write and records.read/records.write scopes."
  type        = string
  sensitive   = true
}
