package application

import (
	"errors"
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func validateSweepGridParams(params SweepGridParams) error {
	if !supportedSweepParam(params.XParam) {
		return unsupportedSweepParam("x-param")
	}
	if !supportedSweepParam(params.YParam) {
		return unsupportedSweepParam("y-param")
	}
	if params.XParam == params.YParam {
		return &core.InputError{Path: "y-param", Reason: "两轴参数不能同名"}
	}
	if err := validateSweepGridAxis("x", params.XMin, params.XMax, params.XSteps); err != nil {
		return err
	}
	if err := validateSweepGridAxis("y", params.YMin, params.YMax, params.YSteps); err != nil {
		return err
	}
	total := params.XSteps * params.YSteps
	if total > MaxSweepGridPoints {
		return &core.InputError{Path: "x-steps", Reason: fmt.Sprintf("网格点数 %d 超过上限 %d", total, MaxSweepGridPoints)}
	}
	for _, bound := range []struct {
		param string
		value float64
		path  string
	}{
		{params.XParam, params.XMin, "x-min"},
		{params.XParam, params.XMax, "x-max"},
		{params.YParam, params.YMin, "y-min"},
		{params.YParam, params.YMax, "y-max"},
	} {
		if err := validateSweepGridAxisBound(params.Scheme, bound.param, bound.value, bound.path); err != nil {
			return err
		}
	}
	return nil
}

func validateSweepGridAxis(axis string, min, max float64, steps int) error {
	if err := requireFiniteInput(axis+"-min", min); err != nil {
		return err
	}
	if err := requireFiniteInput(axis+"-max", max); err != nil {
		return err
	}
	if min > max {
		return &core.InputError{Path: axis + "-min", Reason: "必须小于或等于 " + axis + "-max"}
	}
	if steps < MinSweepGridSteps || steps > MaxSweepGridSteps {
		return &core.InputError{Path: axis + "-steps", Reason: fmt.Sprintf("必须在 %d 到 %d 之间", MinSweepGridSteps, MaxSweepGridSteps)}
	}
	return nil
}

func validateSweepGridAxisBound(scheme core.Scheme, param string, value float64, path string) error {
	derived := cloneScheme(scheme)
	if err := applySweepValue(&derived, param, value); err != nil {
		return err
	}
	if err := core.Validate(derived); err != nil {
		var input *core.InputError
		if errors.As(err, &input) {
			return &core.InputError{Path: path, Reason: input.Reason}
		}
		return err
	}
	return nil
}
