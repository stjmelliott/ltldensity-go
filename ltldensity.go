package ltldensity

import (
	"errors"
	"math"
)

// ShipmentInput defines handling-unit dimensions and stacking behavior for LTL classification.
type ShipmentInput struct {
	WeightPerUnitLbs float64
	LengthIn         float64
	WidthIn          float64
	HeightIn         float64
	HandlingUnits    int
	Stackable        bool
}

// ClassificationResult summarizes both legacy 18-tier and July 2025 NMFC Docket 2025-1
// classes, +2 inch overhang W&I reclass impact, and Linear Foot Rule exposure.
type ClassificationResult struct {
	TotalWeightLbs          float64 `json:"total_weight_lbs"`
	TotalCubicFeet          float64 `json:"total_cubic_feet"`
	DensityPCF              float64 `json:"density_pcf"`
	Standard18TierClass     float64 `json:"standard_18_tier_class"`
	NMFCDocket2025Class     float64 `json:"nmfc_docket_2025_1_class"`
	ClassDelta2025          float64 `json:"class_delta_2025"`
	Overhang2InDensityPCF   float64 `json:"overhang_2in_density_pcf"`
	Overhang2InDocketClass  float64 `json:"overhang_2in_docket_2025_class"`
	OverhangReclassRisk     bool    `json:"overhang_reclass_risk"`
	TrailerLinearFeet       float64 `json:"trailer_linear_feet"`
	LinearFootRuleTriggered bool    `json:"linear_foot_rule_triggered"`
}

type tier struct {
	minPCF float64
	class  float64
}

// Standard 18-tier NMFC density table.
var standard18Tiers = []tier{
	{50, 50}, {35, 55}, {30, 60}, {22.5, 65}, {15, 70}, {13.5, 77.5},
	{12, 85}, {10.5, 92.5}, {9, 100}, {8, 110}, {7, 125}, {6, 150},
	{5, 175}, {4, 200}, {3, 250}, {2, 300}, {1, 400}, {0, 500},
}

// July 2025 NMFC Docket 2025-1 13-subprovision full-scale density table.
var docket2025Tiers = []tier{
	{50, 50}, {35, 55}, {30, 60}, {22.5, 65}, {15, 70}, {12, 77.5},
	{10.5, 85}, {9, 92.5}, {8, 100}, {6, 125}, {4, 150}, {2, 250}, {0, 400},
}

func round2(v float64) float64 {
	return math.Round(v*100.0) / 100.0
}

func lookupClass(pcf float64, table []tier) float64 {
	for _, t := range table {
		if pcf >= t.minPCF {
			return t.class
		}
	}
	return table[len(table)-1].class
}

// Classify computes PCF density, standard 18-tier class, July 2025 NMFC Docket 2025-1
// 13-tier class, +2 inch W&I overhang sensitivity, and trailer linear feet.
func Classify(in ShipmentInput) (ClassificationResult, error) {
	if in.WeightPerUnitLbs <= 0 || in.LengthIn <= 0 || in.WidthIn <= 0 || in.HeightIn <= 0 || in.HandlingUnits < 1 {
		return ClassificationResult{}, errors.New("weight, dimensions, and handling units must be positive")
	}

	units := float64(in.HandlingUnits)
	totalWt := in.WeightPerUnitLbs * units
	cuFt := ((in.LengthIn * in.WidthIn * in.HeightIn) / 1728.0) * units
	pcf := totalWt / cuFt

	stdClass := lookupClass(pcf, standard18Tiers)
	d2025Class := lookupClass(pcf, docket2025Tiers)

	// Simulate +2 inch laser dimensioner overhang on length and width (W&I audit risk)
	ohCuFt := (((in.LengthIn + 2.0) * (in.WidthIn + 2.0) * in.HeightIn) / 1728.0) * units
	ohPCF := totalWt / ohCuFt
	ohClass := lookupClass(ohPCF, docket2025Tiers)

	// Trailer linear feet (standard 96-102 inch wide dry van: 2 pallets side-by-side if width <= 48 in)
	effectiveUnits := units
	if in.Stackable && in.HeightIn <= 48.0 {
		effectiveUnits = math.Ceil(units / 2.0)
	}
	spotsPerRow := 1.0
	if in.WidthIn <= 48.0 {
		spotsPerRow = 2.0
	}
	rows := math.Ceil(effectiveUnits / spotsPerRow)
	linearFeet := (rows * in.LengthIn) / 12.0

	// Common carrier Linear Foot Rule triggers at >= 12 linear feet (or >= 10 ft when < 750 lbs/ft)
	lfr := linearFeet >= 12.0 || (linearFeet >= 10.0 && (totalWt/linearFeet) < 750.0)

	return ClassificationResult{
		TotalWeightLbs:          round2(totalWt),
		TotalCubicFeet:          round2(cuFt),
		DensityPCF:              round2(pcf),
		Standard18TierClass:     stdClass,
		NMFCDocket2025Class:     d2025Class,
		ClassDelta2025:          d2025Class - stdClass,
		Overhang2InDensityPCF:   round2(ohPCF),
		Overhang2InDocketClass:  ohClass,
		OverhangReclassRisk:     ohClass > d2025Class || in.LengthIn > 48 || in.WidthIn > 48 || in.HeightIn > 84,
		TrailerLinearFeet:       round2(linearFeet),
		LinearFootRuleTriggered: lfr,
	}, nil
}
