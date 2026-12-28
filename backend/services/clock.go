package services

import "time"

// WIB is fixed so dates stay correct on servers that run in UTC or lack tzdata.
var WIB = time.FixedZone("WIB", 7*60*60)

const DateLayout = "2006-01-02"

func Today() string { return time.Now().In(WIB).Format(DateLayout) }

func ValidDate(value string) bool {
	_, err := time.Parse(DateLayout, value)
	return err == nil
}
