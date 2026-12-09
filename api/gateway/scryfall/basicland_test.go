package scryfall

import "testing"

func TestIsBasicLandOracleName(t *testing.T) {
	basicCards := []string{
		"Plains",
		"  Island  ",
		"Wastes",
		"Snow-Covered Forest",
	}
	for _, card := range basicCards {
		if !IsBasicLandOracleName(card) {
			t.Fatalf("expected basic land for %q", card)
		}
	}

	nonBasicCards := []string{"Lightning Bolt", ""}
	for _, card := range nonBasicCards {
		if IsBasicLandOracleName(card) {
			t.Fatalf("expected non-basic for %q", card)
		}
	}
}