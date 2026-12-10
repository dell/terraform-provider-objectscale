# Copyright (c) 2026 Dell Inc., or its subsidiaries. All Rights Reserved.

# Read a single SAML IdP by ARN.
data "objectscale_iam_saml_provider" "corp" {
  saml_provider_arn = "urn:ecs:iam::ns1:saml-provider/corp-saml"
  namespace         = "ns1"
}

output "valid_until" {
  value = data.objectscale_iam_saml_provider.corp.providers[0].valid_until
}

# List all SAML IdPs in a namespace (saml_provider_arn not set).
data "objectscale_iam_saml_provider" "all" {
  namespace = "ns1"
}

output "provider_count" {
  value = length(data.objectscale_iam_saml_provider.all.providers)
}

output "provider_arns" {
  value = [for p in data.objectscale_iam_saml_provider.all.providers : p.arn]
}
