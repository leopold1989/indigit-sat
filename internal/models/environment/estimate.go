// Package environment 是第一切片的圆轨道工程估算。
//
// 输出是 simulated，科学状态是未验证。这里没有精密星历、大气、半影或六自由度。
// 节点地方时的小时数是升交点地方时 LTAN，见 docs/DATA_CONTRACT.md。
package environment

import (
	"errors"
	"math"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

// SamplesPerOrbit 是轨道平均的固定样本数。它是方法参数，不是测量。
const SamplesPerOrbit = 360

// Inputs 都来自已校验的方案。半径、引力参数和 J2 在方案里是假设，不是已验收常数。
type Inputs struct {
	AltitudeM           float64
	NodalLocalTimeH     float64 // 升交点地方时 LTAN，单位 h
	EarthRadiusM        float64
	Mu                  float64
	J2                  float64
	SunSyncPeriodS      float64
	SolarDeclinationRad float64
}

// Estimate 是一次估算的轨道量。调用方必须把它标成 simulated。
type Estimate struct {
	SemiMajorAxisM      float64
	PeriodS             float64
	InclinationRad      float64
	BetaRad             float64
	EclipseHalfAngleRad float64
	EclipseFraction     float64
	SunlitFraction      float64
}

// Evaluate 计算 J2 圆轨道太阳同步倾角、beta 和圆柱本影地影分数。
func Evaluate(in Inputs) (Estimate, error) {
	if in.AltitudeM <= 0 || in.EarthRadiusM <= 0 || in.Mu <= 0 || in.J2 <= 0 || in.SunSyncPeriodS <= 0 {
		return Estimate{}, errors.New("轨道假设不完整")
	}
	a := in.EarthRadiusM + in.AltitudeM
	n := math.Sqrt(in.Mu / (a * a * a))
	if !umath.Finite(n) || n <= 0 {
		return Estimate{}, errors.New("平均运动不是有限正数")
	}
	cosi := sunSyncCosine(in.EarthRadiusM, a, n, in.J2, in.SunSyncPeriodS)
	if !umath.Finite(cosi) || math.Abs(cosi) > 1 {
		return Estimate{}, errors.New("在这些假设下，该高度没有实数太阳同步倾角")
	}
	inc := math.Acos(cosi)
	beta, err := betaFromLTAN(inc, in.SolarDeclinationRad, in.NodalLocalTimeH)
	if err != nil {
		return Estimate{}, err
	}
	fraction, half, err := eclipseFraction(in.EarthRadiusM, in.AltitudeM, beta)
	if err != nil {
		return Estimate{}, err
	}
	return Estimate{
		SemiMajorAxisM:      a,
		PeriodS:             2 * math.Pi / n,
		InclinationRad:      inc,
		BetaRad:             beta,
		EclipseHalfAngleRad: half,
		EclipseFraction:     fraction,
		SunlitFraction:      1 - fraction,
	}, nil
}

func sunSyncCosine(radius, a, meanMotion, j2, sunSyncPeriod float64) float64 {
	omega := 2 * math.Pi / sunSyncPeriod
	scale := meanMotion * j2 * (radius / a) * (radius / a)
	return -(2.0 / 3.0) * omega / scale
}

// betaFromLTAN 使用 sin β = cos δ sin i sin(Ω−α) + sin δ cos i。
// 小时是升交点地方时 LTAN，Ω−α = (LTAN − 12) × π/12。
// LTDN 不是输入。圆轨道太阳同步轨道上，降交点地方时与 LTAN 通常约差 12 小时；
// 那是派生说明，不是另一项冻结输入，也不是已核对的结论。本函数不计算那一支。
func betaFromLTAN(inclination, declination, hours float64) (float64, error) {
	dra := (hours - 12) * math.Pi / 12
	s := math.Cos(declination)*math.Sin(inclination)*math.Sin(dra) + math.Sin(declination)*math.Cos(inclination)
	if s > 1 || s < -1 {
		if math.Abs(s) <= 1+1e-8 {
			if s > 1 {
				s = 1
			} else {
				s = -1
			}
		} else {
			return 0, errors.New("beta 估算超出 [-1, 1]，本切片不把结果夹成一个轨道角")
		}
	}
	return math.Asin(s), nil
}

// eclipseFraction 使用圆柱本影、圆轨道和球地球。
// 地影半角 φ 满足 cos φ = sqrt(h(2R+h)) / (a cos β)。无半影。
// 地影分数是 φ/π。β 的符号不影响这个分数。
func eclipseFraction(radius, altitude, beta float64) (float64, float64, error) {
	a := radius + altitude
	cb := math.Cos(beta)
	if cb <= 0 {
		return 0, 0, nil
	}
	arg := math.Sqrt(altitude*(2*radius+altitude)) / (a * cb)
	if !umath.Finite(arg) {
		return 0, 0, errors.New("地影公式没有得到有限数")
	}
	if arg >= 1 {
		return 0, 0, nil
	}
	if arg <= -1 {
		return 1, math.Pi, nil
	}
	half := math.Acos(arg)
	return half / math.Pi, half, nil
}

// SunDirection 是假定对地指向下，太阳在本体坐标中的方向。
// ψ 从轨道正午量起。+X 沿迹，+Y 轨道法向，+Z 天底。这不是姿态控制输出。
func SunDirection(beta, psi float64) umath.Vec3 {
	cb := math.Cos(beta)
	return umath.Vec3{
		X: cb * math.Sin(psi),
		Y: math.Sin(beta),
		Z: -cb * math.Cos(psi),
	}
}

// InEclipse 在 |ψ| 大于 π−φ 时为真。ψ 使用 (−π, π]。φ 为 0 时没有地影。
func InEclipse(psi, halfAngle float64) bool {
	if halfAngle <= 0 {
		return false
	}
	p := math.Mod(psi+math.Pi, 2*math.Pi) - math.Pi
	if p <= -math.Pi {
		p += 2 * math.Pi
	}
	return math.Abs(p) > math.Pi-halfAngle
}

// Psi 返回第 i 个轨道样本的角度，范围在 (−π, π)。
func Psi(i int) float64 {
	step := 2 * math.Pi / SamplesPerOrbit
	return -math.Pi + (float64(i)+0.5)*step
}
