# Status

`status` is a Go package in the Kumo Go Base Toolkit for structured error handling and multi-operation result aggregation.

It provides a value-oriented status model with canonical error codes, optional diagnostic information, and compatibility with Go's standard `error` interface.

## Features

- **Canonical status codes** aligned with `google.rpc.Code`.
- **Zero-value success** — a zero-value `Status` represents `OK`.
- **Go error compatibility** — `Status` implements `error` and `Unwrap`, preserving causes for `errors.Is` and `errors.As`.
- **Error inspection** — methods for checking individual status codes and whether a status represents an error.
- **Diagnostic information** — optional messages, sub-status codes, and source locations.
- **Flexible formatting** — control which diagnostic information is included in formatted output.
- **Multi-status aggregation** — collect and inspect results from multiple operations.
- **Value-oriented API** — status values can be returned directly without requiring pointers.

## Installation

```bash
go get github.com/kumo-go/status
```

## Status

### Creating a Status

Use `NewStatus` to create a status with a canonical code and an optional message.

Use `Wrap` when an operation has both a contextual status and an underlying
Go error. The code must be a defined, non-OK status code, and the cause
must be non-nil. Invalid arguments panic. The `*Wrap` factory functions
provide shortcuts for each canonical error code.

```go
package main

import (
    "fmt"

    "github.com/kumo-go/status"
)

func main() {
    st := status.NewStatus(
        status.StatusCodeNotFound,
        "resource not found",
    )

    fmt.Println(st.Error())
}
```

The package also provides predefined error constructors:

```go
st := status.NotFoundErrorf("resource %s not found", "user")
st := status.InvalidArgumentErrorf("invalid argument: %s", "name")
st := status.InternalErrorf("internal server error")
```

Available constructors:

- `CancelledErrorf`
- `UnknownErrorf`
- `InvalidArgumentErrorf`
- `DeadlineExceededErrorf`
- `NotFoundErrorf`
- `AlreadyExistsErrorf`
- `PermissionDeniedErrorf`
- `ResourceExhaustedErrorf`
- `FailedPreconditionErrorf`
- `AbortedErrorf`
- `OutOfRangeErrorf`
- `UnimplementedErrorf`
- `InternalErrorf`
- `UnavailableErrorf`
- `DataLossErrorf`
- `UnauthenticatedErrorf`

Use `OkStatus()` to explicitly create a successful status. The zero value is also a valid successful status.

```go
var st status.Status

if st.Ok() {
    // Operation succeeded.
}
```

### Inspecting a Status

A `Status` provides accessors for its canonical code and diagnostic information.

```go
st := status.NotFoundErrorf("user not found")

code := st.Code()
message := st.Message()
subType := st.SubType()
subCode := st.SubCode()
locations := st.SourceLocations()
```

| Method | Description |
| --- | --- |
| `Ok()` | Reports whether the status is successful. |
| `IsError()` | Reports whether the status represents an error. |
| `Code()` | Returns the canonical status code. |
| `Message()` | Returns the status message. |
| `SubType()` | Returns the sub-status type. |
| `SubCode()` | Returns the sub-status code. |
| `SourceLocations()` | Returns a copy of recorded source locations. |

### Checking Status Codes

Use the status-specific methods to check individual error codes.

```go
st := status.NotFoundErrorf("user not found")

if st.IsNotFoundError() {
    // Handle the not-found condition.
}

if st.IsError() {
    // Handle an unsuccessful status.
}
```

Available status inspection methods:

- `IsCancelledError()`
- `IsUnknownError()`
- `IsInvalidArgumentError()`
- `IsDeadlineExceededError()`
- `IsNotFoundError()`
- `IsAlreadyExistsError()`
- `IsPermissionDeniedError()`
- `IsResourceExhaustedError()`
- `IsFailedPreconditionError()`
- `IsAbortedError()`
- `IsOutOfRangeError()`
- `IsUnimplementedError()`
- `IsInternalError()`
- `IsUnavailableError()`
- `IsDataLossError()`
- `IsUnauthenticatedError()`

