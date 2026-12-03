package myutil

import (
	"strings"
)

func GetRoutKet(Types ...string) string {
	if len(Types) == 0 {
		return ""
	}
	if len(Types) <= 3 {
		return strings.Join(Types, " ")
	} else {
		return strings.Join(Types[:3], " ")
	}
} //一次传入onebot11协议中三级type，如果少于三级可以不传

func F64ToF32(input []float64) []float32 {
	result := make([]float32, len(input))
	for i, v := range input {
		result[i] = float32(v)
	}
	return result
}
func F32ToF64(input []float32) []float64 {
	result := make([]float64, len(input))
	for i, v := range input {
		result[i] = float64(v)
	}
	return result
}
