package dualsense

import "math"

const (
	GyroCountsPerDps   = 16.384
	AccelCountsPerMS2  = 835.07 // 8192 / 9.81
	StandardGravityMS2 = 9.81

	DefaultAccelXRaw int16 = 0
	DefaultAccelYRaw int16 = 0
	DefaultAccelZRaw int16 = -8192 // -1g (8192 counts/g)
)

func clampInt16(v float64) int16 {
	r := math.Round(v)
	if r > math.MaxInt16 {
		return math.MaxInt16
	}
	if r < math.MinInt16 {
		return math.MinInt16
	}
	return int16(r)
}

// GyroDpsToRaw converts degrees/second to DualSense fixed-point raw int16.
func GyroDpsToRaw(dps float64) int16 {
	return clampInt16(dps * GyroCountsPerDps)
}

// AccelMS2ToRaw converts m/s² to DualSense fixed-point raw int16.
func AccelMS2ToRaw(ms2 float64) int16 {
	return clampInt16(ms2 * AccelCountsPerMS2)
}

// DefaultAccelRaw returns the default resting accelerometer values (controller flat on table).
func DefaultAccelRaw() (x, y, z int16) {
	return DefaultAccelXRaw, DefaultAccelYRaw, DefaultAccelZRaw
}
