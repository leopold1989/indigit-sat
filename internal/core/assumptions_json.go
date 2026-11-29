package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// MarshalJSON 让全零导热网络与缺省字段使用同一份冻结身份。
// 编码不转义 HTML，与 Canonical 的编码器一致。
func (a Assumptions) MarshalJSON() ([]byte, error) {
	clone := a
	clone.ConductanceNetwork = compactConductanceNetwork(clone.ConductanceNetwork)
	type assumptions Assumptions
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(assumptions(clone)); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// UnmarshalJSON 接受可选的 assumptions.bus_load_w。
// 该字段不是冻结输入。有它时只作为合成结果的一致性记录，运行时再核对数值。
// 其余未知字段仍然拒绝。
func (a *Assumptions) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	recorded, present := raw["bus_load_w"]
	delete(raw, "bus_load_w")
	stripped, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	type assumptions Assumptions
	dec := json.NewDecoder(bytes.NewReader(stripped))
	dec.DisallowUnknownFields()
	var decoded assumptions
	if err := dec.Decode(&decoded); err != nil {
		return err
	}
	var extra struct{}
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("assumptions 含有多余内容")
	}
	*a = Assumptions(decoded)
	a.ConductanceNetwork = compactConductanceNetwork(a.ConductanceNetwork)
	if !present {
		return nil
	}
	if len(bytes.TrimSpace(recorded)) == 0 || string(recorded) == "null" {
		return fmt.Errorf("assumptions.bus_load_w 不能为空")
	}
	qdec := json.NewDecoder(bytes.NewReader(recorded))
	qdec.DisallowUnknownFields()
	var q Quantity
	if err := qdec.Decode(&q); err != nil {
		return fmt.Errorf("assumptions.bus_load_w: %w", err)
	}
	if err := qdec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("assumptions.bus_load_w 含有多余内容")
	}
	a.RecordedBusLoadW = &q
	return nil
}
