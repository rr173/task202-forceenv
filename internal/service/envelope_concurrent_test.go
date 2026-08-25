package service

import (
	"sync"
	"testing"

	"task202-forceenv/internal/model"
)

// TestPublishConcurrentSingleActive 校验并发发布安全包络的不变量：
// 即便 20 个候选草稿并发发布，最终全局只有一个 active 包络，其余候选
// 全部进入 superseded 状态，所有请求稳定完成（无 panic、无挂起）。
func TestPublishConcurrentSingleActive(t *testing.T) {
	app, err := NewApp(t.TempDir() + "/concurrent.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	robot, err := app.Robots.Create("arm",
		1,
		[]model.JointLimit{{Min: -1, Max: 1}},
		1.5, 60, 0.5,
		[]float64{0.5},
		model.Vec3{X: 0.1},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Robots.Activate(robot.ID); err != nil {
		t.Fatal(err)
	}

	const n = 20
	// 每个候选各自带一个合法禁入球体，互不相同
	ids := make([]string, n)
	for i := 0; i < n; i++ {
		env, err := app.Envelopes.Create(robot.ID, "guard", "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := app.Envelopes.AddBody(env.ID, "cell",
			model.ShapeSphere,
			&model.Sphere{Center: model.Vec3{X: float64(i) + 10, Y: 10, Z: 10}, Radius: 0.5},
			nil, nil, nil); err != nil {
			t.Fatal(err)
		}
		ids[i] = env.ID
	}

	// 并发发布全部候选
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = app.Envelopes.Publish(ids[i])
		}(i)
	}
	wg.Wait()

	// 全部请求必须稳定完成：最后一个发布者成功（nil），其余被取代者返回 ErrInvalidState
	// （它们在持锁时发现自己已 superseded）。失败的请求是预期的"稳定完成"。
	successCnt, supersededErrCnt := 0, 0
	for i, e := range errs {
		if e == nil {
			successCnt++
		} else if e == model.ErrInvalidState {
			supersededErrCnt++
		} else {
			t.Fatalf("publish %d returned unexpected error: %v", i, e)
		}
	}
	if successCnt == 0 {
		t.Fatalf("expected at least one publish to succeed, got successCnt=%d", successCnt)
	}
	if successCnt+supersededErrCnt != n {
		t.Fatalf("not all requests completed stably: success=%d superseded=%d total=%d", successCnt, supersededErrCnt, n)
	}

	// 断言全局只有一个 active 包络
	activeSt := model.EnvelopeActive
	envs, err := app.Envelopes.List(robot.ID, &activeSt)
	if err != nil {
		t.Fatal(err)
	}
	if len(envs) != 1 {
		var statuses []string
		for _, e := range envs {
			statuses = append(statuses, string(e.Status))
		}
		t.Fatalf("expected exactly 1 active envelope, got %d: %+v", len(envs), statuses)
	}

	// 断言 Active() 返回的就是那唯一一个
	act, err := app.Envelopes.Active(robot.ID)
	if err != nil {
		t.Fatal(err)
	}
	if act.Status != model.EnvelopeActive {
		t.Fatalf("active envelope status = %s, want active", act.Status)
	}

	// 断言其余候选全部 superseded（落库状态正确）
	supSt := model.EnvelopeSuperseded
	sups, err := app.Envelopes.List(robot.ID, &supSt)
	if err != nil {
		t.Fatal(err)
	}
	if len(sups) != n-1 {
		t.Fatalf("expected %d superseded envelopes, got %d", n-1, len(sups))
	}
	for _, e := range sups {
		if e.Status != model.EnvelopeSuperseded {
			t.Fatalf("envelope %s status = %s, want superseded", e.ID, e.Status)
		}
	}
}
