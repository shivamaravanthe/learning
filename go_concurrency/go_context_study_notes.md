# Go Context (`context.Context`) - Notes

## What is Context?

`context.Context` is Go's standard mechanism for propagating:

```text
Cancellation
Timeouts
Deadlines
Request-scoped values
```

across API boundaries and goroutines.

---

# Why Context Exists

Consider an HTTP request:

```text
HTTP Request
    |
    +--> Service
           |
           +--> Database Call
           |
           +--> External API Call
           |
           +--> Goroutines
```

If the client disconnects:

```text
Request Cancelled
```

You don't want:

```text
Database query still running
External API call still running
Background goroutines still running
```

Context allows cancellation to propagate through the entire call chain.

---

# Context Tree

Contexts form a hierarchy.

```text
Background()
      |
      +-- Request Context
              |
              +-- DB Context
              |
              +-- API Context
```

Cancellation propagates downward:

```text
Parent Cancelled
       ↓
All Children Cancelled
```

---

# Root Contexts

## context.Background()

Used as the root context.

```go
ctx := context.Background()
```

Characteristics:

- Never cancelled
- No deadline
- No values

---

## context.TODO()

Placeholder context.

```go
ctx := context.TODO()
```

Used when context handling has not been implemented yet.

---

# Context Interface

Simplified:

```go
type Context interface {
    Deadline() (time.Time, bool)

    Done() <-chan struct{}

    Err() error

    Value(key any) any
}
```

---

# Done()

Returns a channel that closes when the context is cancelled.

```go
<-ctx.Done()
```

Unblocks when:

```text
Cancelled
Timeout reached
Deadline exceeded
```

---

# Err()

Returns the reason for cancellation.

```go
ctx.Err()
```

Possible values:

```text
context.Canceled
context.DeadlineExceeded
```

---

# Cancellation

Create a cancellable context:

```go
ctx, cancel := context.WithCancel(
    context.Background(),
)
defer cancel()
```

---

## Example

```go
go func() {
    <-ctx.Done()
    fmt.Println("Stopping")
}()

cancel()
```

Output:

```text
Stopping
```

---

# Timeout

Automatically cancels after a duration.

```go
ctx, cancel := context.WithTimeout(
    context.Background(),
    5*time.Second,
)
defer cancel()
```

After:

```text
5 seconds
```

the context is automatically cancelled.

---

# Deadline

Cancels at a specific time.

```go
ctx, cancel := context.WithDeadline(
    context.Background(),
    deadline,
)
defer cancel()
```

Example:

```text
Cancel at 10:30 AM
```

---

# Common Pattern

```go
func fetch(ctx context.Context) error {

    select {

    case <-time.After(10 * time.Second):
        return nil

    case <-ctx.Done():
        return ctx.Err()
    }
}
```

---

# Request Cancellation Flow

```text
Client Disconnects
        ↓
ctx.Done() closes
        ↓
Functions stop
        ↓
Resources released
```

---

# Context Propagation

Pass the same context down the call chain.

```go
func Service(ctx context.Context) {

    DB(ctx)

    API(ctx)
}
```

Flow:

```text
Request
   ↓
Service
   ↓
DB
API
```

Every layer receives cancellation signals.

---

# Request-Scoped Values

Attach metadata to a context.

```go
ctx = context.WithValue(
    ctx,
    "requestID",
    "123",
)
```

Retrieve:

```go
id := ctx.Value("requestID")
```

---

# Appropriate Use Cases

Good:

```text
Request ID
Correlation ID
Trace ID
User Metadata
```

Bad:

```text
Database Connections
Business Objects
Large Structs
Application State
```

Context is not a general-purpose data container.

---

# Internal Implementation

Conceptually:

```go
type cancelCtx struct {
    parent Context

    done chan struct{}

    children map[*cancelCtx]struct{}

    err error
}
```

---

# How Cancellation Works

```text
cancel()
     ↓
Close done channel
     ↓
Notify children
     ↓
Notify grandchildren
```

Cancellation propagates through the context tree.

---

# Done Channel Internals

Before cancellation:

```text
done channel open
```

After cancellation:

```text
close(done)
```

All waiting goroutines wake up.

```go
<-ctx.Done()
```

returns immediately.

---

# Context and Goroutines

Common pattern:

```go
go worker(ctx)
```

Worker:

```go
func worker(ctx context.Context) {

    for {

        select {

        case <-ctx.Done():
            return

        default:
            doWork()
        }
    }
}
```

---

# Goroutine Leak

Bad:

```go
go func() {

    for {
        work()
    }

}()
```

Problem:

```text
No stop mechanism
May run forever
```

---

# Preventing Goroutine Leaks

Good:

```go
go func() {

    for {

        select {

        case <-ctx.Done():
            return

        default:
            work()
        }
    }

}()
```

Worker exits when context is cancelled.

---

# Context and HTTP

Incoming HTTP requests already include a context.

```go
func handler(
    w http.ResponseWriter,
    r *http.Request,
) {

    ctx := r.Context()

    process(ctx)
}
```

If the client disconnects:

```text
Request context automatically cancelled
```

---

# Common Mistakes

## Forgetting cancel()

Bad:

```go
ctx, cancel := context.WithTimeout(...)
```

Missing:

```go
defer cancel()
```

Can leak timers and resources.

---

## Storing Context in Structs

Bad:

```go
type Service struct {
    ctx context.Context
}
```

Preferred:

```go
func (s *Service) Run(
    ctx context.Context,
)
```

Pass context explicitly.

---

## Passing nil Context

Bad:

```go
Run(nil)
```

Use:

```go
context.Background()
```

instead.

---

# Context Variants

| Function | Purpose |
|-----------|----------|
| `context.Background()` | Root context |
| `context.TODO()` | Placeholder context |
| `context.WithCancel()` | Manual cancellation |
| `context.WithTimeout()` | Cancel after duration |
| `context.WithDeadline()` | Cancel at specific time |
| `context.WithValue()` | Attach metadata |

---

# Interview Questions

## What is Context used for?

```text
Cancellation
Timeouts
Deadlines
Request-scoped values
```

---

## What does Done() return?

```go
<-chan struct{}
```

Closed when context is cancelled.

---

## What happens when a parent context is cancelled?

```text
All child contexts are cancelled.
```

---

## Why should cancel() usually be called?

To release timers and internal resources.

---

## Why is Context important?

```text
Prevents goroutine leaks
Supports request cancellation
Enforces timeouts
Propagates metadata
```

---

# Interview Summary

`context.Context` is Go's standard mechanism for propagating cancellation, timeouts, deadlines, and request-scoped values across API boundaries. Contexts form a parent-child tree where cancellation automatically propagates downward. Internally, cancellation works by closing a `Done()` channel that all waiting goroutines observe. Context is heavily used in HTTP servers, database operations, distributed systems, and long-running goroutines to prevent resource leaks and support graceful cancellation.