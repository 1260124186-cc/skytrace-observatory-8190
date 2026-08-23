package domain

import (
	"fmt"
	"math"
)

type Coordinates struct {
	RightAscension float64 `json:"right_ascension"`
	Declination    float64 `json:"declination"`
}

func NewCoordinates(ra, dec float64) Coordinates {
	return Coordinates{RightAscension: ra, Declination: dec}
}
func (c Coordinates) Validate() error {
	if math.IsInf(c.RightAscension, 0) || math.IsNaN(c.RightAscension) {
		return Invalid("right ascension", "must be finite")
	}
	if math.IsInf(c.Declination, 0) || math.IsNaN(c.Declination) {
		return Invalid("declination", "must be finite")
	}
	if c.RightAscension < 0 || c.RightAscension >= 360 {
		return Invalid("right ascension", "must wrap within a day")
	}
	if c.Declination < -90 || c.Declination > 90 {
		return Invalid("declination", "must be visible from a pole")
	}
	return nil
}
func (c Coordinates) DistanceFrom(other Coordinates) float64 {
	ra1 := c.RightAscension * math.Pi / 180
	ra2 := other.RightAscension * math.Pi / 180
	dec1 := c.Declination * math.Pi / 180
	dec2 := other.Declination * math.Pi / 180
	cosine := math.Sin(dec1)*math.Sin(dec2) + math.Cos(dec1)*math.Cos(dec2)*math.Cos(ra1-ra2)
	if cosine > 1 {
		cosine = 1
	}
	if cosine < -1 {
		cosine = -1
	}
	return math.Acos(cosine) * 180 / math.Pi
}
func (c Coordinates) Hemisphere() string {
	if c.Declination >= 0 {
		return "north"
	}
	return "south"
}
func (c Coordinates) Compact() string {
	return fmt.Sprintf("%.4f,%.4f", c.RightAscension, c.Declination)
}
func (c Coordinates) Shifted(deltaRA, deltaDec float64) Coordinates {
	ra := math.Mod(c.RightAscension+deltaRA, 360)
	if ra < 0 {
		ra += 360
	}
	dec := c.Declination + deltaDec
	if dec > 90 {
		dec = 90
	}
	if dec < -90 {
		dec = -90
	}
	return Coordinates{RightAscension: ra, Declination: dec}
}
func (c Coordinates) IsNear(other Coordinates, degrees float64) bool {
	return c.DistanceFrom(other) <= degrees
}
func (c Coordinates) AsTarget(id, name string, priority int) Target {
	return Target{ID: id, Name: name, RA: c.RightAscension, Dec: c.Declination, Priority: priority}
}
