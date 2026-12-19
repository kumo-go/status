// Copyright (C) 2026 Kumo inc. and its affiliates.
// Licensed under the Apache License, Version 2.0.

package status

import (
	"errors"
	"testing"
)

type wrapTestError struct {
	message string
}

func (e *wrapTestError) Error() string { return e.message }

func TestWrap(t *testing.T) {
	cause := errors.New("underlying failure")

	st := Wrap(StatusCodeNotFound, "resource lookup failed", cause)

	if st.Ok() {
		t.Fatal("wrapped status must not be OK")
	}

	if st.Code() != StatusCodeNotFound {
		t.Fatalf("unexpected code: %v", st.Code())
	}

	if st.Message() != "resource lookup failed" {
		t.Fatalf("unexpected message: %q", st.Message())
	}

	if st.Unwrap() != cause {
		t.Fatal("Unwrap did not return original cause")
	}

	if !errors.Is(st, cause) {
		t.Fatal("errors.Is did not find cause")
	}

	if got, want := st.Error(),
		"NOT_FOUND(s0:0): resource lookup failed"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

func TestWrapErrorsAs(t *testing.T) {
	cause := &wrapTestError{message: "typed failure"}
	st := InternalWrap("operation failed", cause)

	var got *wrapTestError
	if !errors.As(st, &got) {
		t.Fatal("errors.As did not find cause")
	}

	if got != cause {
		t.Fatal("errors.As returned a different cause")
	}
}

func TestWrapCopyOnWrite(t *testing.T) {
	cause := errors.New("cause")
	original := Wrap(StatusCodeInternal, "original", cause)

	copied := original
	copied.AddSourceLocation(0)

	if original.Unwrap() != cause || copied.Unwrap() != cause {
		t.Fatal("copy did not preserve cause")
	}

	if len(original.SourceLocations()) != 0 {
		t.Fatal("copy-on-write mutation leaked into original")
	}

	if len(copied.SourceLocations()) != 1 {
		t.Fatal("copied status did not retain source location")
	}
}

func TestWrapFactories(t *testing.T) {
	tests := []struct {
		name string
		fn   func(string, error) Status
		code StatusCode
	}{
		{"Cancelled", CancelledWrap, StatusCodeCancelled},
		{"Unknown", UnknownWrap, StatusCodeUnknown},
		{"InvalidArgument", InvalidArgumentWrap, StatusCodeInvalidArgument},
		{"DeadlineExceeded", DeadlineExceededWrap, StatusCodeDeadlineExceeded},
		{"NotFound", NotFoundWrap, StatusCodeNotFound},
		{"AlreadyExists", AlreadyExistsWrap, StatusCodeAlreadyExists},
		{"PermissionDenied", PermissionDeniedWrap, StatusCodePermissionDenied},
		{"ResourceExhausted", ResourceExhaustedWrap, StatusCodeResourceExhausted},
		{"FailedPrecondition", FailedPreconditionWrap, StatusCodeFailedPrecondition},
		{"Aborted", AbortedWrap, StatusCodeAborted},
		{"OutOfRange", OutOfRangeWrap, StatusCodeOutOfRange},
		{"Unimplemented", UnimplementedWrap, StatusCodeUnimplemented},
		{"Internal", InternalWrap, StatusCodeInternal},
		{"Unavailable", UnavailableWrap, StatusCodeUnavailable},
		{"DataLoss", DataLossWrap, StatusCodeDataLoss},
		{"Unauthenticated", UnauthenticatedWrap, StatusCodeUnauthenticated},
	}

	cause := errors.New("cause")

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := tt.fn("context", cause)

			if st.Code() != tt.code {
				t.Fatalf("Code() = %v, want %v", st.Code(), tt.code)
			}

			if st.Unwrap() != cause {
				t.Fatal("factory did not preserve cause")
			}
		})
	}
}

func TestWrapPanics(t *testing.T) {
	tests := []struct {
		name  string
		code  StatusCode
		cause error
	}{
		{"OK", StatusCodeOK, errors.New("cause")},
		{"Unknown code", StatusCode(99), errors.New("cause")},
		{
			"Reserved code",
			StatusCodeDoNotUseReservedForFutureExpansionUseDefaultInSwitchInstead,
			errors.New("cause"),
		},
		{"Nil cause", StatusCodeInternal, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()

			_ = Wrap(tt.code, "message", tt.cause)
		})
	}
}

func TestUnwrapWithoutCause(t *testing.T) {
	st := NewStatus(StatusCodeInternal, "ordinary status")

	if st.Unwrap() != nil {
		t.Fatal("ordinary status must not have a cause")
	}
}

func TestMultiStatusNestedCause(t *testing.T) {
	cause := errors.New("underlying failure")
	ms := NewMultiStatus(NotFoundWrap("configuration missing", cause))

	if !errors.Is(ms, cause) {
		t.Fatal("errors.Is did not traverse MultiStatus -> Status -> cause")
	}
}
