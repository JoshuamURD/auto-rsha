package models

import (
	"fmt"
	"time"
)

type StatutoryDeclaration struct {
	OathTakerName string
	Position      string
	Relationship  string
	WitnessName   string
	RSHASentDate  time.Time
}

// Validate checks the basic invariants for a statutory declaration.
func (s StatutoryDeclaration) Validate() []error {
	var errs []error

	if s.OathTakerName == "" {
		errs = append(errs, fmt.Errorf("statutory declaration oath taker name is required"))
	}
	if s.Position == "" {
		errs = append(errs, fmt.Errorf("statutory declaration position is required"))
	}
	if s.Relationship == "" {
		errs = append(errs, fmt.Errorf("statutory declaration relationship is required"))
	}
	if s.WitnessName == "" {
		errs = append(errs, fmt.Errorf("statutory declaration witness name is required"))
	}
	if s.RSHASentDate.IsZero() {
		errs = append(errs, fmt.Errorf("RSHA sent date is required"))
	}

	return errs
}
