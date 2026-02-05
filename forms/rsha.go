package forms

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"joshuamURD/autorsha/models"
)

// RSHARequest holds parsed form data from the RSHA form.
// It also provides a bridge from HTTP form data into the domain
// models used by generators.
type RSHARequest struct {
	// Applicant
	ApplicantName string
	ApplicantACN  int

	// Applicant representative
	RepresentativeName    string
	RepresentativeEmail   string
	RepresentativeAddress string

	// Tenements (one ID per line)
	TenementIDs []string

	// Native title party
	NTPName       string
	NTPDetermined bool
	NTPDate       time.Time
	NTPRepName    string
	NTPRepEmail   string
	NTPRepAddress string

	// Statutory declaration
	StatDecOathTakerName string
	StatDecPosition      string
	StatDecRelationship  string
	StatDecWitnessName   string
	StatDecRSHASentDate  time.Time

	// Region
	Region string
}

// ParseRSHARequest reads the form from r and returns a populated RSHARequest.
// It does not validate business rules, only performs basic type conversion.
// Returns an error only if r.ParseForm() fails.
func ParseRSHARequest(r *http.Request) (RSHARequest, error) {
	var rr RSHARequest

	if err := r.ParseForm(); err != nil {
		return rr, err
	}

	// Applicant
	rr.ApplicantName = strings.TrimSpace(r.FormValue("applicant_name"))
	if acnStr := strings.TrimSpace(r.FormValue("applicant_acn")); acnStr != "" {
		rr.ApplicantACN, _ = strconv.Atoi(acnStr)
	}

	// Applicant representative
	rr.RepresentativeName = strings.TrimSpace(r.FormValue("representative_name"))
	rr.RepresentativeEmail = strings.TrimSpace(r.FormValue("representative_email"))
	rr.RepresentativeAddress = strings.TrimSpace(r.FormValue("representative_address"))

	// Tenements
	tenementInput := strings.TrimSpace(r.FormValue("tenement_ids"))
	for _, line := range strings.Split(tenementInput, "\n") {
		id := strings.TrimSpace(line)
		if id != "" {
			rr.TenementIDs = append(rr.TenementIDs, id)
		}
	}

	// Native title party
	rr.NTPName = strings.TrimSpace(r.FormValue("ntp_name"))
	rr.NTPDetermined = r.FormValue("ntp_determined") == "true"
	if ntpDateStr := strings.TrimSpace(r.FormValue("ntp_date")); ntpDateStr != "" {
		rr.NTPDate, _ = time.Parse("2006-01-02", ntpDateStr)
	}
	rr.NTPRepName = strings.TrimSpace(r.FormValue("ntp_representative_name"))
	rr.NTPRepEmail = strings.TrimSpace(r.FormValue("ntp_representative_email"))
	rr.NTPRepAddress = strings.TrimSpace(r.FormValue("ntp_representative_address"))

	// Statutory declaration
	rr.StatDecOathTakerName = strings.TrimSpace(r.FormValue("stat_dec_oath_taker_name"))
	rr.StatDecPosition = strings.TrimSpace(r.FormValue("stat_dec_position"))
	rr.StatDecRelationship = strings.TrimSpace(r.FormValue("stat_dec_relationship"))
	rr.StatDecWitnessName = strings.TrimSpace(r.FormValue("stat_dec_witness_name"))
	if statDecDateStr := strings.TrimSpace(r.FormValue("stat_dec_rsha_sent_date")); statDecDateStr != "" {
		rr.StatDecRSHASentDate, _ = time.Parse("2006-01-02", statDecDateStr)
	}

	// Region
	rr.Region = strings.TrimSpace(r.FormValue("region"))

	return rr, nil
}

// ToDomainContext converts the parsed request data into the domain
// RSHAContext and runs model-level validation.
func (rr RSHARequest) ToDomainContext() (models.RSHAContext, []error) {
	var errs []error

	// Tenements
	var tenements []models.Tenement
	for _, id := range rr.TenementIDs {
		if id == "" {
			continue
		}
		tenements = append(tenements, models.Tenement{ID: id})
	}

	// Applicant representative
	appRep := models.Representative{
		Name:    rr.RepresentativeName,
		Email:   rr.RepresentativeEmail,
		Address: rr.RepresentativeAddress,
	}

	// Applicant
	applicant := models.Applicant{
		Name:           rr.ApplicantName,
		ACN:            rr.ApplicantACN,
		Tenements:      tenements,
		Representative: appRep,
	}

	// Native title party representative
	ntpRep := models.Representative{
		Name:    rr.NTPRepName,
		Email:   rr.NTPRepEmail,
		Address: rr.NTPRepAddress,
	}

	// Native title party
	ntp := models.NTP{
		Name:           rr.NTPName,
		Determined:     rr.NTPDetermined,
		Date:           rr.NTPDate,
		Representative: ntpRep,
	}

	// Statutory declaration
	statDec := models.StatutoryDeclaration{
		OathTakerName: rr.StatDecOathTakerName,
		Position:      rr.StatDecPosition,
		Relationship:  rr.StatDecRelationship,
		WitnessName:   rr.StatDecWitnessName,
		RSHASentDate:  rr.StatDecRSHASentDate,
	}

	ctx := models.RSHAContext{
		Applicant: applicant,
		NTP:       ntp,
		StatDec:   statDec,
		RSHA: models.RSHA{
			Region: rr.Region,
		},
	}

	if vErrs := ctx.Validate(); len(vErrs) > 0 {
		errs = append(errs, vErrs...)
	}

	return ctx, errs
}
