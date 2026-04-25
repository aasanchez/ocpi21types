package ocpi21types

// TariffType indicates the intended use of a tariff.
type TariffType string

const (
	// TariffTypeAdHocPayment is a tariff for drivers paying without a contract.
	TariffTypeAdHocPayment TariffType = "AD_HOC_PAYMENT"

	// TariffTypeProfileCheap is a tariff optimised for the lowest cost.
	TariffTypeProfileCheap TariffType = "PROFILE_CHEAP"

	// TariffTypeProfileFast is a tariff optimised for the fastest charge.
	TariffTypeProfileFast TariffType = "PROFILE_FAST"

	// TariffTypeProfileGreen is a tariff optimised for renewable energy use.
	TariffTypeProfileGreen TariffType = "PROFILE_GREEN"

	// TariffTypeRegular is the default tariff for contracted drivers.
	TariffTypeRegular TariffType = "REGULAR"
)
