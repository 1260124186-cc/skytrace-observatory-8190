package execution

import "math"

type QualityReading struct {
	Transparency float64 `json:"transparency"`
	Seeing       float64 `json:"seeing"`
	Wind         float64 `json:"wind"`
	Humidity     float64 `json:"humidity"`
}

func (q QualityReading) Validate() bool {
	return q.Transparency >= 0 && q.Transparency <= 1 && q.Seeing > 0 && q.Seeing <= 10 && q.Wind >= 0 && q.Wind <= 80 && q.Humidity >= 0 && q.Humidity <= 100
}
func (q QualityReading) Score() float64 {
	if !q.Validate() {
		return 0
	}
	seeing := 1 - math.Min(q.Seeing, 5)/5
	wind := 1 - math.Min(q.Wind, 40)/40
	humidity := 1 - q.Humidity/100
	score := q.Transparency*0.45 + seeing*0.25 + wind*0.15 + humidity*0.15
	return math.Round(score*100) / 100
}
func (q QualityReading) IsSafe() bool   { return q.Validate() && q.Wind < 35 && q.Humidity < 90 }
func (q QualityReading) IsUsable() bool { return q.IsSafe() && q.Score() >= 0.45 }
func (q QualityReading) Label() string {
	if q.IsUsable() {
		return "usable"
	}
	if q.IsSafe() {
		return "limited"
	}
	return "unsafe"
}
func AverageQuality(readings []QualityReading) QualityReading {
	if len(readings) == 0 {
		return QualityReading{}
	}
	total := QualityReading{}
	for _, reading := range readings {
		total.Transparency += reading.Transparency
		total.Seeing += reading.Seeing
		total.Wind += reading.Wind
		total.Humidity += reading.Humidity
	}
	n := float64(len(readings))
	return QualityReading{Transparency: total.Transparency / n, Seeing: total.Seeing / n, Wind: total.Wind / n, Humidity: total.Humidity / n}
}
func BestQuality(readings []QualityReading) QualityReading {
	best := QualityReading{}
	bestScore := -1.0
	for _, reading := range readings {
		if reading.Score() > bestScore {
			best = reading
			bestScore = reading.Score()
		}
	}
	return best
}
