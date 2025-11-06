package org

import "fmt"

type Department struct {
	name       string
	components []OrganizationComponent
}

func NewDepartment(name string) *Department {
	return &Department{name: name}
}

func (d *Department) GetName() string {
	return d.name
}

func (d *Department) Add(c OrganizationComponent) {
	d.components = append(d.components, c)
}

func (d *Department) Remove(c OrganizationComponent) {
	for i, comp := range d.components {
		if comp == c {
			d.components = append(d.components[:i], d.components[i+1:]...)
			break
		}
	}
}

func (d *Department) Display(indent int) {
	for range indent {
		fmt.Print("  ")
	}
	fmt.Printf("+ Department: %s\n", d.name)
	for _, c := range d.components {
		c.Display(indent + 1)
	}
}

func (d *Department) GetBudget() float64 {
	total := 0.0
	for _, c := range d.components {
		total += c.GetBudget()
	}
	return total
}

func (d *Department) GetStaffCount() int {
	total := 0
	for _, c := range d.components {
		total += c.GetStaffCount()
	}
	return total
}

func (d *Department) Find(name string) OrganizationComponent {
	if d.name == name {
		return d
	}
	for _, c := range d.components {
		if found := c.Find(name); found != nil {
			return found
		}
	}
	return nil
}

func (d *Department) ListAllEmployees() []string {
	var names []string
	for _, c := range d.components {
		if emp, ok := c.(*Employee); ok {
			names = append(names, emp.GetName())
		} else if dept, ok := c.(*Department); ok {
			names = append(names, dept.ListAllEmployees()...)
		}
	}
	return names
}
