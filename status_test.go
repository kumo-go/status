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

package status

import (
	"strings"
	"testing"
)

func TestStatusCodeToString(t *testing.T) {
	tests := []struct {
		name string
		code StatusCode
		want string
	}{
		{"OK", StatusCodeOK, "OK"},
		{"Cancelled", StatusCodeCancelled, "CANCELLED"},
		{"Unknown", StatusCodeUnknown, "UNKNOWN"},
		{"InvalidArgument", StatusCodeInvalidArgument, "INVALID_ARGUMENT"},
		{"DeadlineExceeded", StatusCodeDeadlineExceeded, "DEADLINE_EXCEEDED"},
		{"NotFound", StatusCodeNotFound, "NOT_FOUND"},
		{"AlreadyExists", StatusCodeAlreadyExists, "ALREADY_EXISTS"},
		{"PermissionDenied", StatusCodePermissionDenied, "PERMISSION_DENIED"},
		{"ResourceExhausted", StatusCodeResourceExhausted, "RESOURCE_EXHAUSTED"},
		{"FailedPrecondition", StatusCodeFailedPrecondition, "FAILED_PRECONDITION"},
		{"Aborted", StatusCodeAborted, "ABORTED"},
		{"OutOfRange", StatusCodeOutOfRange, "OUT_OF_RANGE"},
		{"Unimplemented", StatusCodeUnimplemented, "UNIMPLEMENTED"},
		{"Internal", StatusCodeInternal, "INTERNAL"},
		{"Unavailable", StatusCodeUnavailable, "UNAVAILABLE"},
		{"DataLoss", StatusCodeDataLoss, "DATA_LOSS"},
		{"Unauthenticated", StatusCodeUnauthenticated, "UNAUTHENTICATED"},
		{"UnknownCode", StatusCode(99), ""},
		{
			"ReservedCode",
			StatusCodeDoNotUseReservedForFutureExpansionUseDefaultInSwitchInstead,
			"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StatusCodeToString(tt.code); got != tt.want {
				t.Errorf(
					"StatusCodeToString(%d) = %q, want %q",
					tt.code,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestSubStatusTypeString(t *testing.T) {
	tests := []struct {
		subType SubStatusType
		want    string
	}{
		{SubStatusErrno, "s0"},
		{SubStatusSignal, "s1"},
		{SubStatusUser, "s2"},
		{SubStatusType(3), "s3"},
	}

	for _, tt := range tests {
		if got := tt.subType.String(); got != tt.want {
			t.Errorf(
				"SubStatusType(%d).String() = %q, want %q",
				tt.subType,
				got,
				tt.want,
			)
		}
	}
}

func TestNewStatus(t *testing.T) {
	st := NewStatus(StatusCodeNotFound, "resource not found")

	if st.Code() != StatusCodeNotFound {
		t.Errorf("Code() = %v, want %v", st.Code(), StatusCodeNotFound)
	}

	if st.Message() != "resource not found" {
		t.Errorf(
			"Message() = %q, want %q",
			st.Message(),
			"resource not found",
		)
	}

	if st.Ok() {
		t.Error("Ok() = true, want false")
	}

	if st.SubType() != SubStatusErrno {
		t.Errorf("SubType() = %v, want %v", st.SubType(), SubStatusErrno)
	}

	if st.SubCode() != 0 {
		t.Errorf("SubCode() = %d, want 0", st.SubCode())
	}

	if st.payload == nil {
		t.Error("payload is nil, want non-nil")
	}
}

func TestNewStatusWithoutMessage(t *testing.T) {
	st := NewStatus(StatusCodeInternal, "")

	if st.Message() != "" {
		t.Errorf("Message() = %q, want empty string", st.Message())
	}

	if st.payload != nil {
		t.Error("payload should be nil when message is empty")
	}
}

func TestZeroStatus(t *testing.T) {
	var st Status

	if !st.Ok() {
		t.Error("zero Status should be OK")
	}

	if st.Code() != StatusCodeOK {
		t.Errorf("Code() = %v, want %v", st.Code(), StatusCodeOK)
	}

	if st.Message() != "" {
		t.Errorf("Message() = %q, want empty string", st.Message())
	}

	if got, want := st.Error(), "OK(s0:0)"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestOkStatus(t *testing.T) {
	st := OkStatus()

	if !st.Ok() {
		t.Error("Ok() = false, want true")
	}

	if st.Code() != StatusCodeOK {
		t.Errorf("Code() = %v, want %v", st.Code(), StatusCodeOK)
	}

	if st.Message() != "" {
		t.Errorf("Message() = %q, want empty string", st.Message())
	}

	if st.payload != nil {
		t.Error("payload should be nil for OK status")
	}
}

func TestStatusError(t *testing.T) {
	st := NewStatus(StatusCodeNotFound, "resource not found")

	var err error = st

	if got, want := err.Error(), "NOT_FOUND(s0:0): resource not found"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestStatusToString(t *testing.T) {
	tests := []struct {
		name string
		st   Status
		mode StatusToStringMode
		want string
	}{
		{
			name: "OK status",
			st:   OkStatus(),
			mode: StatusToStringNoExtraData,
			want: "OK(s0:0)",
		},
		{
			name: "error without message",
			st:   NewStatus(StatusCodeInternal, ""),
			mode: StatusToStringNoExtraData,
			want: "INTERNAL(s0:0)",
		},
		{
			name: "error with message and no extra data",
			st:   NewStatus(StatusCodeNotFound, "user not found"),
			mode: StatusToStringNoExtraData,
			want: "NOT_FOUND(s0:0)",
		},
		{
			name: "error with message and payload",
			st:   NewStatus(StatusCodeNotFound, "user not found"),
			mode: StatusToStringWithPayload,
			want: "NOT_FOUND(s0:0): user not found",
		},
		{
			name: "unknown status code without extra data",
			st:   NewStatus(StatusCode(99), "unknown"),
			mode: StatusToStringNoExtraData,
			want: "UNKNOWN(s0:0)",
		},
		{
			name: "unknown status code with payload",
			st:   NewStatus(StatusCode(99), "unknown"),
			mode: StatusToStringWithPayload,
			want: "UNKNOWN(s0:0): unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.st.ToString(tt.mode); got != tt.want {
				t.Errorf("ToString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStatusToStringWithSourceLocation(t *testing.T) {
	st := NewStatus(StatusCodeInternal, "internal error")

	payload := st.ensurePayload()
	payload.sourceLocations = []SourceLocation{
		{
			File:     "status_test.go",
			Line:     100,
			Function: "TestStatusToStringWithSourceLocation",
		},
	}

	got := st.ToString(StatusToStringWithSourceLocation)

	if strings.Contains(got, "internal error") {
		t.Errorf("ToString() unexpectedly contains the message: %q", got)
	}

	if !strings.Contains(got, "status_test.go:100") {
		t.Errorf("ToString() does not contain the source location: %q", got)
	}

	if !strings.Contains(got, "TestStatusToStringWithSourceLocation") {
		t.Errorf("ToString() does not contain the function name: %q", got)
	}
}

func TestStatusToStringWithEverything(t *testing.T) {
	st := NewStatus(StatusCodeInternal, "internal error")

	payload := st.ensurePayload()
	payload.sourceLocations = []SourceLocation{
		{
			File:     "status_test.go",
			Line:     100,
			Function: "TestStatusToStringWithEverything",
		},
	}

	got := st.ToString(StatusToStringWithEverything)

	if !strings.Contains(got, "internal error") {
		t.Errorf("ToString() does not contain the message: %q", got)
	}

	if !strings.Contains(got, "status_test.go:100") {
		t.Errorf("ToString() does not contain the source location: %q", got)
	}
}

func TestCallerSourceLocation(t *testing.T) {
	loc := CallerSourceLocation(0)

	if loc.File == "" {
		t.Fatal("CallerSourceLocation() returned an empty file")
	}

	if loc.Line <= 0 {
		t.Errorf("Line = %d, want positive line number", loc.Line)
	}

	if !strings.Contains(loc.Function, "TestCallerSourceLocation") {
		t.Errorf(
			"Function = %q, want TestCallerSourceLocation",
			loc.Function,
		)
	}
}

func TestAddSourceLocation(t *testing.T) {
	t.Run("error with message", func(t *testing.T) {
		st := NewStatus(StatusCodeInternal, "internal error")
		st.AddSourceLocation(0)

		locations := st.SourceLocations()
		if len(locations) != 1 {
			t.Fatalf(
				"SourceLocations() length = %d, want 1",
				len(locations),
			)
		}

		loc := locations[0]
		if loc.File == "" || loc.Line <= 0 {
			t.Errorf("invalid source location: %+v", loc)
		}
	})

	t.Run("OK status", func(t *testing.T) {
		st := OkStatus()
		st.AddSourceLocation(0)

		if len(st.SourceLocations()) != 0 {
			t.Error("OK status should not record source locations")
		}
	})

	t.Run("error without message", func(t *testing.T) {
		st := NewStatus(StatusCodeInternal, "")
		st.AddSourceLocation(0)

		locations := st.SourceLocations()
		if len(locations) != 1 {
			t.Fatalf(
				"SourceLocations() length = %d, want 1",
				len(locations),
			)
		}

		if st.Message() != "" {
			t.Errorf("Message() = %q, want empty string", st.Message())
		}
	})
}

func TestWithSourceLocation(t *testing.T) {
	st := NewStatus(StatusCodeInternal, "internal error")

	got := st.WithSourceLocation(0)

	if got != &st {
		t.Error("WithSourceLocation() should return the original status")
	}

	if len(st.SourceLocations()) != 1 {
		t.Errorf(
			"SourceLocations() length = %d, want 1",
			len(st.SourceLocations()),
		)
	}
}

func TestSourceLocationsReturnsCopy(t *testing.T) {
	st := NewStatus(StatusCodeInternal, "internal error")

	payload := st.ensurePayload()
	payload.sourceLocations = []SourceLocation{
		{File: "original.go", Line: 10},
	}

	locations := st.SourceLocations()
	locations[0].File = "modified.go"

	if got := st.SourceLocations()[0].File; got != "original.go" {
		t.Errorf(
			"SourceLocations() exposed internal data: got %q",
			got,
		)
	}
}

func TestEnsurePayload(t *testing.T) {
	t.Run("creates payload", func(t *testing.T) {
		st := NewStatus(StatusCodeInternal, "")

		payload := st.ensurePayload()
		if payload == nil {
			t.Fatal("ensurePayload() returned nil")
		}

		if st.payload != payload {
			t.Error("ensurePayload() did not assign the payload")
		}
	})

	t.Run("clones existing payload", func(t *testing.T) {
		original := NewStatus(StatusCodeInternal, "internal error")
		originalPayload := original.payload

		copied := original
		copiedPayload := copied.ensurePayload()

		if copiedPayload == originalPayload {
			t.Error("ensurePayload() did not clone the existing payload")
		}

		if original.payload != originalPayload {
			t.Error("original status payload was unexpectedly modified")
		}

		if copiedPayload.message != originalPayload.message {
			t.Errorf(
				"cloned message = %q, want %q",
				copiedPayload.message,
				originalPayload.message,
			)
		}
	})
}

func TestStatusPayloadClone(t *testing.T) {
	original := &statusPayload{
		message: "internal error",
		payloads: map[string][]byte{
			"key":   []byte("value"),
			"empty": nil,
		},
		sourceLocations: []SourceLocation{
			{
				File:     "original.go",
				Line:     10,
				Function: "originalFunction",
			},
		},
	}

	cloned := original.clone()

	if cloned == nil {
		t.Fatal("clone() returned nil")
	}

	if cloned == original {
		t.Fatal("clone() returned the original payload")
	}

	if cloned.message != original.message {
		t.Errorf(
			"cloned message = %q, want %q",
			cloned.message,
			original.message,
		)
	}

	cloned.payloads["key"][0] = 'V'

	if got, want := string(original.payloads["key"]), "value"; got != want {
		t.Errorf("original payload was modified: got %q, want %q", got, want)
	}

	cloned.payloads["new"] = []byte("new value")

	if _, ok := original.payloads["new"]; ok {
		t.Error("original payload map was modified")
	}

	if cloned.payloads["empty"] != nil {
		t.Error("nil payload slice was not preserved")
	}

	cloned.sourceLocations[0].File = "modified.go"

	if got, want := original.sourceLocations[0].File, "original.go"; got != want {
		t.Errorf(
			"original source location was modified: got %q, want %q",
			got,
			want,
		)
	}
}

func TestStatusPayloadCloneNil(t *testing.T) {
	var payload *statusPayload

	if got := payload.clone(); got != nil {
		t.Errorf("clone() = %v, want nil", got)
	}
}

func TestStatusPayloadIsolation(t *testing.T) {
	original := NewStatus(StatusCodeInternal, "internal error")

	originalPayload := original.ensurePayload()
	originalPayload.payloads = map[string][]byte{
		"key": []byte("value"),
	}

	copied := original
	copiedPayload := copied.ensurePayload()

	copiedPayload.message = "modified error"
	copiedPayload.payloads["key"][0] = 'V'
	copiedPayload.sourceLocations = append(
		copiedPayload.sourceLocations,
		SourceLocation{File: "modified.go"},
	)

	if got, want := original.Message(), "internal error"; got != want {
		t.Errorf("original message = %q, want %q", got, want)
	}

	if got, want := string(original.payload.payloads["key"]), "value"; got != want {
		t.Errorf("original payload = %q, want %q", got, want)
	}

	if len(original.SourceLocations()) != 0 {
		t.Error("original source locations were unexpectedly modified")
	}
}

func TestErrorFactories(t *testing.T) {
	tests := []struct {
		name string
		fn   func(string, ...any) Status
		code StatusCode
	}{
		{"Cancelled", CancelledErrorf, StatusCodeCancelled},
		{"Unknown", UnknownErrorf, StatusCodeUnknown},
		{"InvalidArgument", InvalidArgumentErrorf, StatusCodeInvalidArgument},
		{"DeadlineExceeded", DeadlineExceededErrorf, StatusCodeDeadlineExceeded},
		{"NotFound", NotFoundErrorf, StatusCodeNotFound},
		{"AlreadyExists", AlreadyExistsErrorf, StatusCodeAlreadyExists},
		{"PermissionDenied", PermissionDeniedErrorf, StatusCodePermissionDenied},
		{"ResourceExhausted", ResourceExhaustedErrorf, StatusCodeResourceExhausted},
		{"FailedPrecondition", FailedPreconditionErrorf, StatusCodeFailedPrecondition},
		{"Aborted", AbortedErrorf, StatusCodeAborted},
		{"OutOfRange", OutOfRangeErrorf, StatusCodeOutOfRange},
		{"Unimplemented", UnimplementedErrorf, StatusCodeUnimplemented},
		{"Internal", InternalErrorf, StatusCodeInternal},
		{"Unavailable", UnavailableErrorf, StatusCodeUnavailable},
		{"DataLoss", DataLossErrorf, StatusCodeDataLoss},
		{"Unauthenticated", UnauthenticatedErrorf, StatusCodeUnauthenticated},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := tt.fn("request %d failed", 42)

			if st.Code() != tt.code {
				t.Errorf("Code() = %v, want %v", st.Code(), tt.code)
			}

			if got, want := st.Message(), "request 42 failed"; got != want {
				t.Errorf("Message() = %q, want %q", got, want)
			}

			if st.Ok() {
				t.Error("Ok() = true, want false")
			}
		})
	}
}
func TestStatusErrorPredicates(t *testing.T) {
	tests := []struct {
		name string
		code StatusCode
		fn   func(Status) bool
	}{
		{"Cancelled", StatusCodeCancelled, Status.IsCancelledError},
		{"Unknown", StatusCodeUnknown, Status.IsUnknownError},
		{"InvalidArgument", StatusCodeInvalidArgument, Status.IsInvalidArgumentError},
		{"DeadlineExceeded", StatusCodeDeadlineExceeded, Status.IsDeadlineExceededError},
		{"NotFound", StatusCodeNotFound, Status.IsNotFoundError},
		{"AlreadyExists", StatusCodeAlreadyExists, Status.IsAlreadyExistsError},
		{"PermissionDenied", StatusCodePermissionDenied, Status.IsPermissionDeniedError},
		{"ResourceExhausted", StatusCodeResourceExhausted, Status.IsResourceExhaustedError},
		{"FailedPrecondition", StatusCodeFailedPrecondition, Status.IsFailedPreconditionError},
		{"Aborted", StatusCodeAborted, Status.IsAbortedError},
		{"OutOfRange", StatusCodeOutOfRange, Status.IsOutOfRangeError},
		{"Unimplemented", StatusCodeUnimplemented, Status.IsUnimplementedError},
		{"Internal", StatusCodeInternal, Status.IsInternalError},
		{"Unavailable", StatusCodeUnavailable, Status.IsUnavailableError},
		{"DataLoss", StatusCodeDataLoss, Status.IsDataLossError},
		{"Unauthenticated", StatusCodeUnauthenticated, Status.IsUnauthenticatedError},
	}

	codes := []StatusCode{
		StatusCodeOK,
		StatusCodeCancelled,
		StatusCodeUnknown,
		StatusCodeInvalidArgument,
		StatusCodeDeadlineExceeded,
		StatusCodeNotFound,
		StatusCodeAlreadyExists,
		StatusCodePermissionDenied,
		StatusCodeResourceExhausted,
		StatusCodeFailedPrecondition,
		StatusCodeAborted,
		StatusCodeOutOfRange,
		StatusCodeUnimplemented,
		StatusCodeInternal,
		StatusCodeUnavailable,
		StatusCodeDataLoss,
		StatusCodeUnauthenticated,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, code := range codes {
				st := NewStatus(code, "")
				want := code == tt.code

				if got := tt.fn(st); got != want {
					t.Errorf(
						"%s(StatusCodeToString(%d)) = %v, want %v",
						tt.name,
						code,
						got,
						want,
					)
				}
			}
		})
	}
}
