package native

import (
	"math"

	reasonr "github.com/tycheg/reasonr-compiler"
)

// EarthKm is the mean radius of the Earth in kilometers.
const EarthKm = 6371.0088

func init() {
	reasonr.RegisterNative("Earth.distanceKm", func(_ *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		return reasonr.Float(DistanceKm(x[0].Float(), x[1].Float(), x[2].Float(), x[3].Float())), nil
	})
	reasonr.RegisterNative("Earth.bearing", func(_ *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		return reasonr.Float(Bearing(x[0].Float(), x[1].Float(), x[2].Float(), x[3].Float())), nil
	})
}

const rad = math.Pi / 180

// DistanceKm is the great-circle distance between two points in kilometers.
func DistanceKm(lat1, lon1, lat2, lon2 float64) float64 {
	dLat, dLon := (lat2-lat1)*rad, (lon2-lon1)*rad
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * EarthKm * math.Asin(math.Min(1, math.Sqrt(h)))
}

// Bearing is the initial bearing from the first point to the second in
// degrees, 0 to 360 clockwise from north.
func Bearing(lat1, lon1, lat2, lon2 float64) float64 {
	y := math.Sin((lon2-lon1)*rad) * math.Cos(lat2*rad)
	x := math.Cos(lat1*rad)*math.Sin(lat2*rad) - math.Sin(lat1*rad)*math.Cos(lat2*rad)*math.Cos((lon2-lon1)*rad)
	return math.Mod(math.Atan2(y, x)/rad+360, 360)
}
