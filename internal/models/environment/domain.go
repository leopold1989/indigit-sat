package environment

// Applicability 是这个估算实际使用的范围。它不是领域评审结论。
func Applicability() string {
	return "circular SSO approximation; no epoch; assumed nadir_body_axes; spherical Earth; cylindrical umbra; no penumbra; no atmosphere; no precise ephemeris; J2 sun-synchronous inclination as written in this package; LTAN beta mapping; assumed solar_declination_rad in rad enters that existing beta mapping and is not a dated season, not a precise ephemeris, and not an epoch; SAT-REQ-005 solar_declination changes only assumptions.solar_declination_rad.value and holds altitude, LTAN, attitude, array pointing, array and radiator geometry, cell efficiency, packing factor and optical properties fixed; LTDN is not computed"
}
