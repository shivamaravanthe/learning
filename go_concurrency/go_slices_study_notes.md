# Go Slices Internals - Study Notes

## 1. What is a Slice?
- Dynamic, flexible view over an underlying array.
- Can grow using `append()`.

```go
nums := []int{10, 20, 30}
```

---

## 2. Internal Structure

```go
type slice struct {
    array unsafe.Pointer
    len   int
    cap   int
}
```

### Fields
- `array` → pointer to underlying array
- `len` → current number of elements
- `cap` → maximum elements before reallocation

---

## 3. Length vs Capacity

```go
s := make([]int, 3, 5)
```

- `len = 3`
- `cap = 5`

Rule:

```text
len <= cap
```

---

## 4. Slice Creation

### Literal

```go
s := []int{1,2,3}
```

### make()

```go
s := make([]int, 5)
```

Length = 5, Capacity = 5

```go
s := make([]int, 5, 10)
```

Length = 5, Capacity = 10

---

## 5. Slice From Array

```go
arr := [5]int{10,20,30,40,50}
s := arr[1:4]
```

Result:

```text
[20 30 40]
```

---

## 6. Capacity Calculation

Formula:

```text
cap(slice) = len(array) - start_index
```

Example:

```go
arr := [5]int{10,20,30,40,50}
s := arr[1:4]
```

```go
cap(s) == 4
```

---

## 7. Append

```go
s = append(s, 4)
```

### If Capacity Exists
- Uses existing array.
- No allocation.

### If Capacity Full
- Allocates new larger array.
- Copies old elements.
- Returns new slice header.

---

## 8. Growth Strategy

Small slices typically grow approximately:

```text
1 → 2 → 4 → 8 → 16
```

Larger slices grow more conservatively.

---

## 9. Why Append Returns a Slice

Wrong:

```go
append(s, 4)
```

Correct:

```go
s = append(s, 4)
```

Because append may create a new underlying array.

---

## 10. Slice Sharing

```go
arr := [5]int{1,2,3,4,5}

s1 := arr[1:4]
s2 := arr[2:5]
```

Both slices point to the same array.

---

## 11. Modifying Shared Slices

```go
s1[1] = 100
```

Changes are visible through:
- `arr`
- `s2`

Because memory is shared.

---

## 12. Copying a Slice

```go
dst := make([]int, len(src))
copy(dst, src)
```

Creates independent storage.

---

## 13. Nil Slice

```go
var s []int
```

Properties:

```go
s == nil      // true
len(s) == 0
cap(s) == 0
```

---

## 14. Empty Slice

```go
s := []int{}
```

Properties:

```go
s == nil      // false
len(s) == 0
cap(s) == 0
```

### Difference

| Slice | Nil |
|--------|-----|
| var s []int | true |
| []int{} | false |

---

## 15. Slice as Function Argument

```go
func modify(s []int) {
    s[0] = 100
}
```

Element modifications affect caller because both slice headers point to the same array.

---

## 16. Is Slice Passed By Reference?

No.

The slice header is passed by value:

```go
type slice struct {
    ptr
    len
    cap
}
```

But the copied headers reference the same underlying array.

---

## 17. Complexity

| Operation | Complexity |
|------------|------------|
| Index Access | O(1) |
| Update by Index | O(1) |
| Append (avg) | O(1) |
| Append (resize) | O(n) |
| Copy | O(n) |
| Slice Creation | O(1) |

---

## Interview Revision

### Slice Internals

```go
ptr + len + cap
```

### len
Current number of elements.

### cap
Maximum elements before reallocation.

### append
- Uses existing array if capacity available.
- Allocates new array when full.

### copy

```go
copy(dst, src)
```

Creates independent backing storage.

### Nil Slice

```go
var s []int
```

### Empty Slice

```go
[]int{}
```

### Key Point

A slice is a lightweight header over an array, enabling dynamic growth while maintaining O(1) indexing.

---

## One-Line Summary

A Go slice is a small header (`pointer + len + cap`) that references an underlying array, supports dynamic growth through `append`, shares memory unless copied, and provides efficient O(1) indexing.
