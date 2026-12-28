resource "nimisto_zone" "example" {
  name = "example.com"
}

resource "nimisto_dnssec" "example" {
  zone_id = nimisto_zone.example.id
}

# Publish these at the domain's registrar to complete the chain of trust.
# Nothing in Terraform can do that step for you.
output "ds_records" {
  value = nimisto_dnssec.example.ds_records
}
