package models

import (
	"fmt"
	"time"
)

// NTP represents a native title party
type NTP struct {
	Name           string
	Determined     bool
	Date           time.Time
	Representative Representative
}

// Validate checks the basic invariants for a native title party.
func (n NTP) Validate() []error {
	var errs []error

	if n.Name == "" {
		errs = append(errs, fmt.Errorf("native title party name is required"))
	}

	// If the party is determined, a determination date should be present.
	if n.Determined && n.Date.IsZero() {
		errs = append(errs, fmt.Errorf("native title party determination date is required when determined is true"))
	}

	if repErrs := n.Representative.Validate("native title representative"); len(repErrs) > 0 {
		errs = append(errs, repErrs...)
	}

	return errs
}
