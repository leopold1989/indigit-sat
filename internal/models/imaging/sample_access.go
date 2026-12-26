package imaging

import (
	"fmt"
	"sort"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
)

func inFieldOfRegard(t float64, est environment.Estimate, radius float64, target umath.Vec3, limit float64) (bool, error) {
	psi := psiAtTime(t, est.PeriodS)
	sat := satPosition(psi, est.SemiMajorAxisM)
	look := target.Sub(sat)
	if _, ok := look.Normalize(); !ok {
		return false, nil
	}
	hat, ok := target.Normalize()
	if !ok {
		return false, fmt.Errorf("目标方向无效")
	}
	if hat.Dot(sat) <= radius {
		return false, nil
	}
	nadir := sat.Scale(-1)
	off := angleBetween(look, nadir)
	if !umath.Finite(off) {
		return false, fmt.Errorf("离底角不是有限数")
	}
	return off <= limit, nil
}

func accessWindow(period, targetT float64, inside func(float64) (bool, error)) (float64, float64, error) {
	enter, err := edge(0, targetT, true, inside)
	if err != nil {
		return 0, 0, err
	}
	exit, err := edge(targetT, period, false, inside)
	if err != nil {
		return 0, 0, err
	}
	return enter, exit, nil
}

func edge(lo, hi float64, wantEnter bool, inside func(float64) (bool, error)) (float64, error) {
	for i := 0; i < 50; i++ {
		mid := (lo + hi) / 2
		ok, err := inside(mid)
		if err != nil {
			return 0, err
		}
		if wantEnter {
			if ok {
				hi = mid
			} else {
				lo = mid
			}
		} else if ok {
			lo = mid
		} else {
			hi = mid
		}
	}
	if wantEnter {
		return hi, nil
	}
	return lo, nil
}

func sampleTimes(period, enter, returnEnd, settleMid float64) []float64 {
	times := make([]float64, 0, 240)
	for t := 0.0; t < period-1e-3; t += 60 {
		if t > enter-1e-6 && t < returnEnd+1e-6 {
			continue
		}
		times = append(times, t)
	}
	for t := enter; t <= returnEnd+1e-9; t += 1 {
		if t > returnEnd {
			break
		}
		times = append(times, t)
	}
	times = append(times, returnEnd, settleMid)
	sort.Float64s(times)
	out := make([]float64, 0, len(times))
	for _, t := range times {
		if len(out) == 0 || t-out[len(out)-1] > 1e-6 {
			out = append(out, t)
		}
	}
	return out
}
