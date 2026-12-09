package scryfall

import "strings"

var basicLandOracleNames = map[string]struct{}{
	"plains":                {},
	"island":                 {},
	"swamp":                  {},
	"mountain":               {},
	"forest":                 {},
	"wastes":                 {},
	"snow-covered plains":    {},
	"snow-covered island":    {},
	"snow-covered swamp":     {},
	"snow-covered mountain":  {},
	"snow-covered forest":    {},
}

// IsBasicLandOracleName reports whether name is the oracle name of a basic land.
func IsBasicLandOracleName(name string) bool {
	_, ok := basicLandOracleNames[strings.ToLower(strings.TrimSpace(name))]
	return ok
}