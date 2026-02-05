package models

import "fmt"

type Representative struct {
	Name    string
	Email   string
	Address string
}

// Validate checks that a representative has the minimum required details.
// The role parameter is used to provide more context in error messages,
// e.g. "applicant representative" or "native title representative".
func (r Representative) Validate(role string) []error {
	var errs []error

	if r.Name == "" {
		errs = append(errs, fmt.Errorf("%s name is required", role))
	}
	if r.Email == "" {
		errs = append(errs, fmt.Errorf("%s email is required", role))
	}
	if r.Address == "" {
		errs = append(errs, fmt.Errorf("%s address is required", role))
	}

	return errs
}
