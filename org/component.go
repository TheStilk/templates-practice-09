package org

type OrganizationComponent interface {
	GetName() string
	Add(OrganizationComponent)
	Remove(OrganizationComponent)
	Display(indent int)
	GetBudget() float64
	GetStaffCount() int
	Find(name string) OrganizationComponent
}
