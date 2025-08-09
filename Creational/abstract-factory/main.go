package main

import (
	"fmt"
	"strings"
)

// Abstract Factory Pattern Example: GUI Elements for Different Operating Systems
// This pattern provides an interface for creating families of related objects
// without specifying their concrete classes.

// Step 1: Define abstract products (interfaces for the products we want to create)

// Button interface - represents any button in our UI
type Button interface {
	Render() string
	Click() string
}

// TextField interface - represents any text input field in our UI
type TextField interface {
	Render() string
	Type(text string) string
}

// Step 2: Implement concrete products for Windows

// WindowsButton - concrete implementation of Button for Windows
type WindowsButton struct{}

func (w *WindowsButton) Render() string {
	return "Rendering Windows-style button"
}

func (w *WindowsButton) Click() string {
	return "Windows button clicked!"
}

// WindowsTextField - concrete implementation of TextField for Windows
type WindowsTextField struct{}

func (w *WindowsTextField) Render() string {
	return "Rendering Windows-style text field"
}

func (w *WindowsTextField) Type(text string) string {
	return fmt.Sprintf("Typing '%s' in Windows text field", text)
}

// Step 3: Implement concrete products for Mac

// MacButton - concrete implementation of Button for Mac
type MacButton struct{}

func (m *MacButton) Render() string {
	return "Rendering Mac-style button"
}

func (m *MacButton) Click() string {
	return "Mac button clicked!"
}

// MacTextField - concrete implementation of TextField for Mac
type MacTextField struct{}

func (m *MacTextField) Render() string {
	return "Rendering Mac-style text field"
}

func (m *MacTextField) Type(text string) string {
	return fmt.Sprintf("Typing '%s' in Mac text field", text)
}

// Step 4: Define the abstract factory interface

// GUIFactory - abstract factory interface
// This defines the methods that all concrete factories must implement
type GUIFactory interface {
	CreateButton() Button
	CreateTextField() TextField
}

// Step 5: Implement concrete factories

// WindowsFactory - creates Windows-style GUI elements
type WindowsFactory struct{}

func (w *WindowsFactory) CreateButton() Button {
	return &WindowsButton{}
}

func (w *WindowsFactory) CreateTextField() TextField {
	return &WindowsTextField{}
}

// MacFactory - creates Mac-style GUI elements
type MacFactory struct{}

func (m *MacFactory) CreateButton() Button {
	return &MacButton{}
}

func (m *MacFactory) CreateTextField() TextField {
	return &MacTextField{}
}

// Step 6: Client code that uses the abstract factory

// Application represents our client code
type Application struct {
	factory   GUIFactory
	button    Button
	textField TextField
}

// NewApplication creates a new application with the specified factory
func NewApplication(factory GUIFactory) *Application {
	return &Application{
		factory:   factory,
		button:    factory.CreateButton(),
		textField: factory.CreateTextField(),
	}
}

// CreateUI demonstrates using the created UI elements
func (a *Application) CreateUI() {
	fmt.Println("Creating UI elements:")
	fmt.Println("-", a.button.Render())
	fmt.Println("-", a.textField.Render())
}

// InteractWithUI demonstrates interacting with the UI elements
func (a *Application) InteractWithUI() {
	fmt.Println("\nInteracting with UI:")
	fmt.Println("-", a.button.Click())
	fmt.Println("-", a.textField.Type("Hello World"))
}

// Step 7: Factory selection based on runtime conditions

// GetGUIFactory returns the appropriate factory based on the operating system
func GetGUIFactory(osType string) GUIFactory {
	switch osType {
	case "windows":
		return &WindowsFactory{}
	case "mac":
		return &MacFactory{}
	default:
		// Default to Windows factory
		return &WindowsFactory{}
	}
}

// Step 8: Main function demonstrating the pattern

func main() {
	fmt.Println("=== Abstract Factory Pattern Demo ===")
	fmt.Println()

	// Simulate different operating systems
	operatingSystems := []string{"windows", "mac"}

	for _, os := range operatingSystems {
		fmt.Printf("Creating application for %s:\n", os)
		fmt.Println(strings.Repeat("-", 40))

		// Get the appropriate factory for the OS
		factory := GetGUIFactory(os)

		// Create application with the factory
		app := NewApplication(factory)

		// Use the application
		app.CreateUI()
		app.InteractWithUI()

		fmt.Println()
	}

	// Key Benefits of Abstract Factory Pattern:
	fmt.Println("=== Key Benefits ===")
	fmt.Println("1. Consistency: All created objects are compatible")
	fmt.Println("2. Flexibility: Easy to switch between product families")
	fmt.Println("3. Isolation: Client code is independent of concrete classes")
	fmt.Println("4. Single Responsibility: Each factory handles one product family")
}