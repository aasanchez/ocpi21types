package ocpi21types

// EnergySourceCategory identifies the source category of energy.
type EnergySourceCategory string

const (
	EnergySourceCategoryNuclear       EnergySourceCategory = "NUCLEAR"
	EnergySourceCategoryGeneralFossil EnergySourceCategory = "GENERAL_FOSSIL"
	EnergySourceCategoryCoal          EnergySourceCategory = "COAL"
	EnergySourceCategoryGas           EnergySourceCategory = "GAS"
	EnergySourceCategoryGeneralGreen  EnergySourceCategory = "GENERAL_GREEN"
	EnergySourceCategorySolar         EnergySourceCategory = "SOLAR"
	EnergySourceCategoryWind          EnergySourceCategory = "WIND"
	EnergySourceCategoryWater         EnergySourceCategory = "WATER"
)

// EnvironmentalImpactCategory identifies the type of environmental impact.
type EnvironmentalImpactCategory string

const (
	EnvironmentalImpactCarbonDioxide EnvironmentalImpactCategory = "CARBON_DIOXIDE"
	EnvironmentalImpactNuclearWaste  EnvironmentalImpactCategory = "NUCLEAR_WASTE"
)

// EnergySource represents the percentage share of a particular energy source.
type EnergySource struct {
	Source     EnergySourceCategory `json:"source"`
	Percentage float64              `json:"percentage"`
}

// EnvironmentalImpact represents the amount of a specific environmental impact.
type EnvironmentalImpact struct {
	Category EnvironmentalImpactCategory `json:"category"`
	Amount   float64                     `json:"amount"`
}

// EnergyMix contains information about the energy sources used for charging
// at a location or in a tariff.
type EnergyMix struct {
	IsGreenEnergy       bool                  `json:"is_green_energy"`
	EnergySources       []EnergySource        `json:"energy_sources,omitempty"`
	EnvironImpact       []EnvironmentalImpact `json:"environ_impact,omitempty"`
	SupplierName        *string               `json:"supplier_name,omitempty"`
	EnergyProductName   *string               `json:"energy_product_name,omitempty"`
}
