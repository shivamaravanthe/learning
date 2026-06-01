***Basics of OOP***
> **Object-oriented programming is a paradigm based on the concept of wrapping pieces of data, and behavior related to that
data, into special bundles called objects, which are constructed from a set of “blueprints”, defined by a programmer, called
classes.**

***Abstraction***

**Abstraction in OOP (Object-Oriented Programming)** is the concept of **hiding implementation details** and showing only the **essential features** of an object to the user.

In simple terms, abstraction focuses on **what an object does**, rather than **how it does it**.

### Key idea

* Hide complex internal logic
* Expose only necessary functionality

### Example

Think of a **car**:

* You can start the car, accelerate, and brake
* You don’t need to know how the engine or fuel system works internally

### In programming

Abstraction is usually achieved using:

* **Abstract classes**
* **Interfaces**

### Example in code (Java-like)

```java
abstract class Animal {
    abstract void makeSound();  // abstract method (no body)
}

class Dog extends Animal {
    void makeSound() {
        System.out.println("Bark");
    }
}
```

Here:

* `Animal` defines *what* should happen (`makeSound`)
* `Dog` defines *how* it happens (`Bark`)

### Benefits

* Reduces complexity
* Improves code readability
* Enhances security (by hiding details)
* Makes code easier to maintain

So, abstraction is about **simplifying complex systems by modeling classes based on essential properties while hiding unnecessary details**.


***Encapsulation***

*Encapsulation is an OOP principle that restricts direct access to the data using access modifiers. Allow access through controlled methods (getters and setters).*


***Polymorphism*** 
*Polymorphism allows the same method call to perform different actions based on the object that invokes it.*

***Inheritance***

*Inheritance allows one class to acquire the properties and methods of another class.*

# Summary of the 4 Pillars of OOP

## 1. Abstraction
- Hides implementation details.
- Shows only essential features to the user.
- Focuses on **what an object does** rather than **how it does it**.

## 2. Encapsulation
- Binds data and methods together in a class.
- Controls access to data using access modifiers (private, protected, public).
- Helps protect data and maintain integrity.

## 3. Polymorphism
- Allows one interface to have multiple implementations.
- The same method can behave differently for different objects.
- Achieved through method overloading and method overriding.

## 4. Inheritance
- Allows a class to inherit properties and methods from another class.
- Promotes code reusability and hierarchical relationships.
- Represents an **"is-a"** relationship.

## Quick Summary Table

| Pillar | Definition |
|----------|------------|
| Abstraction | Hide implementation details |
| Encapsulation | Bind data and methods together; control access |
| Polymorphism | One interface, multiple implementations |
| Inheritance | Reuse properties and methods from another class |