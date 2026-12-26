package application

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// UnmarshalJSON 只处理显式给出的 limits。省略整个对象沿用无筛选的输出。
// 单独读键，避免重复项被静默覆盖，或 null 被解成零值。
func (limits *SweepLimits) UnmarshalJSON(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if token, err := dec.Token(); err != nil || token != json.Delim('{') || !dec.More() {
		return fmt.Errorf("limits 必须是非空对象")
	}
	var next SweepLimits
	fields := map[string]**float64{
		"min_power_margin_w": &next.MinPowerMarginW,
		"min_temp_c":         &next.MinTempC,
		"max_temp_c":         &next.MaxTempC,
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		field := fields[key.(string)]
		if field == nil || *field != nil {
			return fmt.Errorf("limits 含未知或重复条件 %q", key)
		}
		if err := dec.Decode(field); err != nil || *field == nil {
			return fmt.Errorf("limits.%s 必须是有限数值", key)
		}
	}
	if _, err := next.start(); err != nil {
		return fmt.Errorf("limits 无效: %w", err)
	}
	*limits = next
	return nil
}
