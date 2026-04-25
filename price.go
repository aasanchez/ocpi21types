package ocpi21types

// Price represents a monetary amount as defined in OCPI 2.1.1.
// ExclVat is required; InclVat is optional.
type Price struct {
	ExclVat float64  `json:"excl_vat"`
	InclVat *float64 `json:"incl_vat,omitempty"`
}

// NewPrice creates a Price with a value excluding VAT.
func NewPrice(exclVat float64) Price {
	return Price{ExclVat: exclVat}
}

// NewPriceWithVat creates a Price with both excl. and incl. VAT values.
func NewPriceWithVat(exclVat, inclVat float64) Price {
	v := inclVat
	return Price{ExclVat: exclVat, InclVat: &v}
}
