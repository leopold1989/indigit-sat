package thermal

import (
	"fmt"
	"math"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/arraypoint"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

// steadyIsolated 是默认的两个稳态节点。散热面的吸收和 εA 留在本体节点。
func steadyIsolated(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64, samples int, pointing string) (Nodes, error) {
	if samples < 1 {
		return Nodes{}, fmt.Errorf("样本数必须为正")
	}
	if _, err := arraypoint.IncidenceNormal(pointing, true, umath.Vec3{Y: 1}, environment.SunDirection(0, 0)); err != nil {
		return Nodes{}, err
	}
	bodyEps := emittingArea(surfaces, false)
	arrayEps := emittingArea(surfaces, true)
	minBody := math.Inf(1)
	maxBody := math.Inf(-1)
	minArray := math.Inf(1)
	maxArray := math.Inf(-1)
	for i := 0; i < samples; i++ {
		psi := environment.PsiAt(i, samples)
		bodyQ, arrayQ, err := heatAt(surfaces, est, psi, solar, albedo, earthIR, busLoad, pointing)
		if err != nil {
			return Nodes{}, err
		}
		if bodyQ < minBody {
			minBody = bodyQ
		}
		if bodyQ > maxBody {
			maxBody = bodyQ
		}
		if arrayQ < minArray {
			minArray = arrayQ
		}
		if arrayQ > maxArray {
			maxArray = arrayQ
		}
	}
	return Nodes{
		Body:  balance(bodyEps, minBody, maxBody),
		Array: balance(arrayEps, minArray, maxArray),
	}, nil
}

func balance(epsA, minQ, maxQ float64) Envelope {
	var out Envelope
	if epsA <= 0 {
		return out
	}
	scale := stefanBoltzmann * epsA
	if minQ > 0 {
		low := math.Pow(minQ/scale, 0.25)
		if umath.Finite(low) {
			out.LowK = low
			out.LowPresent = true
		}
	}
	if maxQ > 0 {
		high := math.Pow(maxQ/scale, 0.25)
		if umath.Finite(high) {
			out.HighK = high
			out.HighPresent = true
		}
	}
	return out
}