`IsError()` checks whether the canonical code is anything other than `StatusCodeOK`. The individual inspection methods check for an exact status code.

### Formatting

`Status` implements the standard `error` interface through `Error()`.

```go
st := status.NotFoundErrorf("user not found")

fmt.Println(st.Error())
fmt.Println(st.ToString(status.StatusToStringWithEverything))
```

`ToString` accepts a `StatusToStringMode` to control additional diagnostic information.

| Mode | Description |
| --- | --- |
| `StatusToStringNoExtraData` | Excludes additional information. |
| `StatusToStringWithPayload` | Includes payload information. |
| `StatusToStringWithSourceLocation` | Includes source locations. |
| `StatusToStringWithEverything` | Includes all additional information. |
| `StatusToStringDefault` | Uses the default formatting mode. |

The default mode includes payload information.

### Source Locations

Source locations can be attached to a non-OK status to help identify where an error originated.

```go
st := status.NotFoundErrorf("user not found")
st.AddSourceLocation(0)
```

Alternatively, use `WithSourceLocation`:

```go
st := status.NotFoundErrorf("user not found").WithSourceLocation(0)
```

Retrieve recorded locations with:

```go
locations := st.SourceLocations()
```

`CallerSourceLocation` is also available for capturing a caller's source location directly.

## MultiStatus

`MultiStatus` aggregates multiple `Status` values into a single result.

It is useful when an operation consists of multiple independent tasks and the caller needs to inspect their individual results.

### Creating and Combining

```go
ms := status.NewMultiStatus()

ms.Append(status.OkStatus())
ms.Append(status.NotFoundErrorf("user not found"))
ms.Append(status.InvalidArgumentErrorf("invalid input"))
```

Statuses can also be combined or appended in batches.

```go
ms.Combine(other)
ms.AppendAll(statuses)
```

### Inspecting Results

```go
if !ms.Ok() {
    fmt.Println(ms.Error())
}

first := ms.FirstError()
indices := ms.ErrorIndices()
```

Use indexed access or iteration to inspect individual results.

```go
for i := 0; i < ms.Len(); i++ {
    st := ms.Get(i)
    if !st.Ok() {
        fmt.Printf("operation %d failed: %s\n", i, st.Error())
    }
}
```

`Range` iterates over all statuses, while `RangeErrors` iterates only over failed statuses.

### Go Error Compatibility

`MultiStatus` supports standard Go error inspection through `Unwrap() []error` and provides `Err()` for obtaining an error result.

```go
if err := ms.Err(); err != nil {
    // Handle aggregated errors.
}
```

### MultiStatus API

| Method | Description |
| --- | --- |
| `NewMultiStatus()` | Creates an empty aggregation. |
| `Combine()` | Combines another `MultiStatus`. |
| `Append()` | Appends one status. |
| `AppendAll()` | Appends multiple statuses. |
| `AppendInto()` | Appends the aggregation into another aggregation. |
| `Ok()` | Reports whether all statuses are successful. |
| `Len()` | Returns the number of statuses. |
| `FirstError()` | Returns the first failed status. |
| `ErrorIndices()` | Returns indices of failed statuses. |
| `Get()` | Retrieves a status by index. |
| `Statuses()` | Returns the aggregated statuses. |
| `Range()` | Iterates over all statuses. |
| `RangeErrors()` | Iterates over failed statuses. |
| `Update()` | Updates a status at an index. |
| `ToString()` | Returns the formatted aggregation. |
| `Error()` | Implements the Go `error` interface. |
| `Unwrap()` | Exposes underlying errors for standard error inspection. |
| `Err()` | Returns an error result when the aggregation contains failures. |

## License

This project is licensed under the [Apache License 2.0](http://www.apache.org/licenses/LICENSE-2.0).