package main

import (
	"flag"
	"strconv"

	"github.com/leopold1989/indigit-sat/internal/application"
)

func sweepLimitFlags(fs *flag.FlagSet) *application.SweepLimits {
	limits := new(application.SweepLimits)
	bind := func(name, help string, dest **float64) {
		fs.Func(name, help, func(raw string) error {
			value, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				return err
			}
			*dest = &value
			return nil
		})
	}
	bind("min-power-margin-w", "功率裕度下限 W（含等号）", &limits.MinPowerMarginW)
	bind("min-temp-c", "最低温度下限 °C（含等号）", &limits.MinTempC)
	bind("max-temp-c", "最高温度上限 °C（含等号）", &limits.MaxTempC)
	return limits
}
