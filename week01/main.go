package main

import (
	"fmt"
	"loanapp/loan"
)

func main() {
	defer fmt.Println("done (deferred 1)")
	defer fmt.Println("closing report (deferred 2)")

	periods := []int{14, 0, -3, 45}
	for i, days := range periods {
		ok, msg := loan.ValidatePeriod(days)
		fmt.Printf("%d) %3d days -> valid = %t (%s)\n", i+1, days, ok, msg)
	}

	reader := "guest"
	switch reader {
	case "student":
		fmt.Println("limit: 14 days")
	case "teacher":
		fmt.Println("limit: 30 days")
	default:
		fmt.Println("limit: 7 days")
	}

	memberships := []int{6, 0, -12, 15}
	for i, months := range memberships {
		ok, msg := loan.ValidateMembership(months)
		fmt.Printf("%d) %3d months -> valid = %t (%s)\n", i+1, months, ok, msg)
	}

	visitors := []string{"member", "guest", "paid"}
	for _, visitor := range visitors {
		switch visitor {
		case "member":
			fmt.Println("allowed within membership period")
		case "paid":
			fmt.Println("allowed for paid visits")
		case "guest":
			fmt.Println("not allowed until paid")
		}
	}
}
