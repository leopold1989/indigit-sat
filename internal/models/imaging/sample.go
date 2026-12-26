package imaging

import (
	"math"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
	"github.com/leopold1989/indigit-sat/internal/models/power"
)

func watts(surfaces []geometry.Surface, q Quat, beta, psi, solar float64, pointing string, inEclipse bool) (float64, error) {
	turned := make([]geometry.Surface, len(surfaces))
	for i, surface := range surfaces {
		turned[i] = surface
		turned[i].Normal = q.rotate(surface.Normal)
	}
	sun := sunAt(beta, psi)
	return power.InstantWatts(turned, sun, solar, pointing, inEclipse)
}

func phaseAt(t, enter, slewEnd, settleEnd, returnEnd float64) string {
	switch {
	case t < enter:
		return phaseCruiseBefore
	case t < slewEnd:
		return phaseSlewToImaging
	case t < settleEnd:
		return phaseSettle
	case t < returnEnd:
		return phaseSlewToCruise
	default:
		return phaseCruiseAfter
	}
}

func blendAt(t, enter, slew, settle float64) float64 {
	if t <= enter {
		return 0
	}
	if t < enter+slew {
		return (t - enter) / slew
	}
	if t <= enter+slew+settle {
		return 1
	}
	back := t - (enter + slew + settle)
	if back < slew {
		return 1 - back/slew
	}
	return 0
}

func gimbalAtLimit(along, cross, limitAlong, limitCross float64) bool {
	return math.Abs(math.Abs(along)-limitAlong) <= 1e-6 || math.Abs(math.Abs(cross)-limitCross) <= 1e-6
}

func phaseLabel(phase string) string {
	switch phase {
	case phaseCruiseBefore:
		return "巡航：过境前"
	case phaseSlewToImaging:
		return "本体转向成像姿态，万向架在限度内对准"
	case phaseSettle:
		return "稳住"
	case phaseSlewToCruise:
		return "回到巡航姿态"
	default:
		return "巡航：过境后"
	}
}

func angleBetween(a, b umath.Vec3) float64 {
	au, okA := a.Normalize()
	bu, okB := b.Normalize()
	if !okA || !okB {
		return math.NaN()
	}
	return math.Acos(clamp(au.Dot(bu), -1, 1))
}
