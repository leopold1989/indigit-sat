package environment

// Applicability 是这个估算实际使用的范围。它不是领域评审结论。
func Applicability() string {
	return "circular SSO approximation; no epoch; assumed nadir_body_axes; spherical Earth; cylindrical umbra; no penumbra; no atmosphere; no precise ephemeris; J2 sun-synchronous inclination as written in this package; LTAN beta mapping; LTDN is not computed"
}
