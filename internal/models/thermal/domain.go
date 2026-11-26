package thermal

// Applicability 说明单节点温度包络使用的简化。它不是热试验结论。
func Applicability() string {
	return "circular SSO approximation; no epoch; assumed nadir_body_axes; single radiator node; steady min and max envelope; no finite-element model; body and array infrared emission is not counted as heat rejection; Earth infrared uses thermal emissivity and the nadir-facing component only"
}
