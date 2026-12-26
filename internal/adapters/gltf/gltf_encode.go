package gltf

import (
	"encoding/binary"
	"fmt"
	"math"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

func encodeVec(vs []umath.Vec3) ([]byte, []float64, []float64, error) {
	if len(vs) == 0 {
		return nil, nil, nil, fmt.Errorf("网格没有顶点")
	}
	data := make([]byte, 0, len(vs)*12)
	min := []float64{math.Inf(1), math.Inf(1), math.Inf(1)}
	max := []float64{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	for _, v := range vs {
		g := BodyToGLTF(v)
		for k := 0; k < 3; k++ {
			f := float64(float32(g[k]))
			if f < min[k] {
				min[k] = f
			}
			if f > max[k] {
				max[k] = f
			}
			var bits [4]byte
			binary.LittleEndian.PutUint32(bits[:], math.Float32bits(float32(f)))
			data = append(data, bits[:]...)
		}
	}
	return data, min, max, nil
}

func encodeIndex(idx []uint32, vertexCount int) ([]byte, error) {
	if len(idx) == 0 || len(idx)%3 != 0 {
		return nil, fmt.Errorf("索引不是三角形")
	}
	data := make([]byte, len(idx)*2)
	for i, v := range idx {
		if int(v) >= vertexCount || v > 65535 {
			return nil, fmt.Errorf("索引超出顶点")
		}
		binary.LittleEndian.PutUint16(data[i*2:], uint16(v))
	}
	return data, nil
}

func align4(b []byte) []byte {
	for len(b)%4 != 0 {
		b = append(b, 0)
	}
	return b
}
