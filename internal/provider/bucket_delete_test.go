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

package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// deactivateServer records the emptyBucket value of every deactivate call and answers it with respond.
func deactivateServer(t *testing.T, respond func(emptyBucket string) (int, string)) (*httptest.Server, *[]string) {
	t.Helper()
	calls := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/object/bucket/b1/deactivate" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if ns := r.URL.Query().Get("namespace"); ns != "ns1" {
			t.Errorf("namespace = %q, want ns1", ns)
		}
		emptyBucket := r.URL.Query().Get("emptyBucket")
		calls = append(calls, emptyBucket)
		status, body := respond(emptyBucket)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server, &calls
}

func assertCalls(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("deactivate emptyBucket calls = %v, want %v", got, want)
	}
}

func TestDeactivateBucketOnDelete_EmptyBucketSupported(t *testing.T) {
	server, calls := deactivateServer(t, func(string) (int, string) { return http.StatusOK, `{}` })
	if err := deactivateBucketOnDelete(context.Background(), newTestClient(server), "b1", "ns1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertCalls(t, *calls, "true")
}

// ObjectScale 4.2 rejects emptyBucket=true with code 60027; the delete falls back to a plain deactivate.
func TestDeactivateBucketOnDelete_FallbackOnOBS42(t *testing.T) {
	server, calls := deactivateServer(t, func(emptyBucket string) (int, string) {
		if emptyBucket == "true" {
			return http.StatusBadRequest, `{"code":60027,"description":"Bucket Delete Not Supported","details":"Empty bucket operation is unsupported for bucket ns1.b1","retryable":false}`
		}
		return http.StatusOK, `{}`
	})
	if err := deactivateBucketOnDelete(context.Background(), newTestClient(server), "b1", "ns1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertCalls(t, *calls, "true", "false")
}

// A non-empty bucket on ObjectScale 4.2 still fails, and the array error is returned to the user.
func TestDeactivateBucketOnDelete_FallbackErrorReturned(t *testing.T) {
	server, calls := deactivateServer(t, func(emptyBucket string) (int, string) {
		if emptyBucket == "true" {
			return http.StatusBadRequest, `{"code":60027,"description":"Bucket Delete Not Supported"}`
		}
		return http.StatusBadRequest, `{"code":1025,"description":"Bucket not empty"}`
	})
	err := deactivateBucketOnDelete(context.Background(), newTestClient(server), "b1", "ns1")
	if err == nil || !strings.Contains(err.Error(), "Bucket not empty") {
		t.Fatalf("error = %v, want the fallback 'Bucket not empty' error", err)
	}
	assertCalls(t, *calls, "true", "false")
}

// Any other error is returned without a retry.
func TestDeactivateBucketOnDelete_OtherErrorNoRetry(t *testing.T) {
	server, calls := deactivateServer(t, func(string) (int, string) {
		return http.StatusBadRequest, `{"code":1008,"description":"Invalid parameter","details":"Namespace ns1 does not exist"}`
	})
	err := deactivateBucketOnDelete(context.Background(), newTestClient(server), "b1", "ns1")
	if err == nil || !strings.Contains(err.Error(), "Namespace ns1 does not exist") {
		t.Fatalf("error = %v, want the original error", err)
	}
	assertCalls(t, *calls, "true")
}
