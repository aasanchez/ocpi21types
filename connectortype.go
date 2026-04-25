package ocpi21types

// ConnectorType identifies the physical connector standard at a charging point.
type ConnectorType string

const (
	ConnectorTypeCHAdeMO            ConnectorType = "CHADEMO"
	ConnectorTypeDomesticA          ConnectorType = "DOMESTIC_A"
	ConnectorTypeDomesticB          ConnectorType = "DOMESTIC_B"
	ConnectorTypeDomesticC          ConnectorType = "DOMESTIC_C"
	ConnectorTypeDomesticD          ConnectorType = "DOMESTIC_D"
	ConnectorTypeDomesticE          ConnectorType = "DOMESTIC_E"
	ConnectorTypeDomesticF          ConnectorType = "DOMESTIC_F"
	ConnectorTypeDomesticG          ConnectorType = "DOMESTIC_G"
	ConnectorTypeDomesticH          ConnectorType = "DOMESTIC_H"
	ConnectorTypeDomesticI          ConnectorType = "DOMESTIC_I"
	ConnectorTypeDomesticJ          ConnectorType = "DOMESTIC_J"
	ConnectorTypeDomesticK          ConnectorType = "DOMESTIC_K"
	ConnectorTypeDomesticL          ConnectorType = "DOMESTIC_L"
	ConnectorTypeIEC60309Single16   ConnectorType = "IEC_60309_2_single_16"
	ConnectorTypeIEC60309Three16    ConnectorType = "IEC_60309_2_three_16"
	ConnectorTypeIEC60309Three32    ConnectorType = "IEC_60309_2_three_32"
	ConnectorTypeIEC60309Three64    ConnectorType = "IEC_60309_2_three_64"
	ConnectorTypeIEC62196T1         ConnectorType = "IEC_62196_T1"
	ConnectorTypeIEC62196T1Combo    ConnectorType = "IEC_62196_T1_COMBO"
	ConnectorTypeIEC62196T2         ConnectorType = "IEC_62196_T2"
	ConnectorTypeIEC62196T2Combo    ConnectorType = "IEC_62196_T2_COMBO"
	ConnectorTypeIEC62196T3A        ConnectorType = "IEC_62196_T3A"
	ConnectorTypeIEC62196T3C        ConnectorType = "IEC_62196_T3C"
	ConnectorTypeTeslaR             ConnectorType = "TESLA_R"
	ConnectorTypeTeslaS             ConnectorType = "TESLA_S"
	ConnectorTypePantographBottomUp ConnectorType = "PANTOGRAPH_BOTTOM_UP"
	ConnectorTypePantographTopDown  ConnectorType = "PANTOGRAPH_TOP_DOWN"
	ConnectorTypeOther1Phase        ConnectorType = "OTHER_1_PHASE"
	ConnectorTypeOther3Phase        ConnectorType = "OTHER_3_PHASE"
	ConnectorTypeUnknown            ConnectorType = "UNKNOWN"
)
