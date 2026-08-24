// Command forceenv 工业机器人力控轨迹安全包络服务入口。
//
// 支持三个标志：
//
//	--addr :8080         HTTP 监听地址
//	--db forceenv.db     SQLite 数据库路径
//	--smoke-test         不启动服务，执行端到端自检后退出（退出码 0/1）
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"time"

	"task202-forceenv/internal/evidence"
	"task202-forceenv/internal/httpapi"
	"task202-forceenv/internal/model"
	"task202-forceenv/internal/service"
	"task202-forceenv/internal/trajectory"
)

func main() {
	var (
		addr      = flag.String("addr", ":8080", "HTTP listen address")
		dbPath    = flag.String("db", "forceenv.db", "SQLite database path")
		smokeTest = flag.Bool("smoke-test", false, "run end-to-end smoke test and exit")
	)
	flag.Parse()

	if *smokeTest {
		if err := runSmoke(*dbPath); err != nil {
			log.Printf("SMOKE TEST FAILED: %v", err)
			os.Exit(1)
		}
		fmt.Println("SMOKE TEST OK")
		return
	}

	app, err := service.NewApp(*dbPath)
	if err != nil {
		log.Fatalf("init app: %v", err)
	}
	defer app.Close()

	srv := &http.Server{
		Addr:         *addr,
		Handler:      httpapi.New(app).Handler(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
	log.Printf("task202-forceenv listening on %s (db=%s)", *addr, *dbPath)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}

// genPoints 生成 2 关节平面臂轨迹：theta1=0.3+0.05t, theta2=-0.4+0.04t。
func genPoints(t0, t1, step float64) []model.TrajectoryPoint {
	var pts []model.TrajectoryPoint
	for t := t0; t <= t1+1e-9; t += step {
		pts = append(pts, model.TrajectoryPoint{
			T:      t,
			Joints: []float64{0.3 + 0.05*t, -0.4 + 0.04*t},
		})
	}
	return pts
}

// genSamples 生成平稳力采样（低于阈值，不触发力违规）。
func genSamples(t0, t1, step, fz float64) []model.ForceSample {
	var smp []model.ForceSample
	for t := t0; t <= t1+1e-9; t += step {
		smp = append(smp, model.ForceSample{T: t, FX: 2.0, FY: 3.0, FZ: fz, Unit: "N"})
	}
	return smp
}

// runSmoke 执行端到端场景（与需求 REQ-20260823-065 的端到端验收场景一致）：
//  1. 样例轨迹在第 12 秒越过禁入体 → 服务返回碰撞证据；
//  2. 替换工具包络后重跑 → 轨迹通过并发布新安全包；
//  3. 封存、幂等、重启恢复全部验证。
func runSmoke(dbPath string) error {
	_ = os.Remove(dbPath) // 从干净库开始
	app, err := service.NewApp(dbPath)
	if err != nil {
		return err
	}

	// 1) 登记机器人（2 关节平面臂）并激活
	robot, err := app.Robots.Create("demo-r2",
		2,
		[]model.JointLimit{{Min: -2.967, Max: 2.967}, {Min: -2.967, Max: 2.967}},
		1.5,   // max joint speed rad/s
		60.0,  // max force z N
		0.5,   // estop window sec
		[]float64{0.5, 0.4},
		model.Vec3{X: 0.05, Z: 0.1},
	)
	if err != nil {
		return fmt.Errorf("create robot: %w", err)
	}
	if _, err := app.Robots.Activate(robot.ID); err != nil {
		return fmt.Errorf("activate robot: %w", err)
	}

	// 2) 定义安全包络 v1：禁入球体位于第 12 秒工具尖端附近
	env1, err := app.Envelopes.Create(robot.ID, "guard-v1", "baseline forbidden cell")
	if err != nil {
		return fmt.Errorf("create envelope: %w", err)
	}
	if _, err := app.Envelopes.AddBody(env1.ID, "forbidden-cell",
		model.ShapeSphere,
		&model.Sphere{Center: model.Vec3{X: 0.54, Y: 0.75, Z: 0.1}, Radius: 0.05},
		nil, nil, nil); err != nil {
		return fmt.Errorf("add body: %w", err)
	}
	if _, err := app.Envelopes.Publish(env1.ID); err != nil {
		return fmt.Errorf("publish envelope: %w", err)
	}

	// 3) 上传轨迹与力采样
	pts := genPoints(0, 14, 0.5)
	smp := genSamples(0, 14, 0.5, 10.0)
	digest := trajectory.Digest(pts, smp)
	traj, err := app.Trajectories.Create(robot.ID, "traj-a", digest, 2)
	if err != nil {
		return fmt.Errorf("create trajectory: %w", err)
	}
	if _, err := app.Trajectories.AddPoints(traj.ID, pts); err != nil {
		return fmt.Errorf("add points: %w", err)
	}
	if _, err := app.Trajectories.AddSamples(traj.ID, smp); err != nil {
		return fmt.Errorf("add samples: %w", err)
	}
	if _, err := app.Trajectories.Finalize(traj.ID); err != nil {
		return fmt.Errorf("finalize: %w", err)
	}
	if res, err := app.Trajectories.Interpolate(traj.ID, 0.5); err != nil {
		return fmt.Errorf("interpolate: %w", err)
	} else if res.Inconclusive {
		return fmt.Errorf("unexpected inconclusive segments")
	}

	// 4) 验证 → 第 12 秒碰撞
	run1, err := app.Validations.Validate(traj.ID, 0.02)
	if err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	if run1.Result != model.ResultViolated {
		return fmt.Errorf("expected violated, got %s", run1.Result)
	}
	fv, run1b, err := app.Validations.FirstViolation(traj.ID)
	if err != nil {
		return fmt.Errorf("first violation: %w", err)
	}
	if fv.Type != model.ViolationCollision {
		return fmt.Errorf("expected collision violation, got %s", fv.Type)
	}
	if math.Abs(fv.T-12.0) > 0.51 {
		return fmt.Errorf("expected first violation near t=12s, got %.3f", fv.T)
	}
	if run1b.ID != run1.ID {
		return fmt.Errorf("first violation run mismatch")
	}
	// 生成证据报告并输出
	vs1, err := app.Validations.Violations(run1.ID)
	if err != nil {
		return fmt.Errorf("violations: %w", err)
	}
	rep := evidence.BuildReport(run1, vs1).WithRobot(robot.ID)
	fmt.Println(rep.Markdown())

	// 5) 替换工具包络：v2 只含远离轨迹的禁入球（不触发碰撞），v1 自动降级为替代
	env2, err := app.Envelopes.Create(robot.ID, "guard-v2", "cleared envelope")
	if err != nil {
		return fmt.Errorf("create envelope v2: %w", err)
	}
	if _, err := app.Envelopes.AddBody(env2.ID, "remote-cell",
		model.ShapeSphere,
		&model.Sphere{Center: model.Vec3{X: 10, Y: 10, Z: 10}, Radius: 0.5},
		nil, nil, nil); err != nil {
		return fmt.Errorf("add body v2: %w", err)
	}
	if _, err := app.Envelopes.Publish(env2.ID); err != nil {
		return fmt.Errorf("publish envelope v2: %w", err)
	}
	act, err := app.Envelopes.Active(robot.ID)
	if err != nil || act.ID != env2.ID {
		return fmt.Errorf("expected active envelope v2, got %v / %v", act, err)
	}

	// 6) 重跑 → 通过
	run2, err := app.Validations.Validate(traj.ID, 0.02)
	if err != nil {
		return fmt.Errorf("revalidate: %w", err)
	}
	if run2.Result != model.ResultPassed {
		return fmt.Errorf("expected passed, got %s", run2.Result)
	}

	// 7) 幂等（未封存）：相同摘要返回既有轨迹
	dup, err := app.Trajectories.Create(robot.ID, "traj-a-dup", digest, 2)
	if err != nil {
		return fmt.Errorf("idempotent create: %w", err)
	}
	if dup.ID != traj.ID {
		return fmt.Errorf("idempotent create returned different trajectory")
	}

	// 8) 封存
	archived, err := app.Trajectories.Archive(traj.ID)
	if err != nil {
		return fmt.Errorf("archive: %w", err)
	}
	if archived.Status != model.TrajectoryArchived {
		return fmt.Errorf("archive status mismatch")
	}

	// 9) 封存后相同摘要 → 派生新验证版本（旧记录不被改写）
	ver2, err := app.Trajectories.Create(robot.ID, "traj-a-ver2", digest, 2)
	if err != nil {
		return fmt.Errorf("new version create: %w", err)
	}
	if ver2.ID == traj.ID {
		return fmt.Errorf("archived trajectory must not be rewritten")
	}

	// 10) 重启恢复：关闭并重开同一数据库
	if err := app.Close(); err != nil {
		return err
	}
	app2, err := service.NewApp(dbPath)
	if err != nil {
		return fmt.Errorf("reopen db: %w", err)
	}
	defer app2.Close()

	trajB, err := app2.Trajectories.Get(traj.ID)
	if err != nil {
		return fmt.Errorf("reload trajectory: %w", err)
	}
	if trajB.Status != model.TrajectoryArchived || trajB.Digest != digest {
		return fmt.Errorf("trajectory not recovered (status=%s digest=%s)", trajB.Status, trajB.Digest)
	}
	envActB, err := app2.Envelopes.Active(robot.ID)
	if err != nil || envActB.ID != env2.ID {
		return fmt.Errorf("active envelope not recovered: %v / %v", envActB, err)
	}
	runB, err := app2.Validations.GetRun(run1.ID)
	if err != nil {
		return fmt.Errorf("reload run: %w", err)
	}
	if runB.ViolationCount == 0 || runB.FirstViolationT == nil {
		return fmt.Errorf("violation evidence not recovered")
	}
	vs, err := app2.Validations.Violations(run1.ID)
	if err != nil || len(vs) == 0 {
		return fmt.Errorf("violation list not recovered: %v", err)
	}
	if vs[0].Type != model.ViolationCollision {
		return fmt.Errorf("violation type mismatch after restart")
	}

	fmt.Printf("smoke ok: robot=%s traj=%s first_violation t=%.3fs type=%s run1=%s run2=%s active_env=%s\n",
		robot.ID, traj.ID, fv.T, fv.Type, run1.Result, run2.Result, env2.ID)
	return nil
}
