package thermal

// Applicability 说明单节点温度包络使用的简化。它不是热试验结论。
func Applicability() string {
	return "circular SSO approximation; no epoch; assumed nadir_body_axes; single radiator node; steady min and max envelope; no finite-element model; body and array infrared emission is not counted as heat rejection; solar cosine and the nadir-facing component use normals already expressed in assumed nadir_body_axes by the attitude mode; generating surfaces then use array pointing, so sun_facing replaces their normal with the sun direction at every psi sample, including eclipse samples; body faces and radiators are not repointed; Earth infrared uses thermal emissivity and that nadir-facing component only; radiator planform area is width_m times height_m in m2, not the meshed surface area; the authorized geometric size for that area is the first radiator width_m in m with height_m held fixed; solar, albedo and Earth-infrared absorption on the radiator use that same planform area; array electrical generation does not use radiator area; electrical heat uses orbit-average bus_load_w; assumptions.eclipse_load_w does not enter the temperature envelope; no view factor and no mutual occlusion"
}
