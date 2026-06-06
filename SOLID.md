# SOLID Principles in Go

SOLID is a set of five design principles that help create maintainable, scalable, and testable software.

## S — Single Responsibility Principle (SRP)

A class, struct, or module should have only one reason to change.

### Example
- `UserRepository` → handles data storage.
- `EmailService` → handles email sending.

### Bad Code (User Does many Jobs)
```go
type User struct{}

func (u User) Save() {}
func (u User) SendEmail() {}
func (u User) GenerateReport() {}
```

### Each Resposbility handled by respective structs
```go
type User struct{}

type UserRepository struct{}

func (r UserRepository) Save(user User) {}

type EmailService struct{}

func (e EmailService) SendEmail(user User) {}
```

**Benefit:** Easier maintenance and testing.

---

## O — Open/Closed Principle (OCP)

Software entities should be open for extension but closed for modification.

### Bad Code (For each new Customer type need to edit function)
```go
func CalculatePrice(customerType string) int {
    if customerType == "regular" {
        return 100
    }
    if customerType == "vip" {
        return 80
    }
    return 100
}
```

### Example (For new Customer type new struct added old code not touched)

```go
type PricingStrategy interface {
    Price() int
}

type Regular struct{}

func (Regular) Price() int {
    return 100
}

type VIP struct{}

func (VIP) Price() int {
    return 80
}
```

New pricing rules can be added by implementing the interface without changing existing code.

**Benefit:** Reduces risk of breaking existing functionality.

---

## L — Liskov Substitution Principle (LSP)

When extending a class, remember that you should be
able to pass objects of the subclass in place of objects of
the parent class without breaking the client code.
Objects of a derived type should be replaceable with objects of the base type without affecting correctness.

### Good Example

```go
type Bird interface {
    Move()
}

type Eagle struct{}

func (Eagle) Move() {
    fmt.Println("fly")
}

type Penguin struct{}

func (Penguin) Move() {
    fmt.Println("walk")
}
```

Both `Eagle` and `Penguin` can implement `Move()` differently while remaining valid `Bird`s.

**Benefit:** Ensures reliable polymorphism.

---

## I — Interface Segregation Principle (ISP)

Clients should not be forced to depend on methods they do not use.

### Bad

```go
type Worker interface {
    Work()
    Eat()
    Sleep()
    Hunt()
}
```

### Good

```go
type Worker interface {
    Work()
}

type Hunter interface {
    Hunt()
}
```

**Benefit:** Smaller, focused interfaces improve flexibility.

---

## D — Dependency Inversion Principle (DIP)

Depend on abstractions, not concrete implementations.

### Example

```go
type Database interface {
    Save(data string)
}

type Service struct {
    db Database
}
```

The service can work with MySQL, PostgreSQL, or a mock database without modification.

**Benefit:** Easier testing and lower coupling.

---

# SOLID in Go

Go naturally supports SOLID through:

- Small interfaces
- Composition over inheritance
- Dependency injection
- Clear separation of responsibilities

## Quick Summary

| Principle | Meaning |
|------------|---------|
| SRP | One responsibility per component |
| OCP | Extend behavior without modifying existing code |
| LSP | Subtypes must be replaceable for base types |
| ISP | Prefer small, focused interfaces |
| DIP | Depend on abstractions, not implementations |

## Go Best Practice

```go
type Logger interface {
    Log(msg string)
}

type UserService struct {
    logger Logger
}
```

This makes the code easier to test, maintain, and extend.