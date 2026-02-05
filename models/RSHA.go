package models

import (
	"fmt"
	"io/fs"
)

type RSHA struct {
	Region   string
	Template *fs.FS
}

// RSHAContext aggregates the domain entities required to generate
// all RSHA-related documents.
type RSHAContext struct {
	Applicant Applicant
	NTP       NTP
	StatDec   StatutoryDeclaration
	RSHA      RSHA
}

// Validate checks the invariants for the aggregated context by delegating
// to the underlying entities.
func (c RSHAContext) Validate() []error {
	var errs []error

	if appErrs := c.Applicant.Validate(); len(appErrs) > 0 {
		errs = append(errs, appErrs...)
	}
	if ntpErrs := c.NTP.Validate(); len(ntpErrs) > 0 {
		errs = append(errs, ntpErrs...)
	}
	if sdErrs := c.StatDec.Validate(); len(sdErrs) > 0 {
		errs = append(errs, sdErrs...)
	}
	if c.RSHA.Region == "" {
		errs = append(errs, fmt.Errorf("region is required"))
	}

	return errs
}
