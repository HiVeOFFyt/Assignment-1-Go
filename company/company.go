package company

import (
	"fmt"
	"sort"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time #%d %s, salary: %.2f per month", e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time #%d %s, rate: %.2f per hour, hours: %.1f, pay: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked, e.HourlyRate*e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	ids := make([]uint64, 0, len(c.employees))
	for id := range c.employees {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		return ids[i] < ids[j]
	})
	for _, id := range ids {
		fmt.Println(c.employees[id].GetDetails())
	}
}

func RunDemo() {
	company := NewCompany()
	fullTime := FullTimeEmployee{ID: 1, Name: "Alice", MonthlySalary: 500000}
	partTime := PartTimeEmployee{ID: 2, Name: "Bob", HourlyRate: 2500, HoursWorked: 40}
	duplicate := FullTimeEmployee{ID: 1, Name: "Carol", MonthlySalary: 450000}

	fmt.Println("\n--- Company ---")
	if err := company.AddEmployee(fullTime.ID, fullTime); err != nil {
		fmt.Println("Error:", err)
	}
	if err := company.AddEmployee(partTime.ID, partTime); err != nil {
		fmt.Println("Error:", err)
	}
	// This ID is already taken, so AddEmployee returns an error.
	if err := company.AddEmployee(duplicate.ID, duplicate); err != nil {
		fmt.Println("Error:", err)
	}
	company.ListEmployees()
}
