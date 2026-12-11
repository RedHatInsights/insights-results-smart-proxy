// Copyright 2026 Red Hat, Inc
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package server_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/RedHatInsights/insights-results-smart-proxy/server"
	"github.com/RedHatInsights/insights-results-smart-proxy/types"
)

func TestValidateRequestID(t *testing.T) {
	tests := []struct {
		name      string
		requestID string
		valid     bool
	}{
		{"legacy alphanumeric", "requestID1", true},
		{"legacy hex", "34355b8e3bb54675b8d02c43818b90ba", true},
		{"dashed UUID", "32ce355f-c9d0-4c70-aec2-fa6d4e4aaa52", true},
		{"uppercase UUID", "32CE355F-C9D0-4C70-AEC2-FA6D4E4AAA52", true},
		{"empty", "", false},
		{"underscore", "_", false},
		{"hyphen only", "-", false},
		{"malformed dashed ID", "not-a-uuid", false},
		{"non-hex UUID", "32ce355g-c9d0-4c70-aec2-fa6d4e4aaa52", false},
		{"short UUID", "32ce355f-c9d0-4c70-aec2-fa6d4e4aaa5", false},
		{"path separator", "32ce355f-c9d0-4c70-aec2-fa6d4e4aaa52/report", false},
		{"Redis key separator", "32ce355f-c9d0-4c70-aec2-fa6d4e4aaa52:reports", false},
		{"wildcard", "32ce355f-c9d0-4c70-aec2-fa6d4e4aaa52*", false},
		{"leading whitespace", " 32ce355f-c9d0-4c70-aec2-fa6d4e4aaa52", false},
		{"trailing newline", "32ce355f-c9d0-4c70-aec2-fa6d4e4aaa52\n", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requestID, err := server.ValidateRequestID(tt.requestID)
			if tt.valid {
				assert.NoError(t, err)
				assert.Equal(t, types.RequestID(tt.requestID), requestID)
			} else {
				assert.Error(t, err)
				assert.Empty(t, requestID)
			}
		})
	}
}
