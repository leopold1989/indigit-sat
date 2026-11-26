package attitude

// Applicability 说明姿态模式实际使用的简化。它不是姿态确定结论，也不是控制试验。
func Applicability() string {
	return "circular SSO approximation; no epoch; assumed nadir_body_axes; prescribed kinematic attitude mode, not a 6-DOF state and not a control law; nadir_pointing keeps body axes coincident with nadir_body_axes; velocity_roll_to_zenith maps body (x, y, z) to nadir_body_axes (x, z, -y), a constant right-handed rotation of -pi/2 about +X, so body +Y points to assumed zenith; the same rotation at every psi sample; no attitude integrator; no angular rate; no control torque; surface centers are not moved; the glTF mesh stays in the body frame; eclipse geometry does not use this rotation"
}
