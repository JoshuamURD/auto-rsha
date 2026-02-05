package controller

// Generator describes a service which generates documents
type Generator interface {
	Generate(data ...any) ([]byte, error)
}
