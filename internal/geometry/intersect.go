// Package geometry 提供安全包络的几何基础：禁入体求交与平面多连杆正运动学。
package geometry

import "task202-forceenv/internal/model"

// ClosestPointOnSegment 返回点 p 到线段 a-b 的最近点与平方距离。
func ClosestPointOnSegment(p, a, b model.Vec3) (model.Vec3, float64) {
	ab := b.Sub(a)
	len2 := ab.Dot(ab)
	if len2 < 1e-12 {
		return a, p.Dist(a)
	}
	t := p.Sub(a).Dot(ab) / len2
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	c := a.Add(ab.Scale(t))
	return c, p.Dist(c)
}

// ClosestPointOnAxis 返回点 p 到无限轴线 a-b 的最近点与距离。
func ClosestPointOnAxis(p, a, b model.Vec3) (model.Vec3, float64) {
	ab := b.Sub(a)
	len2 := ab.Dot(ab)
	if len2 < 1e-12 {
		return a, p.Dist(a)
	}
	t := p.Sub(a).Dot(ab) / len2
	c := a.Add(ab.Scale(t))
	return c, p.Dist(c)
}

// DistanceToSphere 返回点到球面距离；负值表示点在球内（侵入）。
func DistanceToSphere(p model.Vec3, s model.Sphere) float64 {
	return p.Dist(s.Center) - s.Radius
}

// DistanceToCylinder 返回点到圆柱体距离；点在柱体内为负。
func DistanceToCylinder(p model.Vec3, c model.Cylinder) float64 {
	axis := c.P2.Sub(c.P1)
	len2 := axis.Dot(axis)
	if len2 < 1e-12 {
		return p.Dist(c.P1) - c.Radius
	}
	t := p.Sub(c.P1).Dot(axis) / len2
	clamped := t
	if clamped < 0 {
		clamped = 0
	}
	if clamped > 1 {
		clamped = 1
	}
	proj := c.P1.Add(axis.Scale(clamped))
	radial := p.Sub(proj).Norm() - c.Radius
	if t >= 0 && t <= 1 {
		return radial
	}
	// 超出轴向范围时取端面距离的保守下界
	capDist := p.Dist(c.P1)
	if t > 1 {
		capDist = p.Dist(c.P2)
	}
	if capDist < c.Radius {
		return -c.Radius
	}
	return radial
}

// DistanceToBox 返回点到轴对齐长方体的距离；点在盒内为负。
func DistanceToBox(p model.Vec3, b model.Box) float64 {
	dx := mathMax(b.Min.X-p.X, 0)
	dx2 := mathMax(p.X-b.Max.X, 0)
	dy := mathMax(b.Min.Y-p.Y, 0)
	dy2 := mathMax(p.Y-b.Max.Y, 0)
	dz := mathMax(b.Min.Z-p.Z, 0)
	dz2 := mathMax(p.Z-b.Max.Z, 0)
	outDist := sqrt(dx*dx+dx2*dx2+dy*dy+dy2*dy2+dz*dz+dz2*dz2)
	if outDist > 0 {
		return outDist
	}
	// 点在盒内：到最近面距离（负值）
	inside := mathMin(mathMin(p.X-b.Min.X, b.Max.X-p.X), mathMin(mathMin(p.Y-b.Min.Y, b.Max.Y-p.Y), mathMin(p.Z-b.Min.Z, b.Max.Z-p.Z)))
	return -inside
}

// SignedDistanceToPlane 返回点到平面的带符号距离；法向同侧为正。
func SignedDistanceToPlane(p model.Vec3, pl model.Plane) float64 {
	n := pl.Normal.Normalize()
	return p.Sub(pl.Point).Dot(n)
}

// PointPenetrates 判断工具中心点是否侵入该禁入体（距离 < 工具半径）。
// toolRadius 是工具包络球半径，用于把尖端点膨胀为球进行保守求交。
func PointPenetrates(p model.Vec3, body model.EnvelopeBody, toolRadius float64) (bool, float64) {
	switch body.Shape {
	case model.ShapeSphere:
		d := DistanceToSphere(p, *body.Sphere)
		return d < toolRadius, d
	case model.ShapeCylinder:
		d := DistanceToCylinder(p, *body.Cylinder)
		return d < toolRadius, d
	case model.ShapeBox:
		d := DistanceToBox(p, *body.Box)
		return d < toolRadius, d
	case model.ShapePlane:
		d := SignedDistanceToPlane(p, *body.Plane)
		// 平面保护：法向另一侧（进入保护区）视为侵入
		return d < toolRadius, d
	}
	return false, 0
}

func mathMax(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func mathMin(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func sqrt(v float64) float64 {
	if v < 0 {
		return 0
	}
	return mathSqrt(v)
}
