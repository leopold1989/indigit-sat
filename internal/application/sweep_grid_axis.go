package application

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

func sweepGridAxisValues(min, max float64, steps int, axis string) ([]float64, error) {
	if steps < MinSweepGridSteps {
		return nil, &core.InputError{Path: axis + "-steps", Reason: fmt.Sprintf("必须在 %d 到 %d 之间", MinSweepGridSteps, MaxSweepGridSteps)}
	}
	span := max - min
	if !umath.Finite(span) {
		return nil, &core.InputError{Path: axis + "-max", Reason: "与 " + axis + "-min 的差必须是有限数"}
	}
	out := make([]float64, steps)
	denom := float64(steps - 1)
	for i := 0; i < steps; i++ {
		value := min
		if i == steps-1 {
			value = max
		} else if i > 0 {
			value = min + span*float64(i)/denom
		}
		if !umath.Finite(value) {
			return nil, &core.InputError{Path: axis + "-steps", Reason: "采样点不是有限数"}
		}
		out[i] = value
	}
	return out, nil
}

func formatSweepGridAxis(values []float64) []string {
	out := make([]string, len(values))
	for i, value := range values {
		out[i] = cell(true, value)
	}
	return out
}

func sweepGridPointFromResult(index, xIndex, yIndex int, xValue, yValue float64, result Result) (SweepGridPoint, error) {
	published, err := extractSweepPublishedMetrics(result)
	if err != nil {
		return SweepGridPoint{}, err
	}
	return SweepGridPoint{
		Index:                 index,
		XIndex:                xIndex,
		YIndex:                yIndex,
		XValue:                cell(true, xValue),
		YValue:                cell(true, yValue),
		sweepPublishedMetrics: published,
	}, nil
}
