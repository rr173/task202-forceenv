package geometry

import (
	"math"

	"task202-forceenv/internal/model"
)

func mathSqrt(v float64) float64 { return math.Sqrt(v) }

// Kinematics 平面多连杆正运动学求解器。
// 机器人被建模为平面 RR...R 链：每个关节绕 z 轴旋转，
// 末端位置 = Σ L_i * (cos(Σθ_j), sin(Σθ_j), 0)，再叠加工具偏移。
type Kinematics struct {
	LinkLengths []float64
	ToolOffset  model.Vec3
}

// NewKinematics 由机器人配置构造求解器。
func NewKinematics(links []float64, tool model.Vec3) *Kinematics {
	return &Kinematics{LinkLengths: links, ToolOffset: tool}
}

// Forward 由关节角向量计算工具尖端在世界坐标系中的位置。
// 返回 (尖端位置, 末端连杆原点位置)。
//
// 关节角向量必须与连杆数等长；不足时按 0 弧度补齐以避免越界，
// 由上层（碰撞检测等）负责稳定拒绝此类不合法输入而非崩溃。
func (k *Kinematics) Forward(joints []float64) (model.Vec3, model.Vec3) {
	acc := 0.0
	x, y := 0.0, 0.0
	for i, ln := range k.LinkLengths {
		if i < len(joints) {
			acc += joints[i]
		}
		x += ln * math.Cos(acc)
		y += ln * math.Sin(acc)
	}
	endpoint := model.Vec3{X: x, Y: y, Z: 0}
	tip := model.Vec3{
		X: x + k.ToolOffset.X,
		Y: y + k.ToolOffset.Y,
		Z: k.ToolOffset.Z,
	}
	return tip, endpoint
}

// ToolRadius 返回工具包络的保守半径。
// 工具尖端被建模为半径 0.03m 的球体用于碰撞求交（保守估计）。
func (k *Kinematics) ToolRadius() float64 {
	return 0.03
}

// Reach 返回机械臂满伸展可达半径，用于包络放置合理性提示。
func (k *Kinematics) Reach() float64 {
	total := 0.0
	for _, ln := range k.LinkLengths {
		total += ln
	}
	return total + k.ToolOffset.Norm()
}
