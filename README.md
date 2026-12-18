# Status

**Status** is a Go package in the Kumo Go Base Toolkit that provides structured status values and multi-status aggregation for consistent error handling.

It is designed for applications and libraries that need more than plain error strings: explicit status codes, sub-status information, optional diagnostic data, source locations, and structured handling of multiple operation results.

## Features

- **Structured status values** — represent success and failure with status codes, sub-types, and sub-codes.
- **Go error compatibility** — `Status` implements the standard `error` interface.
- **Optional diagnostic data** — attach payload data, messages, and source locations.
- **Multi-status aggregation** — collect results from multiple operations without losing successful entries.
- **Indexed result access** — retrieve, update, and iterate over individual results.
- **Standard error inspection** — expose aggregated failures through Go's `errors` package.
- **Value-oriented API** — use status values without requiring callers to manage status object lifetimes.

## Installation

```bash
go get github.com/kumo-go/status
```

## Usage

### Creating a Status

A zero-value `Status` represents success. You can also create an explicit successful status with `OkStatus()`.

```go
package main

import (
	"fmt"

	"github.com/kumo-go/status"
)

func main() {
	ok := status.OkStatus()
	err := status.InternalErrorf("operation failed")

	fmt.Println(ok.Ok())  // true
	fmt.Println(err.Ok()) // false

	fmt.Println(err.Error())
}
```

### Working with Status Information

A `Status` provides access to its status code, sub-type, sub-code, and message.

```go
s := status.InternalErrorf("database operation failed")

fmt.Println(s.Code())
fmt.Println(s.SubType())
fmt.Println(s.SubCode())
fmt.Println(s.Message())
```

`ToString` supports different output modes for controlling diagnostic information:

- `StatusToStringNoExtraData`
- `StatusToStringWithPayload`
- `StatusToStringWithSourceLocation`
- `StatusToStringWithEverything`
- `StatusToStringDefault`

### Aggregating Multiple Results

`MultiStatus` collects the results of multiple operations, including both successful and failed statuses.

Successful entries are preserved. This is useful for batch processing where each result corresponds to a specific input or operation.

```go
results := status.NewMultiStatus(
	status.OkStatus(),
	status.InternalErrorf("first operation failed"),
	status.OkStatus(),
	status.NotFoundErrorf("resource not found"),
)

if !results.Ok() {
	fmt.Println(results.Error())
	fmt.Println(results.ErrorIndices())
}
```

### Updating Results

Use `Update` to replace an existing result at a fixed index. This is useful when retrying individual operations without changing the result positions.

```go
results.Update(1, status.OkStatus())

if results.Ok() {
	fmt.Println("all operations succeeded")
}
```

### Iterating Over Results

Iterate over every result:

```go
results.Range(func(index int, s status.Status) bool {
	fmt.Printf("[%d] %s\n", index, s.ToString(status.StatusToStringDefault))
	return true
})
```

Or iterate only over failed results:

```go
results.RangeErrors(func(index int, s status.Status) bool {
	fmt.Printf("[%d] %s\n", index, s.Error())
	return true
})
```

### Integrating with Go Errors

`MultiStatus.Err()` returns `nil` when all results are successful. Otherwise, it returns the aggregated error.

```go
if err := results.Err(); err != nil {
	return err
}
```

`MultiStatus` also implements `Unwrap() []error`, allowing standard error inspection with `errors.Is` and `errors.As`.

## MultiStatus API

| Method | Description |
| --- | --- |
| `NewMultiStatus` | Create an aggregate from statuses |
| `Combine` | Combine multiple statuses |
| `Append` | Append one status |
| `AppendAll` | Append multiple statuses |
| `AppendInto` | Append a status to a destination |
| `Ok` | Report whether all statuses succeeded |
| `Len` | Return the total number of statuses |
| `FirstError` | Return the first failed status and its index |
| `ErrorIndices` | Return the indices of all failed statuses |
| `Get` | Retrieve a status by index |
| `Statuses` | Return a copy of all statuses |
| `Range` | Iterate over all statuses |
| `RangeErrors` | Iterate over failed statuses |
| `Update` | Replace a status at a fixed index |
| `ToString` | Format all statuses |
| `Error` | Implement the Go error interface |
| `Unwrap` | Expose failed statuses as errors |
| `Err` | Return `nil` for an all-success result |

## License

Copyright (C) 2026 Kumo inc. and its affiliates.

Licensed under the [Apache License, Version 2.0](https://www.apache.org/licenses/LICENSE-2.0).

See the [LICENSE](LICENSE) file for details.
