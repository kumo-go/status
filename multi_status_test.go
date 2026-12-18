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
	"reflect"
	"strings"
	"testing"
)

func TestNewMultiStatus(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		m := NewMultiStatus()

		if !m.Ok() {
			t.Error("Ok() = false, want true")
		}
		if m.Len() != 0 {
			t.Errorf("Len() = %d, want 0", m.Len())
		}
		if m.first_error != 0 {
			t.Errorf("first_error = %d, want 0", m.first_error)
		}
	})

	t.Run("all successful", func(t *testing.T) {
		m := NewMultiStatus(
			OkStatus(),
			OkStatus(),
			OkStatus(),
		)

		if !m.Ok() {
			t.Error("Ok() = false, want true")
		}
		if m.Len() != 3 {
			t.Errorf("Len() = %d, want 3", m.Len())
		}
		if m.first_error != 3 {
			t.Errorf("first_error = %d, want 3", m.first_error)
		}
	})

	t.Run("contains errors", func(t *testing.T) {
		m := NewMultiStatus(
			OkStatus(),
			NotFoundErrorf("not found"),
			OkStatus(),
			InternalErrorf("internal error"),
		)

		if m.Ok() {
			t.Error("Ok() = true, want false")
		}
		if m.Len() != 4 {
			t.Errorf("Len() = %d, want 4", m.Len())
		}
		if m.first_error != 1 {
			t.Errorf("first_error = %d, want 1", m.first_error)
		}
	})
}

func TestCombine(t *testing.T) {
	m := Combine(
		OkStatus(),
		NotFoundErrorf("not found"),
		InternalErrorf("internal error"),
	)

	if m.Len() != 3 {
		t.Errorf("Len() = %d, want 3", m.Len())
	}

	if got, want := m.ErrorIndices(), []int{1, 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("ErrorIndices() = %v, want %v", got, want)
	}
}

func TestMultiStatusAppend(t *testing.T) {
	var m MultiStatus

	m.Append(OkStatus())

	if !m.Ok() {
		t.Error("Ok() = false after appending OK status")
	}
	if m.Len() != 1 {
		t.Errorf("Len() = %d, want 1", m.Len())
	}

	m.Append(NotFoundErrorf("not found"))

	if m.Ok() {
		t.Error("Ok() = true after appending error")
	}
	if m.first_error != 1 {
		t.Errorf("first_error = %d, want 1", m.first_error)
	}

	m.Append(OkStatus())
	m.Append(InternalErrorf("internal error"))

	if m.Len() != 4 {
		t.Errorf("Len() = %d, want 4", m.Len())
	}
	if m.first_error != 1 {
		t.Errorf("first_error = %d, want 1", m.first_error)
	}

	if got, want := m.ErrorIndices(), []int{1, 3}; !reflect.DeepEqual(got, want) {
		t.Errorf("ErrorIndices() = %v, want %v", got, want)
	}
}

func TestMultiStatusAppendAll(t *testing.T) {
	var m MultiStatus

	m.AppendAll(
		OkStatus(),
		OkStatus(),
		NotFoundErrorf("not found"),
		OkStatus(),
		InternalErrorf("internal error"),
	)

	if m.Len() != 5 {
		t.Errorf("Len() = %d, want 5", m.Len())
	}
	if m.first_error != 2 {
		t.Errorf("first_error = %d, want 2", m.first_error)
	}

	if got, want := m.ErrorIndices(), []int{2, 4}; !reflect.DeepEqual(got, want) {
		t.Errorf("ErrorIndices() = %v, want %v", got, want)
	}

	m.AppendAll()

	if m.Len() != 5 {
		t.Errorf("Len() after empty AppendAll = %d, want 5", m.Len())
	}
}

func TestMultiStatusAppendNilReceiver(t *testing.T) {
	var m *MultiStatus

	m.Append(InternalErrorf("internal error"))
	m.AppendAll(InternalErrorf("internal error"))

	if AppendInto(nil, InternalErrorf("internal error")) != true {
		t.Error("AppendInto(nil, error) = false, want true")
	}

	if AppendInto(nil, OkStatus()) {
		t.Error("AppendInto(nil, OK) = true, want false")
	}
}

