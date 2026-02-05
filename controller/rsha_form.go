package controller

import "net/http"

type RSHAForm struct {
	Templates map[string]Template
	Request   map[string]Request
}

func (R *RSHAForm) RSHA(w http.ResponseWriter, r *http.Request) {

}
