# Go Maps Internals - Study Notes

## 1. What is a Go Map?

A Go map is a hash table implementation that provides:

- Average-case **O(1)** lookup
- Average-case **O(1)** insertion
- Average-case **O(1)** deletion

Example:

```go
m := map[string]int{
    "a": 1,
    "b": 2,
}
```

Internally, Go represents a map using the runtime structure **hmap**.

---

## 2. hmap Structure

Simplified view:

```go
type hmap struct {
    count      int
    flags      uint8
    B          uint8
    noverflow  uint16
    hash0      uint32

    buckets    unsafe.Pointer
    oldbuckets unsafe.Pointer
    nevacuate  uintptr
}
```

### Important Fields

- `count` → number of key-value pairs (`len(map)`)
- `B` → controls bucket count (`2^B`)
- `hash0` → random hash seed
- `buckets` → current bucket array
- `oldbuckets` → previous bucket array during growth
- `nevacuate` → migration progress during growth
- `noverflow` → approximate number of overflow buckets

---

## 3. Bucket Organization

Data is stored inside buckets (`bmap`).

Each bucket contains:

- Up to **8 key-value pairs**
- `tophash[8]`
- Keys array
- Values array
- Overflow bucket pointer

Conceptually:

```text
hmap
  |
  +--> buckets
          |
          +--> bucket 0
          +--> bucket 1
          +--> bucket 2
```

---

## 4. Why Does Each Bucket Hold 8 Entries?

8 was chosen as a practical balance between:

### Too Few Entries

- More buckets required
- Higher memory overhead
- More cache misses

### Too Many Entries

- Longer scans inside bucket
- Slower lookups
- Poor cache efficiency

### Benefit of 8

- Good cache locality
- Small scan cost
- Low memory overhead
- Fast lookups

---

## 5. How Many Buckets Exist?

Number of buckets:

```text
bucket_count = 2^B
```

Examples:

| B | Buckets |
|---|---------|
| 0 | 1 |
| 1 | 2 |
| 2 | 4 |
| 3 | 8 |
| 4 | 16 |

Since each bucket holds 8 entries:

```text
total_primary_slots = buckets × 8
```

---

## 6. How Lookup Works

For:

```go
v := m[key]
```

Steps:

1. Compute hash of key
2. Use lower bits of hash to select bucket
3. Check bucket's `tophash`
4. Compare candidate keys
5. Return value if found

Conceptually:

```text
hash(key)
    ↓
bucket
    ↓
scan bucket
    ↓
found
```

---

## 7. Why Lookup is O(1)?

### Average Case

Hashing directly identifies the bucket.

Work performed:

- Compute hash
- Access one bucket
- Scan a small number of entries

Since bucket size stays roughly constant:

```text
Lookup = O(1)
```

### Worst Case

If many keys collide into the same bucket:

```text
bucket
  |
  +--> overflow
  +--> overflow
  +--> overflow
```

Lookup may degrade toward:

```text
O(n)
```

But this is rare.

---

## 8. What is TopHash?

Each bucket stores:

```go
tophash[8]
```

TopHash stores a small portion of each key's hash.

Example:

```text
Full Hash = ABCD1234

Bucket Index -> lower bits
TopHash      -> upper bits
```

### Why Use It?

Before comparing actual keys:

1. Compare TopHash byte
2. Only if it matches, compare full key

This avoids expensive key comparisons.

### Benefit

- Faster lookups
- Fewer key comparisons

---

## 9. What Happens When Bucket Exceeds 8 Entries?

Go creates an overflow bucket.

Example:

```text
Main Bucket
[k1 k2 k3 k4 k5 k6 k7 k8]
              |
              v
Overflow Bucket
[k9]
```

If needed:

```text
Main Bucket
      |
      v
Overflow 1
      |
      v
Overflow 2
```

Lookup follows overflow chain until:

- Key found
- Chain ends

---

## 10. Why Overflow Buckets Are Bad

Overflow buckets cause:

- More memory usage
- More pointer chasing
- More cache misses
- Slower lookups

Therefore Go tries to keep overflow buckets low.

---

## 11. Map Growth

Maps grow when:

- Load factor becomes high
- Too many overflow buckets exist

Growth process:

1. Allocate larger bucket array
2. Double bucket count
3. Keep old buckets in `oldbuckets`
4. Gradually migrate entries
5. Remove old buckets after migration

Example:

```text
B = 2
4 buckets

Grow

B = 3
8 buckets
```

---

## 12. Key Interview Points

### hmap

- Internal runtime structure representing a map.
- Stores metadata and bucket pointers.

### Bucket Count

```text
2^B
```

### Bucket Capacity

```text
8 entries
```

### TopHash

- Stores hash prefix.
- Avoids unnecessary key comparisons.

### Overflow Bucket

- Created when bucket exceeds 8 entries.

### Lookup Complexity

- Average: O(1)
- Worst case: O(n)

### Growth

- Bucket count doubles.
- Entries are migrated incrementally.

---

## One-Line Summary

A Go map is a hash table implemented using `hmap`, where keys are distributed across `2^B` buckets, each bucket holds up to 8 entries with a `tophash` optimization, overflow buckets handle collisions, and dynamic growth maintains average O(1) lookup performance.
