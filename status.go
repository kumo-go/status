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
	"fmt"
	"runtime"
	"strings"
)

// StatusCode represents a canonical error code.
// The values are aligned with google.rpc.Code.
type StatusCode int8

const (
	// StatusCodeOK indicates that the operation completed successfully.
	StatusCodeOK StatusCode = iota

	// StatusCodeCancelled indicates that the operation was cancelled.
	StatusCodeCancelled

	// StatusCodeUnknown indicates an unknown error.
	StatusCodeUnknown

	// StatusCodeInvalidArgument indicates that the client specified an invalid argument.
	StatusCodeInvalidArgument

	// StatusCodeDeadlineExceeded indicates that the deadline expired before the operation completed.
	StatusCodeDeadlineExceeded

	// StatusCodeNotFound indicates that the requested resource was not found.
	StatusCodeNotFound

	// StatusCodeAlreadyExists indicates that the resource already exists.
	StatusCodeAlreadyExists

	// StatusCodePermissionDenied indicates that the caller does not have permission to perform the operation.
	StatusCodePermissionDenied

	// StatusCodeResourceExhausted indicates that a resource has been exhausted.
	StatusCodeResourceExhausted

	// StatusCodeFailedPrecondition indicates that the operation was rejected because the system is not in a required state.
	StatusCodeFailedPrecondition

	// StatusCodeAborted indicates that the operation was aborted, typically due to a concurrency issue.
	StatusCodeAborted

	// StatusCodeOutOfRange indicates that the operation was attempted beyond the valid range.
	StatusCodeOutOfRange

	// StatusCodeUnimplemented indicates that the operation is not implemented or supported.
	StatusCodeUnimplemented

	// StatusCodeInternal indicates an internal server error.
	StatusCodeInternal

	// StatusCodeUnavailable indicates that the service is currently unavailable.
	StatusCodeUnavailable

	// StatusCodeDataLoss indicates unrecoverable data loss or corruption.
	StatusCodeDataLoss

	// StatusCodeUnauthenticated indicates that the request does not have valid authentication credentials.
	StatusCodeUnauthenticated

	// StatusCodeDoNotUseReservedForFutureExpansionUseDefaultInSwitchInstead is reserved for future expansion and must not be used.
	StatusCodeDoNotUseReservedForFutureExpansionUseDefaultInSwitchInstead StatusCode = 20
)

// StatusCodeToString returns the string representation of a status code.
// It returns an empty string for unknown status codes.
func StatusCodeToString(code StatusCode) string {
	switch code {
	case StatusCodeOK:
		return "OK"
	case StatusCodeCancelled:
		return "CANCELLED"
	case StatusCodeUnknown:
		return "UNKNOWN"
	case StatusCodeInvalidArgument:
		return "INVALID_ARGUMENT"
	case StatusCodeDeadlineExceeded:
		return "DEADLINE_EXCEEDED"
	case StatusCodeNotFound:
		return "NOT_FOUND"
	case StatusCodeAlreadyExists:
		return "ALREADY_EXISTS"
	case StatusCodePermissionDenied:
		return "PERMISSION_DENIED"
	case StatusCodeResourceExhausted:
		return "RESOURCE_EXHAUSTED"
	case StatusCodeFailedPrecondition:
		return "FAILED_PRECONDITION"
	case StatusCodeAborted:
		return "ABORTED"
	case StatusCodeOutOfRange:
		return "OUT_OF_RANGE"
	case StatusCodeUnimplemented:
		return "UNIMPLEMENTED"
	case StatusCodeInternal:
		return "INTERNAL"
	case StatusCodeUnavailable:
		return "UNAVAILABLE"
	case StatusCodeDataLoss:
		return "DATA_LOSS"
	case StatusCodeUnauthenticated:
		return "UNAUTHENTICATED"
	default:
		return ""
	}
}

// SubStatusType identifies the namespace of a sub-status code.
type SubStatusType uint8

const (
	// SubStatusErrno identifies an operating system error code.
	SubStatusErrno SubStatusType = 0

	// SubStatusSignal identifies a signal code.
	SubStatusSignal SubStatusType = 1

	// SubStatusUser identifies a user-defined error code.
	SubStatusUser SubStatusType = 2
)

// String returns the string representation of a sub-status type.
func (s SubStatusType) String() string {
	return fmt.Sprintf("s%d", s)
}

