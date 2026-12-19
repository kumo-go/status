// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//  http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package status

// SourceLocation represents the source location where a status was created.
type SourceLocation struct {
	File     string
	Line     int
	Function string
}

// statusPayload stores optional payloads and source locations.
//
// Status values may share this structure when copied. Before modifying
// the structure, Status creates an independent deep copy.
type statusPayload struct {
	payloads        map[string][]byte
	sourceLocations []SourceLocation
	message         string
	cause           error
}

// clone creates an independent deep copy of the status payload.
func (p *statusPayload) clone() *statusPayload {
	if p == nil {
		return nil
	}

	cloned := &statusPayload{
		message: p.message,
		cause:   p.cause,
	}

	if len(p.payloads) > 0 {
		cloned.payloads = make(map[string][]byte, len(p.payloads))
		for key, value := range p.payloads {
			if value == nil {
				cloned.payloads[key] = nil
				continue
			}

			cloned.payloads[key] = append([]byte{}, value...)
		}
	}

	if len(p.sourceLocations) > 0 {
		cloned.sourceLocations = append(
			[]SourceLocation(nil),
			p.sourceLocations...,
		)
	}

	return cloned
}
