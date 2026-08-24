package model

import (
	"fmt"
	"time"
)

// EnvelopeStatus 安全包络生命周期。
// 草稿可自由编辑；发布后成为当前生效包络；新包络发布时旧生效包络自动降级为替代。
// 生效中的包络禁止直接修改，保证验证结论引用的是不可变几何。
type EnvelopeStatus string

const (
	EnvelopeDraft      EnvelopeStatus = "draft"
	EnvelopeActive     EnvelopeStatus = "active"
	EnvelopeSuperseded EnvelopeStatus = "superseded"
)

// ShapeType 禁入体形状。
type ShapeType string

const (
	ShapeSphere   ShapeType = "sphere"
	ShapeCylinder ShapeType = "cylinder"
	ShapeBox      ShapeType = "box"
	ShapePlane    ShapeType = "plane"
)

// Sphere 球体：中心 + 半径。
type Sphere struct {
	Center Vec3    `json:"center"`
	Radius float64 `json:"radius"`
}

// Cylinder 圆柱：轴线起点/终点 + 半径（无限高轴向可用 Height 截断）。
type Cylinder struct {
	P1     Vec3    `json:"p1"`
	P2     Vec3    `json:"p2"`
	Radius float64 `json:"radius"`
}

// Box 轴对齐长方体：最小/最大角点。
type Box struct {
	Min Vec3 `json:"min"`
	Max Vec3 `json:"max"`
}

// Plane 平面：面上一点 + 法向（仅判工具是否越过平面进入保护区）。
type Plane struct {
	Point  Vec3 `json:"point"`
	Normal Vec3 `json:"normal"`
}

// EnvelopeBody 包络内的单个禁入体。
type EnvelopeBody struct {
	ID         string    `json:"id"`
	EnvelopeID string    `json:"envelope_id"`
	Name       string    `json:"name"`
	Shape      ShapeType `json:"shape"`
	Sphere     *Sphere   `json:"sphere,omitempty"`
	Cylinder   *Cylinder `json:"cylinder,omitempty"`
	Box        *Box      `json:"box,omitempty"`
	Plane      *Plane    `json:"plane,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// Validate 校验形状参数完整性。
func (b *EnvelopeBody) Validate() error {
	switch b.Shape {
	case ShapeSphere:
		if b.Sphere == nil || b.Sphere.Radius <= 0 {
			return fmt.Errorf("%w: sphere requires radius > 0", ErrInvalidArgument)
		}
	case ShapeCylinder:
		if b.Cylinder == nil || b.Cylinder.Radius <= 0 || b.Cylinder.P1.Dist(b.Cylinder.P2) < 1e-9 {
			return fmt.Errorf("%w: cylinder requires radius > 0 and distinct endpoints", ErrInvalidArgument)
		}
	case ShapeBox:
		if b.Box == nil || b.Box.Min.X >= b.Box.Max.X || b.Box.Min.Y >= b.Box.Max.Y || b.Box.Min.Z >= b.Box.Max.Z {
			return fmt.Errorf("%w: box requires min < max on all axes", ErrInvalidArgument)
		}
	case ShapePlane:
		if b.Plane == nil || b.Plane.Normal.Norm() < 1e-9 {
			return fmt.Errorf("%w: plane requires non-zero normal", ErrInvalidArgument)
		}
	default:
		return fmt.Errorf("%w: unknown shape %q", ErrInvalidArgument, b.Shape)
	}
	return nil
}

// SafetyEnvelope 某个机器人的安全包络版本。
type SafetyEnvelope struct {
	ID          string          `json:"id"`
	RobotID     string          `json:"robot_id"`
	Name        string          `json:"name"`
	Version     int             `json:"version"`
	Status      EnvelopeStatus  `json:"status"`
	Bodies      []EnvelopeBody  `json:"bodies"`
	Notes       string          `json:"notes"`
	CreatedAt   time.Time       `json:"created_at"`
	PublishedAt *time.Time      `json:"published_at,omitempty"`
}
