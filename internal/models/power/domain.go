package power

// Applicability 说明轨道平均发电使用的简化。它不是电源试验结论。
func Applicability() string {
	return "circular SSO approximation; no epoch; assumed nadir_body_axes; fixed-sample orbit average over one nodal orbit; eclipse samples contribute 0 W; generating surfaces only; sun-facing side only; normals are already expressed in assumed nadir_body_axes by the attitude mode, then selected by array pointing; body_fixed keeps those normals; sun_facing uses the sun direction so the incidence cosine is 1 outside eclipse; no battery"
}
