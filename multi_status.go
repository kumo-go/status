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

import (
	"strings"
)

// MultiStatus represents multiple statuses.
type MultiStatus struct {
	first_error int
	statuses    []Status
}

// NewMultiStatus creates a MultiStatus containing the specified statuses.
func NewMultiStatus(statuses ...Status) MultiStatus {
	var m MultiStatus
	m.AppendAll(statuses...)
	return m
}

// Combine combines multiple statuses into a MultiStatus.
func Combine(statuses ...Status) MultiStatus {
	return NewMultiStatus(statuses...)
}

// Append appends a status to the MultiStatus.
func (m *MultiStatus) Append(status Status) {
	if m == nil {
		return
	}

	m.append(status)
}

// AppendAll appends multiple statuses to the MultiStatus.
func (m *MultiStatus) AppendAll(statuses ...Status) {
	if m == nil || len(statuses) == 0 {
		return
	}

	oldLen := len(m.statuses)
	newLen := oldLen + len(statuses)

	combined := make([]Status, newLen)
	copy(combined, m.statuses)
	copy(combined[oldLen:], statuses)

	// No previous error: initialize first_error to the new length.
	if m.first_error >= oldLen {
		m.first_error = newLen

		for i := oldLen; i < newLen; i++ {
			if !combined[i].Ok() {
				m.first_error = i
				break
			}
		}
	}

	m.statuses = combined
}

// append appends a single status without allocating a temporary slice.
func (m *MultiStatus) append(status Status) {
	index := len(m.statuses)

	statuses := make([]Status, index+1)
	copy(statuses, m.statuses)
	statuses[index] = status

	if m.first_error >= index {
		m.first_error = index + 1

		if !status.Ok() {
			m.first_error = index
		}
	}

	m.statuses = statuses
}

// Ok reports whether all statuses are successful.
func (m MultiStatus) Ok() bool {
	return m.first_error >= len(m.statuses)
}

// Len returns the number of statuses, including successful statuses.
func (m MultiStatus) Len() int {
	return len(m.statuses)
}

// FirstError returns the index and value of the first failed status.
// The boolean result reports whether a failed status exists.
func (m MultiStatus) FirstError() (int, Status, bool) {
	if m.Ok() {
		return 0, Status{}, false
	}

	index := m.first_error
	return index, m.statuses[index], true
}

func (m MultiStatus) ErrorIndices() []int {
	if m.Ok() {
		return []int{}
	}

	indices := make([]int, 0, len(m.statuses)-m.first_error)

	for i := m.first_error; i < len(m.statuses); i++ {
		if !m.statuses[i].Ok() {
			indices = append(indices, i)
		}
	}

	return indices
}

// Get returns the status at the specified index.
// The boolean result reports whether the index is valid.
func (m MultiStatus) Get(index int) (Status, bool) {
	if index < 0 || index >= len(m.statuses) {
		return Status{}, false
	}

	return m.statuses[index], true
}

// Statuses returns a copy of all statuses.
func (m MultiStatus) Statuses() []Status {
	if len(m.statuses) == 0 {
		return nil
	}

	statuses := make([]Status, len(m.statuses))
	copy(statuses, m.statuses)

	return statuses
}

// Range calls fn for each status in order.
// Iteration stops when fn returns false.
func (m MultiStatus) Range(fn func(index int, status Status) bool) {
	if fn == nil {
		return
	}

	for i, status := range m.statuses {
		if !fn(i, status) {
			return
		}
	}
}

// RangeErrors calls fn for each failed status in order.
// Iteration stops when fn returns false.
func (m MultiStatus) RangeErrors(fn func(index int, status Status) bool) {
	if fn == nil || m.Ok() {
		return
	}

	for i := m.first_error; i < len(m.statuses); i++ {
		status := m.statuses[i]
		if status.Ok() {
			continue
		}

		if !fn(i, status) {
			return
		}
	}
}

// ToString returns the formatted statuses.
// Each status is formatted using the specified mode.
func (m MultiStatus) ToString(mode StatusToStringMode) string {
	if len(m.statuses) == 0 {
		return ""
	}

	var b strings.Builder

	for i, status := range m.statuses {
		if i > 0 {
			b.WriteByte('\n')
		}

		b.WriteString(status.ToString(mode))
	}

	return b.String()
}

// Error implements the error interface.
// Only failed statuses are included in the error message.
func (m MultiStatus) Error() string {
	if m.Ok() {
		return ""
	}

	var b strings.Builder

	first := true

	for i := m.first_error; i < len(m.statuses); i++ {
		status := m.statuses[i]
		if status.Ok() {
			continue
		}

		if !first {
			b.WriteString("; ")
		}

		b.WriteString(status.Error())
		first = false
	}

	return b.String()
}

// Unwrap returns all failed statuses as errors.
func (m MultiStatus) Unwrap() []error {
	if m.Ok() {
		return nil
	}

	errs := make([]error, 0, len(m.statuses)-m.first_error)

	for i := m.first_error; i < len(m.statuses); i++ {
		if !m.statuses[i].Ok() {
			errs = append(errs, m.statuses[i])
		}
	}

	return errs
}

// Err returns nil when all statuses are successful.
// Otherwise, it returns the MultiStatus as an error.
func (m MultiStatus) Err() error {
	if m.Ok() {
		return nil
	}

	return m
}

// AppendInto appends a status to the destination MultiStatus.
// It returns true if the appended status is an error.
func AppendInto(dst *MultiStatus, status Status) bool {
	if dst == nil {
		return !status.Ok()
	}

	dst.Append(status)
	return !status.Ok()
}

// Update replaces the status at the specified index.
// It returns false if the index is out of range.
func (m *MultiStatus) Update(index int, status Status) bool {
	if m == nil || index < 0 || index >= len(m.statuses) {
		return false
	}

	m.statuses[index] = status

	// Recalculate the first error only when the current first error
	// has been replaced by a successful status.
	if index == m.first_error && status.Ok() {
		m.first_error = len(m.statuses)

		for i := index + 1; i < len(m.statuses); i++ {
			if !m.statuses[i].Ok() {
				m.first_error = i
				break
			}
		}

		return true
	}

	// A newly failed status becomes the first error when no earlier
	// failed status exists.
	if !status.Ok() && index < m.first_error {
		m.first_error = index
	}

	return true
}
