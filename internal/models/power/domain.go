package power

// Applicability 说明轨道平均发电使用的简化。它不是电源试验结论。
// 瓦特账本没有蓄电池项，也不把这些瓦特再写成焦耳。地影焦耳收支在 battery 包。
func Applicability() string {
	return "circular SSO approximation; no epoch; assumed nadir_body_axes; fixed-sample orbit average over one nodal orbit; eclipse samples contribute 0 W; generating surfaces only; sun-facing side only; normals are already expressed in assumed nadir_body_axes by the attitude mode, then selected by array pointing; body_fixed keeps those normals; sun_facing uses the sun direction so the incidence cosine is 1 outside eclipse; generating-surface planform area is width_m times height_m in m2, not a thickness-inclusive mesh area; the authorized geometric size for generation is the shared solar-array width_m in m with height_m held fixed on every wing; orbit-average watts have no battery term and are not restated as joules; power_margin_w subtracts bus_load_w; assumptions.eclipse_load_w is not a watt port and does not change array generation or power_margin_w"
}
