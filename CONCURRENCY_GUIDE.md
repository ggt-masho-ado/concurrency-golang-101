# Concurrency in Go — A Comprehensive Guide

Concurrency is about dealing with multiple tasks at the same time, but not necessarily doing them at the same exact time.

---

## Table of Contents

1. [Concurrency Pitfalls](#concurrency-pitfalls)
   - [Race Conditions](#1-race-conditions)
   - [Atomicity Violations](#2-atomicity-violations)
   - [Deadlocks, Livelocks & Starvation](#3-deadlocks-livelocks--starvation)
2. [Determining Concurrency Safety](#determining-concurrency-safety)
3. [Concurrency vs Parallelism](#concurrency-vs-parallelism)
4. [Communicating Sequential Processes (CSP)](#communicating-sequential-processes-csp)
5. [Go's Concurrency Primitives](#gos-concurrency-primitives)
6. [When to Use Locks vs Channels](#when-to-use-locks-vs-channels)

---

## Concurrency Pitfalls

### 1. Race Conditions

Occurs when 2 or more operations execute at the same time and at least one modifies shared data, leading to inaccurate results since the outcome depends on the non-deterministic ordering of execution, which the program is not designed to control.

**Example — Data Race:**

- A concurrent operation tries to read a variable while another concurrent operation writes to the same variable.
- Can be solved by **synchronizing access** to the variable using locking and unlocking.

---

### 2. Atomicity Violations

- A sequence of operations that needs to be executed together without interruptions, i.e., **indivisible** in a specific **CONTEXT**.
- An operation can be atomic at different levels, e.g., application, process, operating system, and hardware. When writing programs, we need to be aware of the level of atomicity these programs operate in and how this level can be intercepted by a higher level, then assess the need to address these interruptions if necessary.

**In Go, we can use:**

| Mechanism | Purpose |
|---|---|
| `sync.Mutex` | Prevents data races by locking and unlocking memory chunks |
| `sync/atomic` | Hardware-level atomic memory access |

---

### 3. Deadlocks, Livelocks & Starvation

#### Deadlocks

When 2 or more concurrent operations that have exclusive rights to a resource are each currently holding a resource needed by the other. Each operation waits for the other to release the needed resource, resulting in an infinite waiting situation if not intervened from outside.

**Coffman's Conditions** — all four must hold for a deadlock to occur:

| # | Condition | Description |
|---|---|---|
| 1 | **Mutual Exclusion** | A concurrent process has exclusive rights to a resource at any time |
| 2 | **Hold and Wait** | A concurrent operation holds a resource and is waiting for an additional resource |
| 3 | **No Preemption** | A resource can only be released by the process holding it |
| 4 | **Circular Wait** | A concurrent operation is waiting for another concurrent operation to release a needed resource, forming a cycle |

#### Livelocks

- When 2 concurrent operations (goroutines) are actively doing work but **not making any progress** toward completion, due to each operation repeatedly changing its state in response to the other's state change — effectively canceling each other out.
- Unlike deadlocks where goroutines are **blocked and idle**, in a livelock the goroutines are **actively running** but stuck in a loop of reacting to each other without moving forward.
- **Example:** Two people in a hallway trying to pass each other — both step left, then both step right, then both step left again, forever. They are both "moving" but neither makes progress.
- Can be **harder to detect** than deadlocks because the program appears to be running normally (CPU is active, goroutines are not blocked).
- **Solution:** Introduce randomness or backoff strategies so that concurrent operations don't continuously mirror each other's behavior.

#### Starvation

- When a concurrent operation (goroutine) is **unable to gain access** to the resources it needs because other concurrent operations are monopolizing those resources.
- Unlike deadlocks and livelocks, the program is still making **progress overall**, but one or more goroutines are unfairly denied access and cannot complete their work.
- **Example:** A goroutine that always loses the race to acquire a mutex because other higher-priority or more frequent goroutines keep grabbing it first.
- **Causes:** Improper use of mutexes, unfair scheduling, or greedy goroutines that hold resources for too long.
- **Solutions:** Fair locking mechanisms, limiting how long a goroutine can hold a resource, or FIFO (first-in-first-out) queuing for resource access.

---

## Determining Concurrency Safety

It is difficult to write concurrent programs due to several factors, e.g., how to expose concurrency to callers, how easy the program is to use and modify, and choosing the right level of concurrency for a specific problem.

When writing concurrent methods, we need to answer key questions:

- **Who is responsible for the concurrency?** — The caller or the function/method itself?
- **How is the problem space mapped onto concurrency primitives?**
- **Who is responsible for the synchronization?**

### How Go Makes It Easier

- **Garbage collector** handles memory management.
- **Go runtime** handles multiplexing concurrent operations onto OS threads — otherwise you would have to manage connection pooling and mapping logic evenly across available threads yourself.

---

## Concurrency vs Parallelism

| Aspect | Concurrency | Parallelism |
|---|---|---|
| **Nature** | Property of the **code/execution** | Property of the **runtime** (e.g., number of CPU cores) |
| **Focus** | How tasks are **organized** | How tasks are **run** |

---

## Communicating Sequential Processes (CSP)

A model for structuring concurrent programs using **communication instead of sharing memory**.

### Key Concepts

- **Processes** are units of work that take input and produce output for other processes.
- Processes communicate by **sending and receiving messages** rather than sharing memory (which requires synchronization using locks, mutexes, etc.).
- **Communication primitives:**
  - `!` → Send/output to another process
  - `?` → Receive/input from another process
- The output of one process can directly feed another process.

### CSP in Go

Go's concurrency features have been designed using CSP theoretical findings. This gives Go powerful concurrency primitives that make concurrent programs easy to write:

- **Goroutines**
- **Channels**
- **Select statements**

### Without CSP (Other Languages)

In other languages, you typically need to consider:

- Thread support in the language or whether a library is needed
- Defining thread boundaries
- Thread overhead in the OS
- OS differences in handling threads
- Number of threads required (thread pool sizing)

> These concerns are about **parallelism mechanics** rather than the actual problem at hand — **concurrency**.

---

## Go's Concurrency Primitives

### Goroutines

- Lightweight
- Cheap to create
- Managed by the Go runtime
  - Schedules execution and multiplexes goroutines onto OS threads

### Channels

- Safe data exchange between goroutines
- Composability — combine multiple inputs easily
- Support for timeouts, cancellation, fan-in/fan-out patterns
- Coordination across subsystems

### Select Statement

- Wait on multiple channels simultaneously
- Handle whichever event occurs first
- Non-blocking operations
- Efficient event-driven concurrency

---

## When to Use Locks vs Channels

> *"Do not communicate by sharing memory; share memory by communicating."*

| Question | Answer | Use |
|---|---|---|
| Is it a performance-critical section? | Yes | **Locks** (`sync.Mutex`) |
| Are you trying to transfer ownership of data? | Yes | **Channels** |
| Are you trying to guard internal state of a struct? | Yes | **Locks** (`sync.Mutex`) |
| Are you trying to coordinate multiple pieces of logic? | Yes | **Channels** |
