package org

import "fmt"

type Employee struct {
	name     string
	position string
	salary   float64
}

func NewEmployee(name, position string, salary float64) *Employee {
	return &Employee{name: name, position: position, salary: salary}
}

func (e *Employee) GetName() string {
	return e.name
}

func (e *Employee) Add(OrganizationComponent) {}

func (e *Employee) Remove(OrganizationComponent) {}

func (e *Employee) Display(indent int) {
	for range indent {
		fmt.Print("  ")
	}
	fmt.Printf("- Employee: %s | %s | %.2f\n", e.name, e.position, e.salary)
}

func (e *Employee) GetBudget() float64 {
	return e.salary
}

func (e *Employee) GetStaffCount() int {
	return 1
}

func (e *Employee) Find(name string) OrganizationComponent {
	if e.name == name {
		return e
	}
	return nil
}

func (e *Employee) SetSalary(salary float64) {
	e.salary = salary
}
