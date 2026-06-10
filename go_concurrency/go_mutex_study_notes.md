# Go Mutex Internals and Concepts

# Purpose of Mutex

A mutex (Mutual Exclusion Lock) ensures that only one goroutine can access a critical section at a time.

Without a mutex:

```go
var counter int

go func() {
    counter++
}()

go func() {
    counter++
}()
```

Possible result:

```text
Expected: 2
Actual: 1
```

Reason:

```text
Race Condition
```

---

# What Problem Does Mutex Solve?

Mutex protects:

```text
Shared Memory
Shared State
Shared Resources
```

Example:

```go
balance += 100
```

Only one goroutine should modify the balance at a time.

---

# Simplified Mutex Structure

Conceptually:

```go
type Mutex struct {
    state int32
    sema  uint32
}
```

---

# state Field

Stores internal mutex state.

Tracks:

- Locked state
- Number of waiters
- Wakeup state
- Starvation mode

Conceptually:

```text
+------------------------+
| locked | starving | ...|
+------------------------+
```

---

# sema Field

Internal runtime semaphore.

Used for:

```text
Parking goroutines
Waking goroutines
```

When lock is unavailable:

```text
Park goroutine
```

When lock becomes available:

```text
Wake goroutine
```

---

# Lock Acquisition

```go
mu.Lock()
```

Two paths exist:

```text
Fast Path
Slow Path
```

---

# Fast Path

Mutex is free.

Runtime performs atomic CAS operation:

```text
state = 0
       ↓
state = locked
```

Success:

```text
Goroutine enters critical section
```

Characteristics:

- No scheduler involvement
- No context switch
- Very fast

---

# Slow Path

Mutex already locked.

Example:

```text
G1 owns mutex

G2 calls Lock()
```

Result:

```text
G2 cannot proceed
```

Runtime eventually:

```text
Parks G2
```

Wait queue:

```text
Mutex
 |
 +-- G2
 +-- G3
 +-- G4
```

Scheduler runs another goroutine.

---

# Unlock

```go
mu.Unlock()
```

Runtime:

```text
Clear locked bit
```

If waiters exist:

```text
Wake one waiting goroutine
```

Example:

```text
G2 awakened
```

G2 attempts to acquire lock.

---

# Active Spinning

Before parking a goroutine:

```text
Try lock
Try lock
Try lock
```

Purpose:

```text
Avoid expensive park/wakeup cycle
```

Useful when:

```text
Lock likely released soon
```

---

# Mutex Lifecycle

```text
Unlocked
    ↓
Locked
    ↓
Contended
    ↓
Starving (optional)
```

---

# Normal Mode

Default mode.

Example:

```text
G2 waiting

G3 arrives
```

When mutex released:

```text
Any goroutine may acquire lock
```

Possible:

```text
G3 acquires lock before G2
```

Benefits:

```text
Higher throughput
```

---

# Starvation Mode

Problem:

```text
G2 waits too long
```

Go detects excessive waiting.

Runtime enters:

```text
Starvation Mode
```

Now ownership is handed directly:

```text
G1 unlocks
     ↓
G2 receives lock
```

Benefits:

```text
Fairness
```

---

# Internal Lock Flow

```text
Lock()

Mutex free?
      |
     Yes
      |
Acquire lock
      |
Critical Section
      |
Unlock()

----------------------

Mutex busy?
      |
     Yes
      |
Spin briefly
      |
Still busy?
      |
Park goroutine
      |
Wait
      |
Wake up
      |
Acquire lock
```

---

# Compare-And-Swap (CAS)

Mutex fast path relies on atomic CPU instructions.

Conceptually:

```text
If state == 0
    state = 1
```

Atomically.

Benefits:

```text
No race conditions
Very fast lock acquisition
```

---

# Memory Ordering

Mutex provides memory visibility guarantees.

Example:

```go
var x int

// Goroutine 1
mu.Lock()
x = 10
mu.Unlock()

// Goroutine 2
mu.Lock()
fmt.Println(x)
mu.Unlock()
```

Guaranteed:

```text
10
```

Reason:

```text
Unlock()
    happens-before
Lock()
```

---

# Happens-Before Relationship

Definition:

```text
If A happens-before B,
effects of A are visible to B.
```

Mutex guarantee:

```text
Unlock()
    happens-before
Next successful Lock()
```

This provides:

```text
Correct memory visibility
```

---

# Memory Ordering

Modern CPUs may reorder instructions internally.

Synchronization primitives ensure:

```text
Writes become visible
in the correct order
```

Mutexes enforce memory ordering automatically.

---

