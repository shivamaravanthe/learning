# Goroutines - Quick Notes

## What is a Goroutine?

A goroutine is Go's lightweight unit of concurrent execution.

- Managed by the Go runtime.
- Much lighter than OS threads.
- Thousands or even millions of goroutines can run in a program.

Example:

```go
func sayHello() {
    fmt.Println("Hello")
}

func main() {
    go sayHello()
    time.Sleep(time.Second)
}
```

The `go` keyword starts a new goroutine.

---

# 1. Concurrency vs Parallelism

## Concurrency

Multiple tasks are in progress at the same time.

Example:
- One CPU core switches between multiple goroutines.

## Parallelism

Multiple tasks execute simultaneously.

Example:
- Multiple CPU cores execute goroutines at the same time.

### Key Point

- Goroutines provide concurrency.
- Go scheduler enables parallelism when multiple CPU cores are available.

---

# 2. M:N Scheduling

Traditional Threading:

```text
1 User Thread -> 1 OS Thread
```

Go Scheduler:

```text
Many Goroutines (G)
        ↓
   Scheduler
        ↓
 Few OS Threads (M)
```

### Benefits

- Lower memory usage.
- Faster context switching.
- Better scalability.

---

# 3. GMP Scheduler Model

Go scheduler consists of:

## G - Goroutine

Represents a goroutine.

Contains:
- Stack
- Program counter
- State information

---

## M - Machine

Represents an OS thread.

Responsibilities:
- Executes goroutines.

---

## P - Processor

Logical processor.

Contains:
- Local run queue
- Scheduler state

### Relationship

```text
G -> runs on M
M requires a P
```

Interview Statement:

> A goroutine executes on an M (OS thread), and an M needs a P to execute Go code.

---

# 4. Work Stealing

Suppose:

```text
P1 Queue: [G1 G2 G3 G4]
P2 Queue: []
```

P2 can steal work from P1.

Benefits:

- Better CPU utilization.
- Automatic load balancing.
- Reduced idle processors.

---

# 5. Goroutine Stack

## OS Thread Stack

```text
~1 MB or larger
```

## Goroutine Stack

```text
Starts very small (few KB)
Grows and shrinks dynamically
```

### Benefits

- Low memory consumption.
- Millions of goroutines become feasible.

---

# 6. Blocking Operations

Example:

```go
data, err := conn.Read(buf)
```

A goroutine may block while waiting for:

- Network I/O
- File I/O
- Channel operations
- Sleep

### Runtime Behavior

Instead of blocking the entire processor:

1. Goroutine is parked.
2. Scheduler runs another goroutine.

This helps achieve high concurrency.

---

# 7. Communication Using Channels

Go encourages communication through channels instead of shared memory.

Example:

```go
ch := make(chan int)

go func() {
    ch <- 42
}()

value := <-ch
```

### Advantages

- Communication
- Synchronization
- Reduced race conditions

Go Philosophy:

> Don't communicate by sharing memory; share memory by communicating.

---

# 8. Synchronization Primitives

Common synchronization tools:

```go
sync.Mutex
sync.RWMutex
sync.WaitGroup
sync.Once
sync.Cond
```

Example:

```go
var wg sync.WaitGroup

wg.Add(1)

go func() {
    defer wg.Done()
    fmt.Println("working")
}()

wg.Wait()
```

### Purpose

- Coordinate goroutines.
- Prevent race conditions.
- Wait for goroutines to finish.

---

# Goroutine Lifecycle

```text
Created
   ↓
Runnable
   ↓
Running
   ↓
Blocked (optional)
   ↓
Runnable
   ↓
Finished
```

### Common Blocked States

- Waiting on channel
- Waiting on mutex
- Network I/O
- File I/O
- Sleeping

---

# Why Goroutines Are Efficient

1. Small initial stack.
2. Dynamic stack growth.
3. User-space scheduling.
4. Work-stealing scheduler.
5. Reuse of OS threads.
6. Efficient context switching.

---

# Interview Summary

A goroutine is a lightweight concurrent execution unit managed by the Go runtime. The Go scheduler uses the GMP model:

- G = Goroutine
- M = OS Thread (Machine)
- P = Logical Processor

Many goroutines are multiplexed onto a smaller number of OS threads, enabling efficient concurrency and scalability.

---

# Go GMP Scheduler Internals

## Overview

The Go scheduler is responsible for efficiently executing goroutines.

It uses the **GMP Model**:

- G = Goroutine
- M = Machine (OS Thread)
- P = Processor (Logical Processor)

Goal:

- Run millions of goroutines using a small number of OS threads.
- Maximize CPU utilization.
- Minimize context-switch overhead.

---

# High-Level Architecture

```text
        Goroutines (G)
               |
               v
      +----------------+
      | Go Scheduler   |
      +----------------+
               |
       +-------+-------+
       |               |
       v               v
     P1               P2
     |                |
     v                v
     M1               M2
     |                |
     v                v
   CPU Core 1      CPU Core 2
```

---

# G - Goroutine

Represents a lightweight execution unit.

Contains:

- Stack
- Program Counter (PC)
- Scheduling state
- Function metadata

States:

```text
Runnable
Running
Waiting
Dead
```

---

# M - Machine

Represents an OS thread.

Responsibilities:

- Executes goroutines.
- Performs system calls.
- Interacts with operating system scheduler.

Important:

```text
M cannot execute Go code without a P.
```

---

# P - Processor

