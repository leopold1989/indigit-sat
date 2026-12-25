package environment

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"
	"strconv"
)

// RefinementSamplesPerOrbit 是时间细化用的更密样本数。
// 它和 SamplesPerOrbit 都是方法参数，不是精度门。
const RefinementSamplesPerOrbit = 720

// Grid 是一个交点周期上的 ψ 样本。时刻是轨道相位，不是 UTC。
type Grid struct {
	Count   int
	Times   []float64
	SHA256  string
	Formula string
	Span    string
}

// PsiAt 返回第 i 个样本的 ψ。n 是这一轨的样本数。
func PsiAt(i, n int) float64 {
	step := 2 * math.Pi / float64(n)
	return -math.Pi + (float64(i)+0.5)*step
}

// Psi 使用发表路径的固定样本数。
func Psi(i int) float64 {
	return PsiAt(i, SamplesPerOrbit)
}

// SampleGrid 生成一轨样本，并计算这些 ψ 的 SHA-256。
// 哈希覆盖按顺序写成的十进制文本，两次调用得到同一个值。
func SampleGrid(n int) (Grid, error) {
	if n < 1 {
		return Grid{}, errors.New("样本数必须为正")
	}
	times := make([]float64, n)
	hasher := sha256.New()
	var scratch [32]byte
	newline := [1]byte{'\n'}
	for i := 0; i < n; i++ {
		psi := PsiAt(i, n)
		times[i] = psi
		text := strconv.AppendFloat(scratch[:0], psi, 'g', 17, 64)
		if _, err := hasher.Write(text); err != nil {
			return Grid{}, err
		}
		if _, err := hasher.Write(newline[:]); err != nil {
			return Grid{}, err
		}
	}
	sum := hasher.Sum(nil)
	return Grid{
		Count:   n,
		Times:   times,
		SHA256:  hex.EncodeToString(sum),
		Formula: "psi=-pi+(i+0.5)*2*pi/" + strconv.Itoa(n),
		Span:    "one_nodal_orbit",
	}, nil
}

// SampledEclipseFraction 数一轨里落入地影的样本。
// 发表用的地影时长仍用圆柱本影公式。这里只给采样证据。
func SampledEclipseFraction(halfAngle float64, n int) (float64, error) {
	if n < 1 {
		return 0, errors.New("样本数必须为正")
	}
	count := 0
	for i := 0; i < n; i++ {
		if InEclipse(PsiAt(i, n), halfAngle) {
			count++
		}
	}
	return float64(count) / float64(n), nil
}
