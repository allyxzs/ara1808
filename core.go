package main

import (
	"fmt"
	"math"
)

// EV Charging Trip Planner core: leg-by-leg battery simulation.
// Charging uses 82% of rated power to account for the taper.

type Input struct {
	DistanceKm         float64 `json:"distance_km"`
	BatteryKwh         float64 `json:"battery_kwh"`
	ConsumptionKwh100  float64 `json:"consumption_kwh_100km"`
	StartSoc           float64 `json:"start_soc"`
	MinSoc             float64 `json:"min_soc"`
	TargetSoc          float64 `json:"target_soc"`
	ChargePowerKw      float64 `json:"charge_power_kw"`
	PricePerKwh        float64 `json:"price_per_kwh"`
	AvgSpeedKmh        float64 `json:"avg_speed_kmh"`
}

type Stop struct {
	AtKm      float64 `json:"at_km"`
	FromSoc   float64 `json:"from_soc"`
	ToSoc     float64 `json:"to_soc"`
	ChargeMin float64 `json:"charge_min"`
	Kwh       float64 `json:"kwh"`
}

type Result struct {
	StartSoc       float64 `json:"start_soc"`
	Stops          []Stop  `json:"stops"`
	ArrivalSoc     float64 `json:"arrival_soc"`
	EnergyKwh      float64 `json:"energy_kwh"`
	ChargedKwh     float64 `json:"charged_kwh"`
	ChargingCost   float64 `json:"charging_cost"`
	ChargeMinTotal float64 `json:"charge_min_total"`
	DriveTimeH     float64 `json:"drive_time_h"`
	TotalTimeH     float64 `json:"total_time_h"`
	AvoidedCO2Kg   float64 `json:"avoided_co2_kg"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func Compute(in Input) (Result, error) {
	if in.DistanceKm <= 0 || in.BatteryKwh <= 0 || in.ConsumptionKwh100 <= 0 ||
		in.ChargePowerKw <= 0 || in.AvgSpeedKmh <= 0 {
		return Result{}, fmt.Errorf("distance, battery, consumption, charge power and speed must be positive")
	}
	if in.MinSoc < 0 || in.TargetSoc <= in.MinSoc || in.TargetSoc > 100 ||
		in.StartSoc <= in.MinSoc || in.StartSoc > 100 {
		return Result{}, fmt.Errorf("need min_soc < start_soc and min_soc < target_soc <= 100")
	}
	if in.PricePerKwh < 0 {
		return Result{}, fmt.Errorf("price_per_kwh cannot be negative")
	}
	perKm := in.ConsumptionKwh100 / 100
	remaining := in.DistanceKm
	soc := in.StartSoc
	atKm := 0.0
	stops := []Stop{}
	charged, chargeMin := 0.0, 0.0
	for {
		rangeKm := in.BatteryKwh * (soc - in.MinSoc) / 100 / perKm
		if remaining <= rangeKm {
			soc -= remaining * perKm / in.BatteryKwh * 100
			break
		}
		atKm += rangeKm
		remaining -= rangeKm
		kwh := in.BatteryKwh * (in.TargetSoc - in.MinSoc) / 100
		minutes := kwh / (in.ChargePowerKw * 0.82) * 60
		stops = append(stops, Stop{AtKm: round2(atKm), FromSoc: in.MinSoc,
			ToSoc: in.TargetSoc, ChargeMin: round2(minutes), Kwh: round2(kwh)})
		charged += kwh
		chargeMin += minutes
		soc = in.TargetSoc
		if len(stops) > 200 {
			return Result{}, fmt.Errorf("trip needs too many stops; check the inputs")
		}
	}
	driveH := in.DistanceKm / in.AvgSpeedKmh
	return Result{
		StartSoc: in.StartSoc, Stops: stops, ArrivalSoc: round2(soc),
		EnergyKwh: round2(in.DistanceKm * perKm), ChargedKwh: round2(charged),
		ChargingCost: round2(charged * in.PricePerKwh),
		ChargeMinTotal: round2(chargeMin), DriveTimeH: round2(driveH),
		TotalTimeH: round2(driveH + chargeMin/60),
		AvoidedCO2Kg: round2(in.DistanceKm * 0.171),
	}, nil
}

func DemoInput() Input {
	return Input{DistanceKm: 640, BatteryKwh: 62, ConsumptionKwh100: 17.5,
		StartSoc: 90, MinSoc: 10, TargetSoc: 80, ChargePowerKw: 120,
		PricePerKwh: 0.45, AvgSpeedKmh: 95}
}

func DemoText(lang string) string {
	headers := map[string]string{
		"en": "ARA 1808 EV Charging Trip Planner — demo (640 km, 62 kWh)",
		"pt": "ARA 1808 EV Charging Trip Planner — demo (640 km, 62 kWh)",
		"es": "ARA 1808 EV Charging Trip Planner — demo (640 km, 62 kWh)",
	}
	res, _ := Compute(DemoInput())
	out := headers[lang] + "\n"
	out += fmt.Sprintf("start %.0f%% -> %d charging stops -> arrival %.1f%%\n",
		res.StartSoc, len(res.Stops), res.ArrivalSoc)
	for _, s := range res.Stops {
		out += fmt.Sprintf("stop at km %.0f: charge %.0f%% -> %.0f%% in %.0f min (%.1f kWh)\n",
			s.AtKm, s.FromSoc, s.ToSoc, s.ChargeMin, s.Kwh)
	}
	out += fmt.Sprintf("energy %.1f kWh, charging cost $%.2f, total time %.1f h\n",
		res.EnergyKwh, res.ChargingCost, res.TotalTimeH)
	return out
}

func ChartBars() []Bar {
	res, _ := Compute(DemoInput())
	bars := []Bar{{Label: "start", Value: res.StartSoc, Display: fmt.Sprintf("%.0f%%", res.StartSoc)}}
	for i, s := range res.Stops {
		bars = append(bars, Bar{Label: fmt.Sprintf("stop %d", i+1), Value: s.ToSoc,
			Display: fmt.Sprintf("%.0f%%", s.ToSoc)})
	}
	bars = append(bars, Bar{Label: "arrival", Value: res.ArrivalSoc,
		Display: fmt.Sprintf("%.0f%%", res.ArrivalSoc)})
	return bars
}
