package safety

import (
	"task202-forceenv/internal/geometry"
	"task202-forceenv/internal/model"
)

// CollisionDetector 工具-禁入体碰撞判定器。
// 用工具包络球（尖端 + toolRadius）对每个禁入体做保守求交。
type CollisionDetector struct {
	Kinematics *geometry.Kinematics
	ToolRadius float64
	Bodies     []model.EnvelopeBody
}

// NewCollisionDetector 由运动学、工具半径与生效包络构造判定器。
func NewCollisionDetector(kin *geometry.Kinematics, toolRadius float64, bodies []model.EnvelopeBody) *CollisionDetector {
	return &CollisionDetector{Kinematics: kin, ToolRadius: toolRadius, Bodies: bodies}
}

// Check 检查工具在给定关节角下的尖端位置是否侵入任一禁入体。
// 返回 (侵入?, 命中体名称, 侵入深度)。
// 关节角向量长度必须与连杆数一致：过短或过长都属于不合法输入，
// 稳定拒绝（返回无碰撞）而非崩溃，避免把残缺输入误判为有效碰撞。
func (d *CollisionDetector) Check(joints []float64) (bool, string, float64) {
	if len(joints) != len(d.Kinematics.LinkLengths) {
		return false, "", 0
	}
	tip, _ := d.Kinematics.Forward(joints)
	for i := range d.Bodies {
		pen, depth := geometry.PointPenetrates(tip, d.Bodies[i], d.ToolRadius)
		if pen {
			return true, d.Bodies[i].Name, -depth
		}
	}
	return false, "", 0
}

// TipPosition 返回当前关节角下的工具尖端位置（供证据记录）。
func (d *CollisionDetector) TipPosition(joints []float64) model.Vec3 {
	tip, _ := d.Kinematics.Forward(joints)
	return tip
}
