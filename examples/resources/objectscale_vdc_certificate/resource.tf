/*
Copyright (c) 2026 Dell Inc., or its subsidiaries. All Rights Reserved.

Licensed under the Mozilla Public License Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://mozilla.org/MPL/2.0/


Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

# Available actions: Create, Update, Delete and Import
# Manages the VDC (management) certificate of ObjectScale. Deleting the resource only removes it from the Terraform state.
# The private key and certificate chain are read from files at run time and are never written in the configuration.
# PKCS#8 private keys are supported on ObjectScale 4.3 and later. ObjectScale 4.1 and 4.2 require a PKCS#1 ("RSA PRIVATE KEY") key.

variable "vdc_certificate_key_file" {
  type        = string
  description = "Path to the PEM private key file."
  default     = "vdc.key"
}

variable "vdc_certificate_chain_file" {
  type        = string
  description = "Path to the PEM certificate chain file."
  default     = "vdc.crt"
}

resource "objectscale_vdc_certificate" "example" {
  private_key       = file(var.vdc_certificate_key_file)
  certificate_chain = file(var.vdc_certificate_chain_file)
}

# The active chain can take up to one hour to reflect a new VDC certificate.
output "vdc_certificate_chain" {
  value = objectscale_vdc_certificate.example.current_certificate_chain
}
