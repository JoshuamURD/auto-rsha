package controller

import (
	"encoding/json"
	"net/http"
	"net/url"

	"joshuamURD/autorsha/forms"
)

type RSHAFormController struct {
	Templates struct {
		Index func(errors []string) Renderer
	}
	Services struct {
		RSHAGenerator  Generator
		StatDec        Generator
		CoveringLetter Generator
	}
}

const rshaErrorCookieName = "rsha_errors"

// Show the RSHA form
func (rs *RSHAFormController) RSHA(w http.ResponseWriter, r *http.Request) {
	// Pull any validation errors from the flash cookie and pass them via context
	var messages []string
	if c, err := r.Cookie(rshaErrorCookieName); err == nil {
		if decoded, err := url.QueryUnescape(c.Value); err == nil {
			var fromCookie []string
			if unmarshalErr := json.Unmarshal([]byte(decoded), &fromCookie); unmarshalErr == nil {
				messages = fromCookie
			}
		}

		// Clear the cookie so errors are only shown once
		http.SetCookie(w, &http.Cookie{
			Name:   rshaErrorCookieName,
			Value:  "",
			Path:   "/",
			MaxAge: -1,
		})
	}

	if messages == nil {
		messages = []string{}
	}

	var renderer Renderer
	if rs.Templates.Index != nil {
		renderer = rs.Templates.Index(messages)
	} else {
		http.Error(w, "RSHA index template not configured", http.StatusInternalServerError)
		return
	}

	if err := renderer.Render(r.Context(), w); err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
}

// ProcessRSHA processes a request for generating an RSHA
func (rs *RSHAFormController) ProcessRSHA(w http.ResponseWriter, r *http.Request) {
	req, err := forms.ParseRSHARequest(r)
	if err != nil {
		rs.redirectWithErrors(w, r, []string{"We couldn't read your form submission. Please try again."})
		return
	}

	ctx, validationErrs := req.ToDomainContext()
	if len(validationErrs) > 0 {
		var messages []string
		for _, verr := range validationErrs {
			if verr == nil {
				continue
			}
			messages = append(messages, verr.Error())
		}

		if len(messages) == 0 {
			messages = []string{"Your submission is invalid. Please review the form and try again."}
		}

		rs.redirectWithErrors(w, r, messages)
		return
	}

	if rs.Services.RSHAGenerator == nil {
		http.Error(w, "RSHA generator not configured", http.StatusInternalServerError)
		return
	}

	// Generate the RSHA artefact(s) from the validated domain context.
	doc, err := rs.Services.RSHAGenerator.Generate(ctx)
	if err != nil {
		http.Error(w, "failed to generate RSHA document", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(doc); err != nil {
		// At this point there's not much we can do; the connection may be gone.
		return
	}
}

// redirectWithErrors stores validation errors in a short-lived cookie and
// redirects the user back to the main RSHA page, where the errors are shown.
func (rs *RSHAFormController) redirectWithErrors(w http.ResponseWriter, r *http.Request, messages []string) {
	if len(messages) == 0 {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	payload, err := json.Marshal(messages)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusUnprocessableEntity)
		return
	}

	encoded := url.QueryEscape(string(payload))

	http.SetCookie(w, &http.Cookie{
		Name:  rshaErrorCookieName,
		Value: encoded,
		Path:  "/",
		// Short-lived cookie; will be cleared on next page view.
		MaxAge: 300,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