func TestMultiStatusOk(t *testing.T) {
	tests := []struct {
		name string
		m    MultiStatus
		want bool
	}{
		{
			name: "zero value",
			m:    MultiStatus{},
			want: true,
		},
		{
			name: "all successful",
			m:    NewMultiStatus(OkStatus(), OkStatus()),
			want: true,
		},
		{
			name: "contains error",
			m:    NewMultiStatus(OkStatus(), InternalErrorf("failed")),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.m.Ok(); got != tt.want {
				t.Errorf("Ok() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMultiStatusFirstError(t *testing.T) {
	t.Run("no error", func(t *testing.T) {
		m := NewMultiStatus(OkStatus(), OkStatus())

		index, status, ok := m.FirstError()

		if ok {
			t.Fatal("FirstError() ok = true, want false")
		}
		if index != 0 {
			t.Errorf("index = %d, want 0", index)
		}
		if !status.Ok() {
			t.Error("returned status should be OK")
		}
	})

	t.Run("first error", func(t *testing.T) {
		m := NewMultiStatus(
			OkStatus(),
			NotFoundErrorf("not found"),
			InternalErrorf("internal error"),
		)

		index, status, ok := m.FirstError()

		if !ok {
			t.Fatal("FirstError() ok = false, want true")
		}
		if index != 1 {
			t.Errorf("index = %d, want 1", index)
		}
		if status.Code() != StatusCodeNotFound {
			t.Errorf("Code() = %v, want %v", status.Code(), StatusCodeNotFound)
		}
	})
}
func TestMultiStatusErrorIndices(t *testing.T) {
	tests := []struct {
		name string
		m    MultiStatus
		want []int
	}{
		{
			name: "empty",
			m:    NewMultiStatus(),
			want: []int{},
		},
		{
			name: "all successful",
			m:    NewMultiStatus(OkStatus(), OkStatus()),
			want: []int{},
		},
		{
			name: "first item failed",
			m: NewMultiStatus(
				InternalErrorf("first"),
				OkStatus(),
				NotFoundErrorf("third"),
			),
			want: []int{0, 2},
		},
		{
			name: "errors after successful items",
			m: NewMultiStatus(
				OkStatus(),
				OkStatus(),
				InternalErrorf("third"),
				OkStatus(),
				NotFoundErrorf("fifth"),
			),
			want: []int{2, 4},
		},
		{
			name: "all failed",
			m: NewMultiStatus(
				InternalErrorf("first"),
				NotFoundErrorf("second"),
			),
			want: []int{0, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.m.ErrorIndices()

			if got == nil {
				t.Fatal("ErrorIndices() returned nil, want non-nil slice")
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ErrorIndices() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMultiStatusGet(t *testing.T) {
	m := NewMultiStatus(
		OkStatus(),
		NotFoundErrorf("not found"),
		InternalErrorf("internal error"),
	)

	tests := []struct {
		index int
		valid bool
		code  StatusCode
	}{
		{-1, false, StatusCodeOK},
		{0, true, StatusCodeOK},
		{1, true, StatusCodeNotFound},
		{2, true, StatusCodeInternal},
		{3, false, StatusCodeOK},
	}

	for _, tt := range tests {
		got, ok := m.Get(tt.index)

		if ok != tt.valid {
			t.Errorf("Get(%d) valid = %v, want %v", tt.index, ok, tt.valid)
			continue
		}

		if ok && got.Code() != tt.code {
			t.Errorf("Get(%d).Code() = %v, want %v", tt.index, got.Code(), tt.code)
		}
	}
}

func TestMultiStatusStatusesReturnsCopy(t *testing.T) {
	m := NewMultiStatus(
		InternalErrorf("internal error"),
		NotFoundErrorf("not found"),
	)

	statuses := m.Statuses()
	statuses[0] = OkStatus()

	if m.Ok() {
		t.Error("modifying returned statuses changed MultiStatus")
	}

	if m.first_error != 0 {
		t.Errorf("first_error = %d, want 0", m.first_error)
	}
}

func TestMultiStatusRange(t *testing.T) {
	m := NewMultiStatus(
		OkStatus(),
		NotFoundErrorf("not found"),
		OkStatus(),
		InternalErrorf("internal error"),
	)

	var indices []int

	m.Range(func(index int, status Status) bool {
		indices = append(indices, index)
		return true
	})

	if want := []int{0, 1, 2, 3}; !reflect.DeepEqual(indices, want) {
		t.Errorf("Range indices = %v, want %v", indices, want)
	}
}

func TestMultiStatusRangeStops(t *testing.T) {
	m := NewMultiStatus(
		OkStatus(),
		NotFoundErrorf("not found"),
		InternalErrorf("internal error"),
	)

	var indices []int

	m.Range(func(index int, status Status) bool {
		indices = append(indices, index)
		return index < 1
	})

	if want := []int{0, 1}; !reflect.DeepEqual(indices, want) {
		t.Errorf("Range indices = %v, want %v", indices, want)
	}
}

func TestMultiStatusRangeNilCallback(t *testing.T) {
	m := NewMultiStatus(InternalErrorf("failed"))
	m.Range(nil)
	m.RangeErrors(nil)
}

func TestMultiStatusRangeErrors(t *testing.T) {
	m := NewMultiStatus(
		OkStatus(),
		NotFoundErrorf("not found"),
		OkStatus(),
		InternalErrorf("internal error"),
		OkStatus(),
	)

	var indices []int

	m.RangeErrors(func(index int, status Status) bool {
		indices = append(indices, index)

		if status.Ok() {
			t.Errorf("RangeErrors returned successful status at index %d", index)
		}

		return true
	})

	if want := []int{1, 3}; !reflect.DeepEqual(indices, want) {
		t.Errorf("RangeErrors indices = %v, want %v", indices, want)
	}
}

func TestMultiStatusRangeErrorsStops(t *testing.T) {
	m := NewMultiStatus(
		OkStatus(),
		InternalErrorf("first"),
		NotFoundErrorf("second"),
	)

	var indices []int

	m.RangeErrors(func(index int, status Status) bool {
		indices = append(indices, index)
		return false
	})

	if want := []int{1}; !reflect.DeepEqual(indices, want) {
		t.Errorf("RangeErrors indices = %v, want %v", indices, want)
	}
}

func TestMultiStatusToString(t *testing.T) {
	m := NewMultiStatus(
		OkStatus(),
		NotFoundErrorf("not found"),
		InternalErrorf("internal error"),
	)

	got := m.ToString(StatusToStringDefault)

	for _, want := range []string{
		"OK(s0:0)",
		"NOT_FOUND(s0:0): not found",
		"INTERNAL(s0:0): internal error",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("ToString() does not contain %q: %q", want, got)
		}
	}
}

func TestMultiStatusToStringEmpty(t *testing.T) {
	var m MultiStatus

	if got := m.ToString(StatusToStringDefault); got != "" {
		t.Errorf("ToString() = %q, want empty string", got)
	}
}

func TestMultiStatusError(t *testing.T) {
	m := NewMultiStatus(
		OkStatus(),
		NotFoundErrorf("not found"),
		OkStatus(),
		InternalErrorf("internal error"),
	)

	got := m.Error()

	if !strings.Contains(got, "NOT_FOUND(s0:0): not found") {
		t.Errorf("Error() does not contain first error: %q", got)
	}

	if !strings.Contains(got, "INTERNAL(s0:0): internal error") {
		t.Errorf("Error() does not contain second error: %q", got)
	}

	if strings.Contains(got, "OK(s0:0)") {
		t.Errorf("Error() unexpectedly contains successful status: %q", got)
	}
}

func TestMultiStatusErrorEmpty(t *testing.T) {
	var m MultiStatus

	if got := m.Error(); got != "" {
		t.Errorf("Error() = %q, want empty string", got)
	}
}
func TestMultiStatusErr(t *testing.T) {
	t.Run("all successful", func(t *testing.T) {
		m := NewMultiStatus(OkStatus(), OkStatus())

		if err := m.Err(); err != nil {
			t.Errorf("Err() = %v, want nil", err)
		}
	})

	t.Run("contains errors", func(t *testing.T) {
		status := InternalErrorf("failed")
		m := NewMultiStatus(status)

		err := m.Err()
		if err == nil {
			t.Fatal("Err() = nil, want non-nil")
		}

		if got := err.Error(); got != status.Error() {
			t.Errorf("Err().Error() = %q, want %q", got, status.Error())
		}
	})
}

func TestMultiStatusUnwrap(t *testing.T) {
	m := NewMultiStatus(
		OkStatus(),
		NotFoundErrorf("not found"),
		OkStatus(),
		InternalErrorf("internal error"),
	)

	errs := m.Unwrap()

	if len(errs) != 2 {
		t.Fatalf("Unwrap() length = %d, want 2", len(errs))
	}

	if errs[0].Error() != "NOT_FOUND(s0:0): not found" {
		t.Errorf("errs[0] = %q", errs[0].Error())
	}

	if errs[1].Error() != "INTERNAL(s0:0): internal error" {
		t.Errorf("errs[1] = %q", errs[1].Error())
	}
}

func TestMultiStatusUpdate(t *testing.T) {
	m := NewMultiStatus(
		OkStatus(),
		NotFoundErrorf("not found"),
		OkStatus(),
		InternalErrorf("internal error"),
	)

	if !m.Update(1, OkStatus()) {
		t.Fatal("Update(1) = false, want true")
	}

	if m.first_error != 3 {
		t.Errorf("first_error = %d, want 3", m.first_error)
	}

	if !m.Update(3, OkStatus()) {
		t.Fatal("Update(3) = false, want true")
	}

	if !m.Ok() {
		t.Error("Ok() = false after all errors were resolved")
	}

	if m.first_error != m.Len() {
		t.Errorf("first_error = %d, want %d", m.first_error, m.Len())
	}
}

func TestMultiStatusUpdateIntroducesEarlierError(t *testing.T) {
	m := NewMultiStatus(
		OkStatus(),
		OkStatus(),
		InternalErrorf("third"),
	)

	if !m.Update(0, NotFoundErrorf("first")) {
		t.Fatal("Update(0) = false, want true")
	}

	if m.first_error != 0 {
		t.Errorf("first_error = %d, want 0", m.first_error)
	}

	if got, want := m.ErrorIndices(), []int{0, 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("ErrorIndices() = %v, want %v", got, want)
	}
}

func TestMultiStatusUpdateLaterError(t *testing.T) {
	m := NewMultiStatus(
		InternalErrorf("first"),
		OkStatus(),
	)

	if !m.Update(1, NotFoundErrorf("second")) {
		t.Fatal("Update(1) = false, want true")
	}

	if m.first_error != 0 {
		t.Errorf("first_error = %d, want 0", m.first_error)
	}

	if got, want := m.ErrorIndices(), []int{0, 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("ErrorIndices() = %v, want %v", got, want)
	}
}

func TestMultiStatusUpdateInvalidIndex(t *testing.T) {
	m := NewMultiStatus(OkStatus())

	if m.Update(-1, InternalErrorf("failed")) {
		t.Error("Update(-1) = true, want false")
	}

	if m.Update(1, InternalErrorf("failed")) {
		t.Error("Update(1) = true, want false")
	}

	if m.Len() != 1 {
		t.Errorf("Len() = %d, want 1", m.Len())
	}
}

func TestMultiStatusUpdateNilReceiver(t *testing.T) {
	var m *MultiStatus

	if m.Update(0, InternalErrorf("failed")) {
		t.Error("Update() on nil receiver = true, want false")
	}
}

func TestMultiStatusCopyIsolation(t *testing.T) {
	original := NewMultiStatus(
		OkStatus(),
		InternalErrorf("internal error"),
	)

	copied := original

	copied.Append(NotFoundErrorf("not found"))

	if original.Len() != 2 {
		t.Errorf("original Len() = %d, want 2", original.Len())
	}

	if copied.Len() != 3 {
		t.Errorf("copied Len() = %d, want 3", copied.Len())
	}

	if got, want := original.ErrorIndices(), []int{1}; !reflect.DeepEqual(got, want) {
		t.Errorf("original ErrorIndices() = %v, want %v", got, want)
	}

	if got, want := copied.ErrorIndices(), []int{1, 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("copied ErrorIndices() = %v, want %v", got, want)
	}
}

func TestMultiStatusCopyUpdateIsolation(t *testing.T) {
	original := NewMultiStatus(
		OkStatus(),
		InternalErrorf("internal error"),
	)

	copied := original

	if !copied.Update(1, OkStatus()) {
		t.Fatal("Update() = false, want true")
	}

	if original.Ok() {
		t.Error("updating copied MultiStatus modified original")
	}

	if !copied.Ok() {
		t.Error("copied MultiStatus should be OK")
	}
}

func TestAppendInto(t *testing.T) {
	var m MultiStatus

	if AppendInto(&m, OkStatus()) {
		t.Error("AppendInto() = true for OK status")
	}

	if !AppendInto(&m, InternalErrorf("failed")) {
		t.Error("AppendInto() = false for failed status")
	}

	if m.Len() != 2 {
		t.Errorf("Len() = %d, want 2", m.Len())
	}

	if m.first_error != 1 {
		t.Errorf("first_error = %d, want 1", m.first_error)
	}
}
