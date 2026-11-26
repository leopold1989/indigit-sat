package power

// Applicability 说明轨道平均发电使用的简化。它不是电源试验结论。
func Applicability() string {
	return "circular SSO approximation; no epoch; assumed nadir_body_axes; fixed-sample orbit average over one nodal orbit; eclipse samples contribute 0 W; generating surfaces only; sun-facing side only; normals are already expressed in assumed nadir_body_axes by the attitude mode; no battery"
}