// CallerSourceLocation captures the caller's source location.
func CallerSourceLocation(skip int) SourceLocation {
	pc, file, line, ok := runtime.Caller(skip + 1)
	if !ok {
		return SourceLocation{}
	}

	function := ""
	if fn := runtime.FuncForPC(pc); fn != nil {
		function = fn.Name()
	}

	return SourceLocation{
		File:     file,
		Line:     line,
		Function: function,
	}
}

// StatusToStringMode controls which additional information is included in a status string.
type StatusToStringMode uint32

const (
	// StatusToStringNoExtraData excludes additional status information.
	StatusToStringNoExtraData StatusToStringMode = 0

	// StatusToStringWithPayload includes payload information.
	StatusToStringWithPayload StatusToStringMode = 1 << 0

	// StatusToStringWithSourceLocation includes source locations.
	StatusToStringWithSourceLocation StatusToStringMode = 1 << 1

	// StatusToStringWithEverything includes all additional status information.
	StatusToStringWithEverything StatusToStringMode = ^StatusToStringMode(0)

	// StatusToStringDefault is the default string representation mode.
	StatusToStringDefault StatusToStringMode = StatusToStringWithPayload
)

// Status represents an error status with optional contextual information.
//
// The zero value represents an OK status.
type Status struct {
	code    StatusCode
	subType SubStatusType
	subCode int32
	payload *statusPayload
}

// NewStatus creates a status with the specified code and message.
func NewStatus(code StatusCode, message string) Status {
	s := Status{
		code: code,
	}

	if message != "" {
		s.payload = &statusPayload{
			message: message,
		}
	}

	return s
}

// Wrap creates a non-OK status with an underlying cause.
//
// It panics if code is StatusCodeOK, an undefined status code,
// or cause is nil.
func Wrap(code StatusCode, message string, cause error) Status {
	if code == StatusCodeOK || StatusCodeToString(code) == "" {
		panic("status: Wrap requires a valid non-OK status code")
	}

	if cause == nil {
		panic("status: Wrap requires a non-nil cause")
	}

	s := NewStatus(code, message)
	s.ensurePayload().cause = cause
	return s
}

// Unwrap returns the underlying cause, if any.
func (s Status) Unwrap() error {
	if s.payload == nil {
		return nil
	}
	return s.payload.cause
}

// OK reports whether the status represents success.
func (s Status) Ok() bool {
	return s.code == StatusCodeOK
}

// Code returns the canonical status code.
func (s Status) Code() StatusCode {
	return s.code
}

// SubType returns the sub-status type.
func (s Status) SubType() SubStatusType {
	return s.subType
}

// SubCode returns the sub-status code.
func (s Status) SubCode() int32 {
	return s.subCode
}

// Message returns the status message.
func (s Status) Message() string {
	if s.payload == nil {
		return ""
	}

	return s.payload.message
}

// Error implements the error interface.
func (s Status) Error() string {
	return s.ToString(StatusToStringDefault)
}

// ToString returns the formatted status string.
func (s Status) ToString(mode StatusToStringMode) string {
	var b strings.Builder

	code := StatusCodeToString(s.code)
	if code == "" {
		code = "UNKNOWN"
	}

	_, _ = fmt.Fprintf(&b, "%s(%s:%d)", code, s.subType, s.subCode)

	if mode&StatusToStringWithPayload != 0 && s.payload != nil {
		if s.payload.message != "" {
			b.WriteString(": ")
			b.WriteString(s.payload.message)
		}
	}

	if mode&StatusToStringWithSourceLocation != 0 && s.payload != nil {
		for _, loc := range s.payload.sourceLocations {
			fmt.Fprintf(
				&b,
				"\n  at %s (%s:%d)",
				loc.Function,
				loc.File,
				loc.Line,
			)
		}
	}

	return b.String()
}

// AddSourceLocation adds the caller's source location to the status.
func (s *Status) AddSourceLocation(skip int) {
	if s == nil || s.Ok() {
		return
	}

	loc := CallerSourceLocation(skip + 1)
	if loc.File == "" {
		return
	}

	payload := s.ensurePayload()
	payload.sourceLocations = append(payload.sourceLocations, loc)
}

// WithSourceLocation adds the caller's source location and returns the status.
func (s *Status) WithSourceLocation(skip int) *Status {
	if s == nil {
		return nil
	}

	s.AddSourceLocation(skip + 1)
	return s
}

// SourceLocations returns a copy of the recorded source locations.
func (s Status) SourceLocations() []SourceLocation {
	if s.payload == nil {
		return nil
	}

	return append([]SourceLocation(nil), s.payload.sourceLocations...)
}

