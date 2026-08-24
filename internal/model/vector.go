package model

import "math"

// Vec3 三维空间向量/坐标，用于工具尖端位置与包络几何描述。
type Vec3 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// Add 向量加法。
func (v Vec3) Add(o Vec3) Vec3 { return Vec3{v.X + o.X, v.Y + o.Y, v.Z + o.Z} }

// Sub 向量减法。
func (v Vec3) Sub(o Vec3) Vec3 { return Vec3{v.X - o.X, v.Y - o.Y, v.Z - o.Z} }

// Scale 标量乘法。
func (v Vec3) Scale(s float64) Vec3 { return Vec3{v.X * s, v.Y * s, v.Z * s} }

// Dot 点积。
func (v Vec3) Dot(o Vec3) float64 { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }

// Norm 欧氏范数。
func (v Vec3) Norm() float64 { return math.Sqrt(v.Dot(v)) }

// Dist 与另一向量的欧氏距离。
func (v Vec3) Dist(o Vec3) float64 { return v.Sub(o).Norm() }

// Normalize 单位化向量，零向量返回自身。
func (v Vec3) Normalize() Vec3 {
	n := v.Norm()
	if n < 1e-12 {
		return v
	}
	return v.Scale(1.0 / n)
}
