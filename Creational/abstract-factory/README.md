# Abstract Factory Design Pattern in Go

## Overview

The Abstract Factory pattern is a creational design pattern that provides an interface for creating families of related or dependent objects without specifying their concrete classes. It allows a client to create objects that follow a general pattern, but that are specific to a particular family or variant.

In Go, this pattern helps to encapsulate the creation of objects and promotes loose coupling by separating the client code from the concrete implementations of the objects it uses.

## When to Use

- When the system needs to be independent of how its products are created, composed, and represented.
- When the system should be configured with one of multiple families of products.
- When you want to enforce that products from one family are used together.
- When you want to provide a library of products, and you want to reveal only their interfaces, not their implementations.

## Structure

The Abstract Factory pattern typically involves the following components:

- **AbstractFactory**: Declares an interface for operations that create abstract product objects.
- **ConcreteFactory**: Implements the operations to create concrete product objects.
- **AbstractProduct**: Declares an interface for a type of product object.
- **ConcreteProduct**: Defines a product object to be created by the corresponding concrete factory.
- **Client**: Uses only interfaces declared by AbstractFactory and AbstractProduct classes.

## Example in Go

```go
package main

import "fmt"

// AbstractProductA interface
type Chair interface {
	SitOn()
}

// ConcreteProductA1
type ModernChair struct{}

func (m *ModernChair) SitOn() {
	fmt.Println("Sitting on a modern chair.")
}

// ConcreteProductA2
type VictorianChair struct{}

func (v *VictorianChair) SitOn() {
	fmt.Println("Sitting on a Victorian chair.")
}

// AbstractProductB interface
type Sofa interface {
	LieOn()
}

// ConcreteProductB1
type ModernSofa struct{}

func (m *ModernSofa) LieOn() {
	fmt.Println("Lying on a modern sofa.")
}

// ConcreteProductB2
type VictorianSofa struct{}

func (v *VictorianSofa) LieOn() {
	fmt.Println("Lying on a Victorian sofa.")
}

// AbstractFactory interface
type FurnitureFactory interface {
	CreateChair() Chair
	CreateSofa() Sofa
}

// ConcreteFactory1
type ModernFurnitureFactory struct{}

func (m *ModernFurnitureFactory) CreateChair() Chair {
	return &ModernChair{}
}

func (m *ModernFurnitureFactory) CreateSofa() Sofa {
	return &ModernSofa{}
}

// ConcreteFactory2
type VictorianFurnitureFactory struct{}

func (v *VictorianFurnitureFactory) CreateChair() Chair {
	return &VictorianChair{}
}

func (v *VictorianFurnitureFactory) CreateSofa() Sofa {
	return &VictorianSofa{}
}

// Client
func main() {
	var factory FurnitureFactory

	// Using Modern Furniture Factory
	factory = &ModernFurnitureFactory{}
	chair := factory.CreateChair()
	sofa := factory.CreateSofa()

	chair.SitOn()
	sofa.LieOn()

	// Using Victorian Furniture Factory
	factory = &VictorianFurnitureFactory{}
	chair = factory.CreateChair()
	sofa = factory.CreateSofa()

	chair.SitOn()
	sofa.LieOn()
}
```

## Pros/Cons

### Pros

- Isolates concrete classes.
- Makes exchanging product families easy.
- Promotes consistency among products.
- Supports open/closed principle by allowing new products to be introduced without changing existing code.

### Cons

- Can be complex to implement due to many interfaces and classes.
- Adding new kinds of products requires changes to the abstract factory interface and all concrete factories.

## Interview Questions

1. What problem does the Abstract Factory pattern solve and how does it differ from the Factory Method pattern?
2. How does the Abstract Factory pattern promote loose coupling in Go applications?
3. Can you explain how the Abstract Factory pattern can be implemented in Go given its lack of traditional OOP features like inheritance?
4. What are the trade-offs of using the Abstract Factory pattern in terms of code complexity and maintainability?
5. How would you extend the Abstract Factory pattern to add a new family of products without modifying existing client code?
