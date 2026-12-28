package handlers

import "testing"

func TestParseTransportListingPriceUnit(t *testing.T) {
	for in, ok := range map[string]bool{"": true, "seat": true, "vehicle": true, "kg": false} {
		got, err := (&Handlers{}).parseTransportListingReq(transportListingReq{PriceUnit: in})
		if (err == nil) != ok {
			t.Errorf("%q: err = %v, want ok = %v", in, err, ok)
			continue
		}
		if ok && got.PriceUnit != in {
			t.Errorf("%q: got %q", in, got.PriceUnit)
		}
	}
}
