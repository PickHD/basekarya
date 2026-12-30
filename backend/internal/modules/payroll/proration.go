package payroll

import (
	"math"
	"time"

	"basekarya-backend/internal/modules/user"
)

// workedDays counts the calendar days of the payroll month between the employee's join date and
// last working date, both included. It is 0 when the employee did not work in that month.
func workedDays(emp user.Employee, period time.Time) (worked, total int) {
	total = time.Date(period.Year(), period.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	first, last := 1, total
	if emp.JoinDate != nil {
		switch months := monthsBetween(period, *emp.JoinDate); {
		case months > 0:
			return 0, total
		case months == 0:
			first = emp.JoinDate.Day()
		}
	}
	if emp.LastWorkingDate != nil {
		switch months := monthsBetween(period, *emp.LastWorkingDate); {
		case months < 0:
			return 0, total
		case months == 0:
			last = emp.LastWorkingDate.Day()
		}
	}
	return max(last-first+1, 0), total
}

// monthsBetween is negative when the month of to is before the month of from.
func monthsBetween(from, to time.Time) int {
	return (to.Year()-from.Year())*12 + int(to.Month()) - int(from.Month())
}

// prorate returns the part of a monthly amount for the days worked, in whole rupiah.
func prorate(amount float64, worked, total int) float64 {
	if worked == total {
		return amount
	}
	return math.Round(amount * float64(worked) / float64(total))
}

// firstMonth is the first month of the year in which the employee can have a payroll.
func firstMonth(emp user.Employee, year int) int {
	if emp.JoinDate != nil && emp.JoinDate.Year() == year {
		return int(emp.JoinDate.Month())
	}
	return 1
}
