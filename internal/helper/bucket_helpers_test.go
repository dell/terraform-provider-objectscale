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

package helper

import (
	"errors"
	"fmt"
	"testing"
)

// fakeBodyErr mimics clientgen.GenericOpenAPIError: Error() is "<status>: <body>" and Body() returns the raw body.
type fakeBodyErr struct {
	status string
	body   []byte
}

func (e *fakeBodyErr) Error() string { return e.status + ": " + string(e.body) }
func (e *fakeBodyErr) Body() []byte  { return e.body }

// Body returned by ObjectScale 4.2 for POST /object/bucket/{name}/deactivate?emptyBucket=true.
const emptyBucketUnsupportedBody = `{"code":60027,"description":"Bucket Delete Not Supported","details":"Empty bucket operation is unsupported for bucket ns1.bucket-basic-required","retryable":false}`

func TestIsEmptyBucketUnsupported(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error", nil, false},
		{"OBS 4.2 code 60027 body", &fakeBodyErr{"400 Bad Request", []byte(emptyBucketUnsupportedBody)}, true},
		{"wrapped code 60027 body", fmt.Errorf("deactivate: %w", &fakeBodyErr{"400 Bad Request", []byte(emptyBucketUnsupportedBody)}), true},
		{"code 60027 in text only", errors.New(`400 Bad Request: {"code": 60027, "description":"Bucket Delete Not Supported"}`), true},
		{"other ObjectScale code", &fakeBodyErr{"400 Bad Request", []byte(`{"code":1008,"description":"Invalid parameter","details":"Namespace ns1 does not exist"}`)}, false},
		{"bucket not empty", &fakeBodyErr{"400 Bad Request", []byte(`{"code":1025,"description":"Bucket not empty"}`)}, false},
		{"non JSON body", &fakeBodyErr{"500 Internal Server Error", []byte("internal error")}, false},
		{"empty body", &fakeBodyErr{"400 Bad Request", nil}, false},
		{"code 600270 is not 60027", errors.New(`400 Bad Request: {"code":600270}`), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsEmptyBucketUnsupported(tc.err); got != tc.want {
				t.Fatalf("IsEmptyBucketUnsupported() = %v, want %v", got, tc.want)
			}
		})
	}
}