// OkStatus returns an OK status.
func OkStatus() Status {
	return Status{}
}

// CancelledErrorf returns a CANCELLED status.
func CancelledErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeCancelled, fmt.Sprintf(format, args...))
}

// UnknownErrorf returns an UNKNOWN status.
func UnknownErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeUnknown, fmt.Sprintf(format, args...))
}

// InvalidArgumentErrorf returns an INVALID_ARGUMENT status.
func InvalidArgumentErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeInvalidArgument, fmt.Sprintf(format, args...))
}

// DeadlineExceededErrorf returns a DEADLINE_EXCEEDED status.
func DeadlineExceededErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeDeadlineExceeded, fmt.Sprintf(format, args...))
}

// NotFoundErrorf returns a NOT_FOUND status.
func NotFoundErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeNotFound, fmt.Sprintf(format, args...))
}

// AlreadyExistsErrorf returns an ALREADY_EXISTS status.
func AlreadyExistsErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeAlreadyExists, fmt.Sprintf(format, args...))
}

// PermissionDeniedErrorf returns a PERMISSION_DENIED status.
func PermissionDeniedErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodePermissionDenied, fmt.Sprintf(format, args...))
}

// ResourceExhaustedErrorf returns a RESOURCE_EXHAUSTED status.
func ResourceExhaustedErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeResourceExhausted, fmt.Sprintf(format, args...))
}

// FailedPreconditionErrorf returns a FAILED_PRECONDITION status.
func FailedPreconditionErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeFailedPrecondition, fmt.Sprintf(format, args...))
}

// AbortedErrorf returns an ABORTED status.
func AbortedErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeAborted, fmt.Sprintf(format, args...))
}

// OutOfRangeErrorf returns an OUT_OF_RANGE status.
func OutOfRangeErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeOutOfRange, fmt.Sprintf(format, args...))
}

// UnimplementedErrorf returns an UNIMPLEMENTED status.
func UnimplementedErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeUnimplemented, fmt.Sprintf(format, args...))
}

// InternalErrorf returns an INTERNAL status.
func InternalErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeInternal, fmt.Sprintf(format, args...))
}

// UnavailableErrorf returns an UNAVAILABLE status.
func UnavailableErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeUnavailable, fmt.Sprintf(format, args...))
}

// DataLossErrorf returns a DATA_LOSS status.
func DataLossErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeDataLoss, fmt.Sprintf(format, args...))
}

// UnauthenticatedErrorf returns an UNAUTHENTICATED status.
func UnauthenticatedErrorf(format string, args ...any) Status {
	return NewStatus(StatusCodeUnauthenticated, fmt.Sprintf(format, args...))
}

// CancelledWrap creates a Cancelled status wrapping cause.
func CancelledWrap(message string, cause error) Status {
	return Wrap(StatusCodeCancelled, message, cause)
}

// UnknownWrap creates a Unknown status wrapping cause.
func UnknownWrap(message string, cause error) Status {
	return Wrap(StatusCodeUnknown, message, cause)
}

// InvalidArgumentWrap creates a InvalidArgument status wrapping cause.
func InvalidArgumentWrap(message string, cause error) Status {
	return Wrap(StatusCodeInvalidArgument, message, cause)
}

// DeadlineExceededWrap creates a DeadlineExceeded status wrapping cause.
func DeadlineExceededWrap(message string, cause error) Status {
	return Wrap(StatusCodeDeadlineExceeded, message, cause)
}

// NotFoundWrap creates a NotFound status wrapping cause.
func NotFoundWrap(message string, cause error) Status {
	return Wrap(StatusCodeNotFound, message, cause)
}

// AlreadyExistsWrap creates a AlreadyExists status wrapping cause.
func AlreadyExistsWrap(message string, cause error) Status {
	return Wrap(StatusCodeAlreadyExists, message, cause)
}

// PermissionDeniedWrap creates a PermissionDenied status wrapping cause.
func PermissionDeniedWrap(message string, cause error) Status {
	return Wrap(StatusCodePermissionDenied, message, cause)
}

// ResourceExhaustedWrap creates a ResourceExhausted status wrapping cause.
func ResourceExhaustedWrap(message string, cause error) Status {
	return Wrap(StatusCodeResourceExhausted, message, cause)
}

// FailedPreconditionWrap creates a FailedPrecondition status wrapping cause.
func FailedPreconditionWrap(message string, cause error) Status {
	return Wrap(StatusCodeFailedPrecondition, message, cause)
}

