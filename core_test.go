package main

import (
	"math"
	"testing"
)

func TestDemoTrip(t *testing.T) {
	res, err := Compute(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Stops) != 2 {
		t.Fatalf("want 2 stops, got %d (%+v)", len(res.Stops), res.Stops)
	}
	if math.Abs(res.Stops[0].AtKm-283.43) > 0.5 {
		t.Fatalf("first stop at %.1f km", res.Stops[0].AtKm)
	}
	if math.Abs(res.ArrivalSoc-49.2) > 0.3 {
		t.Fatalf("arrival soc %.1f", res.ArrivalSoc)
	}
	if math.Abs(res.ChargingCost-39.06) > 0.05 {
		t.Fatalf("charging cost %.2f", res.ChargingCost)
	}
}

func TestShortTripNoStops(t *testing.T) {
	in := DemoInput()
	in.DistanceKm = 100
	res, err := Compute(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Stops) != 0 || res.ChargingCost != 0 {
		t.Fatalf("short trip should not stop: %+v", res)
	}
}

func TestValidation(t *testing.T) {
	in := DemoInput()
	in.TargetSoc = 5
	if _, err := Compute(in); err == nil {
		t.Fatal("target below min must fail")
	}
}
