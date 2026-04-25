package ocpi21types

// RegularHours defines the opening hours for a specific weekday.
// Weekday is 1 = Monday … 7 = Sunday (ISO 8601).
// PeriodBegin and PeriodEnd are wall-clock times in "HH:MM" format.
type RegularHours struct {
	Weekday     int    `json:"weekday"`
	PeriodBegin string `json:"period_begin"`
	PeriodEnd   string `json:"period_end"`
}

// ExceptionalPeriod defines a single period that overrides the regular hours,
// either as an additional opening or an additional closing.
type ExceptionalPeriod struct {
	PeriodBegin DateTime `json:"period_begin"`
	PeriodEnd   DateTime `json:"period_end"`
}

// Hours defines the opening hours of a location or EVSE.
// If TwentyFourSeven is true, RegularHours should be omitted.
type Hours struct {
	TwentyFourSeven     bool                `json:"twentyfourseven"`
	RegularHours        []RegularHours      `json:"regular_hours,omitempty"`
	ExceptionalOpenings []ExceptionalPeriod `json:"exceptional_openings,omitempty"`
	ExceptionalClosings []ExceptionalPeriod `json:"exceptional_closings,omitempty"`
}
