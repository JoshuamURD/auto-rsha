package models

type Applicant struct {
	Name           string
	ACN            int
	Tenements      []Tenement
	Representative Representative
}