// AbortedWrap creates a Aborted status wrapping cause.
func AbortedWrap(message string, cause error) Status {
	return Wrap(StatusCodeAborted, message, cause)
}

// OutOfRangeWrap creates a OutOfRange status wrapping cause.
func OutOfRangeWrap(message string, cause error) Status {
	return Wrap(StatusCodeOutOfRange, message, cause)
}

// UnimplementedWrap creates a Unimplemented status wrapping cause.
func UnimplementedWrap(message string, cause error) Status {
	return Wrap(StatusCodeUnimplemented, message, cause)
}

// InternalWrap creates a Internal status wrapping cause.
func InternalWrap(message string, cause error) Status {
	return Wrap(StatusCodeInternal, message, cause)
}

// UnavailableWrap creates a Unavailable status wrapping cause.
func UnavailableWrap(message string, cause error) Status {
	return Wrap(StatusCodeUnavailable, message, cause)
}

// DataLossWrap creates a DataLoss status wrapping cause.
func DataLossWrap(message string, cause error) Status {
	return Wrap(StatusCodeDataLoss, message, cause)
}

// UnauthenticatedWrap creates a Unauthenticated status wrapping cause.
func UnauthenticatedWrap(message string, cause error) Status {
	return Wrap(StatusCodeUnauthenticated, message, cause)
}

// ensurePayload returns an independently owned payload.
// Existing payload data is deep-copied before modification.
func (s *Status) ensurePayload() *statusPayload {
	if s.payload == nil {
		s.payload = &statusPayload{}
	} else {
		s.payload = s.payload.clone()
	}

	return s.payload
}

// IsCancelledError reports whether the status is CANCELLED.
func (s Status) IsCancelledError() bool {
	return s.code == StatusCodeCancelled
}

// IsUnknownError reports whether the status is UNKNOWN.
func (s Status) IsUnknownError() bool {
	return s.code == StatusCodeUnknown
}

// IsInvalidArgumentError reports whether the status is INVALID_ARGUMENT.
func (s Status) IsInvalidArgumentError() bool {
	return s.code == StatusCodeInvalidArgument
}

// IsDeadlineExceededError reports whether the status is DEADLINE_EXCEEDED.
func (s Status) IsDeadlineExceededError() bool {
	return s.code == StatusCodeDeadlineExceeded
}

// IsNotFoundError reports whether the status is NOT_FOUND.
func (s Status) IsNotFoundError() bool {
	return s.code == StatusCodeNotFound
}

// IsAlreadyExistsError reports whether the status is ALREADY_EXISTS.
func (s Status) IsAlreadyExistsError() bool {
	return s.code == StatusCodeAlreadyExists
}

// IsPermissionDeniedError reports whether the status is PERMISSION_DENIED.
func (s Status) IsPermissionDeniedError() bool {
	return s.code == StatusCodePermissionDenied
}

// IsResourceExhaustedError reports whether the status is RESOURCE_EXHAUSTED.
func (s Status) IsResourceExhaustedError() bool {
	return s.code == StatusCodeResourceExhausted
}

// IsFailedPreconditionError reports whether the status is FAILED_PRECONDITION.
func (s Status) IsFailedPreconditionError() bool {
	return s.code == StatusCodeFailedPrecondition
}

// IsAbortedError reports whether the status is ABORTED.
func (s Status) IsAbortedError() bool {
	return s.code == StatusCodeAborted
}

// IsOutOfRangeError reports whether the status is OUT_OF_RANGE.
func (s Status) IsOutOfRangeError() bool {
	return s.code == StatusCodeOutOfRange
}

// IsUnimplementedError reports whether the status is UNIMPLEMENTED.
func (s Status) IsUnimplementedError() bool {
	return s.code == StatusCodeUnimplemented
}

// IsInternalError reports whether the status is INTERNAL.
func (s Status) IsInternalError() bool {
	return s.code == StatusCodeInternal
}

// IsUnavailableError reports whether the status is UNAVAILABLE.
func (s Status) IsUnavailableError() bool {
	return s.code == StatusCodeUnavailable
}

// IsDataLossError reports whether the status is DATA_LOSS.
func (s Status) IsDataLossError() bool {
	return s.code == StatusCodeDataLoss
}

// IsUnauthenticatedError reports whether the status is UNAUTHENTICATED.
func (s Status) IsUnauthenticatedError() bool {
	return s.code == StatusCodeUnauthenticated
}

// IsError reports whether the status represents an error.
func (s Status) IsError() bool {
	return s.code != StatusCodeOK
}
