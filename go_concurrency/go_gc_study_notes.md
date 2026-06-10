# Go Garbage Collection (GC) - Tri-Color Marking Algorithm

## Purpose of Garbage Collection

The Go Garbage Collector automatically identifies and frees heap memory that is no longer reachable by the application.

Goal:

```text
Keep reachable objects
Free unreachable objects
```

---

# High-Level GC Phases

```text
Mark
 ↓
Mark Termination
 ↓
Sweep
```

## Mark

Find all reachable objects.

## Mark Termination

Finish any remaining marking work.

## Sweep

Reclaim memory occupied by unreachable objects.

---

# Tri-Color Marking Algorithm

During the Mark phase, Go classifies heap objects into three colors:

```text
White
Gray
Black
```

---

# White Objects

Definition:

```text
Not yet discovered.
Potential garbage.
```

Initially, every heap object starts as White.

Example:

```text
A -> B -> C

D -> E
```

Initial State:

```text
A White
B White
C White
D White
E White
```

---

# Gray Objects

Definition:

```text
Discovered
But references not yet scanned
```

Meaning:

```text
Object is known to be reachable,
but GC has not yet examined the objects it references.
```

Think:

> "I found this object, but I still need to inspect its pointers."

---

# Black Objects

Definition:

```text
Discovered
References already scanned
Definitely reachable
```

Meaning:

```text
Object and all of its outgoing references
have been fully processed.
```

Think:

> "I completely finished processing this object."

---

# Example Walkthrough

Heap:

```text
Root
 |
 v
 A --> B --> C

 D --> E
```

Only A is reachable from a root.

---

## Step 1: Initial State

```text
A White
B White
C White
D White
E White
```

---

## Step 2: Root Discovery

GC starts from roots:

- Global variables
- Stack variables
- CPU registers

A becomes Gray.

```text
A Gray
B White
C White
D White
E White
```

---

## Step 3: Process A

GC scans A.

A points to B.

```text
B becomes Gray
A becomes Black
```

Result:

```text
A Black
B Gray
C White
D White
E White
```

---

## Step 4: Process B

GC scans B.

B points to C.

```text
C becomes Gray
B becomes Black
```

Result:

```text
A Black
B Black
C Gray
D White
E White
```

---

## Step 5: Process C

C points to nothing.

```text
C becomes Black
```

Result:

```text
A Black
B Black
C Black
D White
E White
```

---

# Mark Phase Complete

When:

```text
No Gray objects remain
```

Then:

```text
Black = Reachable
White = Garbage
```

Result:

```text
A Black
B Black
C Black

D White
E White
```

---

# Sweep Phase

Sweep reclaims all White objects.

```text
D freed
E freed
```

Memory is returned to the allocator.

---

# Tri-Color Invariant

Critical Rule:

```text
A Black object must never point directly to a White object.
```

Bad Example:

```text
Black A --> White X
```

Problem:

```text
GC already finished scanning A.
GC may never discover X.
X could be incorrectly collected.
```

---

# Concurrent GC Problem

Go performs garbage collection while the application continues running.

Example:

Before:

```text
Black A

White X
```

Application executes:

```go
A.child = X
```

Now:

```text
Black A --> White X
```

Invariant violated.

---

# Write Barrier

To maintain correctness, Go uses a Write Barrier.

Whenever a pointer assignment occurs:

```go
obj.ptr = newObj
```

The runtime performs additional bookkeeping.

Conceptually:

```text
If a Black object gains a reference
to a White object,
the White object is turned Gray.
```

Result:

```text
Black A --> Gray X
```

GC will eventually scan X.

---

# Why Concurrent GC?

Older garbage collectors used:

```text
Stop The World
Scan Everything
Resume Program
```

Problems:

- Long pauses
- Poor latency
- Bad user experience

---

# Go's Approach

Go performs:

```text
Concurrent Marking
```

Application goroutines continue running while GC marks objects.

Benefits:

- Lower pause times
- Better responsiveness
- Suitable for servers and microservices

---

# Memory States During Marking

```text
White
 ↓
Gray
 ↓
Black
```

Meaning:

```text
Unvisited
 ↓
Discovered
 ↓
Fully Processed
```

---

# Important Concepts

## Reachable Object

An object that can be reached from:

- Global variables
- Stack variables
- CPU registers

Reachable objects are retained.

---

## Unreachable Object

An object that cannot be reached from any root.

Unreachable objects are collected.

---

## Root Set

Starting points for GC traversal.

Examples:

- Goroutine stacks
- Global variables
- Registers

---

## Write Barrier

Mechanism that maintains GC correctness while the application modifies pointers during concurrent marking.

---

# Interview Questions

## What do White objects represent?

Objects that have not yet been discovered by the GC and are potential garbage.

---

## What do Gray objects represent?

Objects that have been discovered but whose references have not yet been scanned.

---

## What do Black objects represent?

Objects that have been fully scanned and confirmed reachable.

---

## What happens when no Gray objects remain?

Marking is complete.

Remaining White objects are considered garbage.

---

## Why does Go need a Write Barrier?

To prevent Black objects from pointing directly to White objects during concurrent garbage collection.

---

## What is the Tri-Color Invariant?

```text
A Black object must never point directly to a White object.
```

---

# Interview Summary

Go's garbage collector uses a Tri-Color Marking Algorithm. All heap objects begin as White. Reachable objects are discovered and moved to Gray, then become Black once all of their references are scanned. When no Gray objects remain, all remaining White objects are considered unreachable and are reclaimed during the Sweep phase. Because Go performs concurrent garbage collection, it uses Write Barriers to preserve the Tri-Color Invariant and ensure correctness while the application continues running.