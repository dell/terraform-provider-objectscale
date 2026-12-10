<!--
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
-->

# Release Notes: Terraform Provider for Dell ObjectScale

## v1.1.2

### ObjectScale qualification status

| ObjectScale | Build qualified | Status | Notes |
|---|---|---|---|
| 4.4 | 4.4.0.0.143516 | Qualified | Full functional suite passed. |
| 4.3 | 4.3.0.0.142978 | Qualified | Full functional suite passed. |
| 4.2 | 4.2.0.0.142592 | Qualified | Full functional suite passed. See the 4.2 considerations below. |
| 4.1 | — | Supported (qualified in v1.1.1) | |

Qualification ran with Terraform 1.15.x (full suite) and 1.14.x (smoke), on all 18 resources and 17 data sources.
Deleting an `objectscale_replication_group`, `objectscale_object_certificate` or `objectscale_vdc_certificate` only
removes it from the Terraform state; ObjectScale does not support deleting these objects.

`objectscale_replication_group` create and add-zone operations need a multi-VDC federation. They were verified
against the replication group REST API, which is the same on ObjectScale 4.1, 4.2, 4.3 and 4.4; all
validation, update-validation and import scenarios were run on each release.

### ObjectScale 4.2 considerations

- **PKCS#8 private keys are not supported on ObjectScale 4.2.** Like 4.1, ObjectScale 4.2 accepts only PKCS#1
  (`RSA PRIVATE KEY`) keys for `objectscale_object_certificate` and `objectscale_vdc_certificate`. Convert a PKCS#8
  key with `openssl rsa -in key.pem -out key-pkcs1.pem`. PKCS#8 keys are supported from ObjectScale 4.3.
- **Bucket delete.** ObjectScale 4.2 cannot empty a bucket as part of the delete. v1.1.2 deletes the bucket without
  that option on 4.2, so a bucket must be empty before `terraform destroy` removes it. On 4.3 and 4.4 the bucket is
  emptied as before.
- **IAM policy data source with an unknown namespace.** On ObjectScale 4.2, `objectscale_iam_policy` with a
  namespace that does not exist returns the system IAM policies instead of a "namespace not found" error
  (4.3 and 4.4 return the error). Check the namespace name if the data source returns only system policies.

### Known limitations (not changed in this release)

- The provider does not detect the ObjectScale version and does not report a "minimum supported version" for an
  unsupported operation. An unsupported operation returns the ObjectScale API error as a Terraform diagnostic.
- A custom CA bundle option is not available. Use the system trust store (see "SSL Certificate Verification" in the
  README) or `insecure = true` for lab use only.
- Requests are not retried on transient timeouts or rate limiting. Re-run `terraform apply`; operations are
  idempotent.

### Troubleshooting

To see the ObjectScale API requests and responses, set both:

```shell
export TF_LOG=TRACE
export TF_OBJECTSCALE_DEBUG=true
```

Debug output is off by default. In v1.1.2 it redacts the `Authorization` and `X-SDS-AUTH-TOKEN` headers, the auth
cookie, and passwords, secret keys, private keys and keystore values in request and response bodies. Treat debug
logs as sensitive anyway, and do not attach them to public tickets without review.
