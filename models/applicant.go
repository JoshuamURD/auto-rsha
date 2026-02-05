package models

import "fmt"

type Applicant struct {
	Name           string
	ACN            int
	Tenements      []Tenement
	Representative Representative
}

// Validate checks basic invariants for an Applicant.
// It deliberately keeps the rules simple for now and can be extended
// as business requirements evolve.
func (a Applicant) Validate() []error {
	var errs []error

	if a.Name == "" {
		errs = append(errs, fmt.Errorf("applicant name is required"))
	}
	if a.ACN <= 999999999 || a.ACN >= 10000000000 {
		errs = append(errs, fmt.Errorf("applicant ACN must be a 9 digit number"))
	}
	if len(a.Tenements) == 0 {
		errs = append(errs, fmt.Errorf("at least one tenement is required"))
	}
	if repErrs := a.Representative.Validate("applicant representative"); len(repErrs) > 0 {
		errs = append(errs, repErrs...)
	}

	return errs
}
