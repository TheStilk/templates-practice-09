package main

import (
	"fmt"

	"prac09/hotel"
	"prac09/org"
)

func main() {
	// facade
	facade := hotel.NewHotelFacade()

	fmt.Println("--- Booking Stay ---")
	for _, msg := range facade.BookStay("Egor", "101", "Mid Steak (No blood)") {
		println(msg)
	}

	fmt.Println("\n--- Organizing Event ---")
	for _, msg := range facade.OrganizeEvent("Conference", "Projector", "201") {
		println(msg)
	}

	fmt.Println("\n--- Dining In ---")
	for _, msg := range facade.DineIn("Zhenis") {
		println(msg)
	}

	fmt.Println("\n--- Cancel & Request Cleaning ---")
	println(facade.CancelRoomBooking("Dilnaz"))
	println(facade.RequestRoomCleaning("101"))

	// components
	ceo := org.NewEmployee("Mad", "CEO", 0.1) // "200.000.000"
	ceoDeals := org.NewEmployee("?", "?", 200000000.0)

	engineering := org.NewDepartment("Engineering")
	sales := org.NewDepartment("Sales")

	nicolay := org.NewEmployee("Nicolay", "Developer", 800_000.0)
	zhenis := org.NewEmployee("Zhenis", "Developer", 900_000.0)
	sumaya := org.NewEmployee("Sumaya", "Sales Rep", 600_000.0)

	engineering.Add(nicolay)
	engineering.Add(zhenis)
	sales.Add(sumaya)

	company := org.NewDepartment("Company")
	company.Add(ceo)
	company.Add(ceoDeals)
	company.Add(engineering)
	company.Add(sales)

	fmt.Println("\n--- Company Structure ---")
	company.Display(0)

	fmt.Printf("\nTotal Budget: %.2f\n", company.GetBudget())
	fmt.Printf("Total Staff: %d\n", company.GetStaffCount())

	if found := company.Find("Sumaya"); found != nil {
		if emp, ok := found.(*org.Employee); ok {
			emp.SetSalary(650_000.0)
			fmt.Printf("Updated Sumaya's salary. New budget: %.2f\n", company.GetBudget())
		}
	}

	fmt.Println("\n--- All Employees in Company ---")
	for _, name := range company.ListAllEmployees() {
		println("-", name)
	}
}
