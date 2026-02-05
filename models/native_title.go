package models

import "time"

// NTP represents a native title party
type NTP struct {
	Name           string
	Determined     bool
	Date           time.Time
	Representative Representative
}
