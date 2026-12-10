/*
Copyright (c) 2025-2026 Dell Inc., or its subsidiaries. All Rights Reserved.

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

package client

import (
	"testing"
)

func TestReplaceSensitiveHeadersObjectScale(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected string
	}{
		{
			name:     "Redact Authorization header",
			input:    []byte("Authorization: Basic ZmFrZQ=="),
			expected: "Authorization: ******",
		},
		{
			name:     "Redact X-SDS-AUTH-TOKEN header",
			input:    []byte("X-SDS-AUTH-TOKEN: fake-token"),
			expected: "X-SDS-AUTH-TOKEN: ******",
		},
		{
			name:     "Redact Cookie auth_cookie",
			input:    []byte("Cookie: auth_cookie=fake-cookie; Path=/"),
			expected: "Cookie: auth_cookie=******; Path=/",
		},
		{
			name:     "Multiple sensitive headers",
			input:    []byte("Authorization: Basic ZmFrZQ==\nX-SDS-AUTH-TOKEN: abc123"),
			expected: "Authorization: ******\nX-SDS-AUTH-TOKEN: ******",
		},
		{
			name:     "No sensitive headers",
			input:    []byte("Content-Type: application/json"),
			expected: "Content-Type: application/json",
		},
		{
			name:     "Redact canonical-case X-Sds-Auth-Token header written by httputil dumps",
			input:    []byte("HTTP/1.1 200 OK\r\nX-Sds-Auth-Token: fake-token\r\nContent-Type: application/json"),
			expected: "HTTP/1.1 200 OK\r\nX-Sds-Auth-Token: ******\r\nContent-Type: application/json",
		},
		{
			name:     "Redact management user password in a request body",
			input:    []byte(`{"userId":"ft_user","password":"fake-password","isSystemAdmin":false}`),
			expected: `{"userId":"ft_user","password":"******","isSystemAdmin":false}`,
		},
		{
			name:     "Redact object user secret keys in a response body",
			input:    []byte(`{"secret_key":"fake-object-user-key","key_timestamp":"2026-12-10","secret_key_1":"k1","secret_key_1_exist":true}`),
			expected: `{"secret_key":"******","key_timestamp":"2026-12-10","secret_key_1":"******","secret_key_1_exist":true}`,
		},
		{
			name:     "Redact IAM SecretAccessKey in a JSON response body",
			input:    []byte(`{"AccessKey":{"AccessKeyId":"AKIA1","SecretAccessKey":"fake-access-key","Status":"Active"}}`),
			expected: `{"AccessKey":{"AccessKeyId":"AKIA1","SecretAccessKey":"******","Status":"Active"}}`,
		},
		{
			name:     "Redact IAM SecretAccessKey in an XML response body",
			input:    []byte(`<AccessKey><AccessKeyId>AKIA1</AccessKeyId><SecretAccessKey>fake-access-key</SecretAccessKey></AccessKey>`),
			expected: `<AccessKey><AccessKeyId>AKIA1</AccessKeyId><SecretAccessKey>******</SecretAccessKey></AccessKey>`,
		},
		{
			name:     "Redact an XML secret element that carries attributes",
			input:    []byte(`<CreateAccessKeyResult><SecretAccessKey xmlns="https://iam.amazonaws.com/doc/2010-05-08/">fake-access-key</SecretAccessKey></CreateAccessKeyResult>`),
			expected: `<CreateAccessKeyResult><SecretAccessKey xmlns="https://iam.amazonaws.com/doc/2010-05-08/">******</SecretAccessKey></CreateAccessKeyResult>`,
		},
		{
			name:     "Redact keystore private key with escaped newlines and quotes",
			input:    []byte(`{"key_and_certificate":{"private_key":"-----BEGIN RSA PRIVATE KEY-----\nMIIE\"x\"\n-----END RSA PRIVATE KEY-----\n","certificate_chain":"-----BEGIN CERTIFICATE-----\nMIIB\n"}}`),
			expected: `{"key_and_certificate":{"private_key":"******","certificate_chain":"-----BEGIN CERTIFICATE-----\nMIIB\n"}}`,
		},
		{
			name:     "Redact service provider keystore and key password",
			input:    []byte(`{"service_provider":{"dns":"sp.example.com","java_keystore":"fake-keystore","key_alias":"saml","key_password":"fake-password"}}`),
			expected: `{"service_provider":{"dns":"sp.example.com","java_keystore":"******","key_alias":"saml","key_password":"******"}}`,
		},
		{
			name:     "Keep non-secret fields and empty values readable",
			input:    []byte(`{"name":"ns1","password":"","key_expiry_timestamp":""}`),
			expected: `{"name":"ns1","password":"","key_expiry_timestamp":""}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := replaceSensitiveHeadersObjectScale(tt.input)
			if result != tt.expected {
				t.Errorf("replaceSensitiveHeadersObjectScale() = %v, want %v", result, tt.expected)
			}
		})
	}
}
