package controller

import "net/http"

// A request object that provides validation
type Request interface {
	Validate(r *http.Request) error
}
