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
	"encoding/json"
	"errors"
	"regexp"
)

// ErrCodeEmptyBucketUnsupported is returned by ObjectScale 4.2 when a bucket is deactivated
// with emptyBucket=true ("Bucket Delete Not Supported"). ObjectScale 4.1, 4.3 and 4.4 accept it.
const ErrCodeEmptyBucketUnsupported = 60027

var emptyBucketUnsupportedText = regexp.MustCompile(`"code"\s*:\s*60027\b`)

// IsEmptyBucketUnsupported reports whether err is the ObjectScale "empty bucket operation is
// unsupported" error (code 60027), so that the caller can retry the deactivate without emptyBucket.
func IsEmptyBucketUnsupported(err error) bool {
	if err == nil {
		return false
	}
	var withBody interface{ Body() []byte }
	if errors.As(err, &withBody) {
		var body struct {
			Code int `json:"code"`
		}
		if json.Unmarshal(withBody.Body(), &body) == nil {
			return body.Code == ErrCodeEmptyBucketUnsupported
		}
	}
	return emptyBucketUnsupportedText.MatchString(err.Error())
}