Logical processor.

Acts as a scheduling context.

Contains:

- Local run queue
- Scheduler state
- Memory allocator cache

Important:

```text
Number of Ps = GOMAXPROCS
```

Example:

```go
runtime.GOMAXPROCS(4)
```

Creates:

```text
4 Processors (P)
```

allowing up to 4 goroutines to execute simultaneously.

---

# Why P Exists

Without P:

```text
G ↔ M
```

Every scheduling decision would require global locks.

With P:

```text
G ↔ P ↔ M
```

Benefits:

- Reduced contention.
- Better scalability.
- Faster scheduling decisions.

---

# Local Run Queue

Each P maintains its own queue.

Example:

```text
P1:
[G1 G2 G3]

P2:
[G4 G5]
```

Benefits:

- Lock-free in most cases.
- Faster scheduling.
- Better CPU cache locality.

---

# Global Run Queue

When local queues become full:

```text
P1 Local Queue Full
        ↓
Extra Goroutines
        ↓
Global Queue
```

Other processors can fetch work from the global queue.

---

# Scheduling Flow

Step 1:

```text
Goroutine created
```

Step 2:

```text
Placed in P's local queue
```

Step 3:

```text
M picks next G from P
```

Step 4:

```text
G executes
```

Step 5:

```text
G completes or blocks
```

---

# Goroutine Creation

```go
go processData()
```

Runtime:

```text
Create G
      ↓
Add G to local run queue
      ↓
Scheduler eventually executes it
```

Creation cost is very small.

---

# Work Stealing

Problem:

```text
P1 Queue:
[G1 G2 G3 G4 G5]

P2 Queue:
[]
```

Solution:

```text
P2 steals half the work from P1
```

Result:

```text
P1:
[G1 G2]

P2:
[G3 G4 G5]
```

Benefits:

- Load balancing.
- Better CPU utilization.

---

# System Calls

Example:

```go
data, err := conn.Read(buf)
```

The goroutine may block.

Without special handling:

```text
OS Thread blocked
CPU wasted
```

Go Scheduler:

```text
G blocks
     ↓
M released
     ↓
Another M executes runnable goroutines
```

This keeps CPUs busy.

---

# Network Poller

Used for:

- Sockets
- HTTP Servers
- TCP Connections
- gRPC

Instead of:

```text
1 Thread per Connection
```

Go uses:

```text
epoll (Linux)
kqueue (macOS/BSD)
IOCP (Windows)
```

Flow:

```text
Connection waits for data
          ↓
Goroutine parked
          ↓
Thread reused
          ↓
Data arrives
          ↓
Goroutine becomes runnable
```

This is one reason Go handles massive concurrency efficiently.

---

# Preemption

Problem:

```go
for {
    // infinite CPU work
}
```

Older Go versions:

```text
Scheduler could be starved.
```

Modern Go:

```text
Asynchronous Preemption
```

Scheduler can interrupt long-running goroutines.

Benefits:

- Fair scheduling.
- Better responsiveness.
- Prevents CPU monopolization.

---

# Scheduler Tick

Periodically the scheduler checks:

```text
Should another goroutine run?
```

Current goroutine may be:

- Continued
- Yielded
- Preempted

This improves fairness.

---

# Parking and Unparking

When a goroutine waits:

```go
<-ch
```

Scheduler:

```text
Park G
```

When data arrives:

```text
Unpark G
```

and place it back in a run queue.

---

# Context Switching

OS Thread Switch:

```text
Expensive
```

Requires:

- Kernel involvement
- Register saves
- Memory mappings

Goroutine Switch:

```text
Cheap
```

Managed entirely by Go runtime.

Benefits:

- Faster execution.
- Lower overhead.

---

# Scheduler Example

Assume:

```text
GOMAXPROCS = 2
```

Runtime:

```text
P1 ---- M1 ---- CPU1
P2 ---- M2 ---- CPU2
```

Queues:

```text
P1:
[G1 G2 G3]

P2:
[G4 G5]
```

Execution:

```text
CPU1 executes G1
CPU2 executes G4
```

If G1 blocks:

```text
G1 parked
M1 picks G2
```

No CPU sits idle.

---

# Key Optimizations

## 1. Local Run Queues

Reduce lock contention.

---

## 2. Work Stealing

Balance workload automatically.

---

## 3. Dynamic Stack Growth

Millions of goroutines become feasible.

---

## 4. Network Poller

Efficient I/O handling.

---

## 5. Asynchronous Preemption

Prevents scheduler starvation.

---

## 6. M:N Scheduling

Many goroutines share fewer OS threads.

---

# Interview Questions

### Why does Go need P?

- Reduces scheduler contention.
- Maintains local run queues.
- Provides scheduling context.

---

### Can an M execute without a P?

No.

```text
M requires a P to execute Go code.
```

---

### What happens when a goroutine blocks on I/O?

```text
G is parked
M becomes available
Another G runs
```

---

### What is work stealing?

Idle processors steal goroutines from busy processors.

---

### What determines the number of Ps?

```go
runtime.GOMAXPROCS(n)
```

Default:

```text
Number of CPU cores
```

---

# One-Line Interview Summary

The Go scheduler uses an M:N scheduling model where many goroutines (G) are multiplexed onto a smaller number of OS threads (M) through logical processors (P). Each P maintains a local run queue, supports work stealing, integrates with the network poller, and enables efficient execution of millions of goroutines with minimal overhead.