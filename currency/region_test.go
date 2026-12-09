package currency

import (
	"testing"

	"golang.org/x/text/language"
)

func TestRegionCodeMatchesParse(t *testing.T) {
	for i := range regionData {
		hi := byte(regionData[i].region >> 8)
		lo := byte(regionData[i].region)
		want := language.MustParseRegion(string([]byte{hi, lo}))
		if got := regionData[i].Region(); got != want {
			t.Fatalf("row %d: Region() = %q, MustParseRegion(%c%c) = %q", i, got, hi, lo, want)
		}
	}
}
