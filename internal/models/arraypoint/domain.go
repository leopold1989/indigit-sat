package arraypoint

// Applicability 说明帆板指向实际使用的简化。它不是机构试验，也不是控制试验。
func Applicability() string {
	return "circular SSO approximation; no epoch; assumed nadir_body_axes; prescribed array pointing, not a gimbal mechanism, not a 6-DOF state, and not a control law; applied after the attitude mode has written stored normals into assumed nadir_body_axes; body_fixed keeps each generating-surface normal as that stored normal; sun_facing replaces each generating-surface normal at every psi sample with the sun direction (cos beta sin psi, sin beta, -cos beta cos psi), so the incidence cosine is 1 on sunlit samples; both wings point independently at that same sun direction; this is not a shared hinge; surface centers are not moved; body faces and radiators are not repointed; eclipse geometry does not use this pointing and eclipse samples still contribute 0 W; thermal solar cosine and the nadir component of generating surfaces use the same replaced normal, including on eclipse samples; the glTF mesh stays in the body frame with the stored normals; no array-drive integrator; no angular rate; no actuator torque"
}
