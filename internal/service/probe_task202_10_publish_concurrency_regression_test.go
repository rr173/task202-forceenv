package service_test

import (
	"sync"
	"testing"

	"task202-forceenv/internal/model"
	"task202-forceenv/internal/service"
)

func TestConcurrentEnvelopePublishLeavesOneActive(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/publish.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	robot, err := app.Robots.Create("publish-arm", 1, []model.JointLimit{{Min: -2, Max: 2}}, 10, 20, 0.5, []float64{1}, model.Vec3{X: 0.1})
	if err != nil {
		t.Fatal(err)
	}
	const workers = 20
	ids := make([]string, 0, workers)
	for i := 0; i < workers; i++ {
		env, err := app.Envelopes.Create(robot.ID, "candidate", "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := app.Envelopes.AddBody(env.ID, "body", model.ShapeSphere, &model.Sphere{Center: model.Vec3{X: float64(i + 1)}, Radius: 0.2}, nil, nil, nil); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, env.ID)
	}
	start := make(chan struct{})
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			<-start
			_, err := app.Envelopes.Publish(id)
			errs <- err
		}(id)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	status := model.EnvelopeActive
	active, err := app.Envelopes.List(robot.ID, &status)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 1 {
		t.Fatalf("active envelope count = %d, want 1", len(active))
	}
}