# Mutex and Scheduler

When lock unavailable:

```text
G blocks
```

Scheduler:

```text
Remove G from run queue
Run another G
```

Relationship to GMP:

```text
Blocked G
      ↓
Parked
      ↓
Another G runs on P
```

CPU is not wasted.

---

# Deadlock

Occurs when goroutines wait forever.

Example:

```go
mu.Lock()
mu.Lock()
```

Result:

```text
Deadlock
```

Reason:

```text
Mutex is not reentrant
```

---

# Reentrant vs Non-Reentrant Mutex

Some languages:

```text
Same thread can lock multiple times
```

Go:

```text
Not supported
```

Example:

```go
func A() {
    mu.Lock()
    defer mu.Unlock()

    B()
}

func B() {
    mu.Lock()
    defer mu.Unlock()
}
```

Result:

```text
Deadlock
```

Reason:

```text
Mutex does not track ownership
```

---

# Lock Contention

Occurs when many goroutines compete for same mutex.

Example:

```text
100 goroutines
      ↓
One mutex
```

Result:

```text
High waiting time
Reduced throughput
```

Optimization:

```text
Lock Sharding
Lock Striping
```

Use multiple locks instead of one.

---

# RWMutex

Read-Write Mutex.

```go
var rw sync.RWMutex
```

Useful when:

```text
Many reads
Few writes
```

---

# Read Lock

```go
rw.RLock()
```

Multiple readers allowed.

Example:

```text
G1 reading
G2 reading
G3 reading
```

All proceed simultaneously.

---

# Write Lock

```go
rw.Lock()
```

Exclusive access.

While writer active:

```text
Readers blocked
Writers blocked
```

---

# Atomic vs Mutex

Atomic:

```go
atomic.AddInt64(&counter, 1)
```

Good for:

```text
Counters
Flags
Simple values
```

Mutex:

```go
mu.Lock()
counter++
mu.Unlock()
```

Good for:

```text
Complex shared state
Multiple fields
Data structures
```

Rule:

```text
Single variable update → Atomic

Complex state → Mutex
```

---

# sync.Once

Built using mutexes and atomics.

Example:

```go
var once sync.Once

once.Do(func() {
    initialize()
})
```

Guarantee:

```text
Runs exactly once
```

Even if multiple goroutines call it.

---

# sync.Cond

Condition variable.

Used when goroutines wait for a condition.

Example:

```text
Queue empty
Consumer waits
Producer adds item
Consumer wakes
```

Methods:

```go
cond.Wait()
cond.Signal()
cond.Broadcast()
```

---

# Signal vs Broadcast

## Signal

```go
cond.Signal()
```

Wakes:

```text
One waiting goroutine
```

---

## Broadcast

```go
cond.Broadcast()
```

Wakes:

```text
All waiting goroutines
```

---

# Why Wait Uses a Loop

Correct:

```go
for len(queue) == 0 {
    cond.Wait()
}
```

Incorrect:

```go
if len(queue) == 0 {
    cond.Wait()
}
```

Reason:

```text
Condition may become false again
before goroutine acquires lock.
```

---

# Mutex vs Channel

## Mutex

Best for:

```text
Protecting shared state
```

Example:

```go
balance += 100
```

---

## Channel

Best for:

```text
Communication
Ownership transfer
Worker pools
Pipelines
```

Example:

```go
jobs <- task
```

---

# Common Mistakes

## Copying Mutex

Bad:

```go
type User struct {
    mu sync.Mutex
}

u2 := u1
```

Reason:

```text
Mutex internal state copied
```

Can corrupt synchronization.

---

## Unlocking Without Lock

```go
mu.Unlock()
```

Result:

```text
panic:
sync: unlock of unlocked mutex
```

---

## Forgetting Unlock

Bad:

```go
mu.Lock()

return
```

Result:

```text
Deadlock
```

Preferred:

```go
mu.Lock()
defer mu.Unlock()
```

---

# Mutex Profiling

Useful for diagnosing contention.

Tools:

```text
pprof
go tool trace
```

Can show:

- Lock wait time
- Contended mutexes
- Throughput bottlenecks

---

# Interview Summary

`sync.Mutex` is implemented using a state field and a semaphore. Lock acquisition first attempts a fast atomic CAS operation. Under contention, goroutines may spin briefly before being parked by the scheduler. Unlocking wakes waiting goroutines. Mutexes provide mutual exclusion, happens-before guarantees, and memory ordering. Go also supports starvation prevention, RWMutex for read-heavy workloads, and synchronization primitives such as sync.Once and sync.Cond built on top of mutexes and atomics.