package loan

import "fmt"

const MaxDays, GraceDays, LowRateUntil = 30, 3, 10
const RateLow, RateHigh, MaxFee = 100, 200, 3000

// ValidatePeriod reports whether a loan period is within the allowed range.
func ValidatePeriod(days int) (bool, string) {
	if days < 1 {
		return false, "a loan must last at least 1 day"
	}
	if days > MaxDays {
		return false, fmt.Sprintf("the maximum is %d days", MaxDays)
	}
	return true, ""
}

// LateFee calculates the capped fee for days past the grace period.
func LateFee(daysLate int) int {
	if daysLate <= GraceDays {
		return 0
	}
	fee := 0
	for day := GraceDays + 1; day <= daysLate; day++ {
		if day <= LowRateUntil {
			fee += RateLow
		} else {
			fee += RateHigh
		}
		if fee >= MaxFee {
			return MaxFee
		}
	}
	return fee
}
