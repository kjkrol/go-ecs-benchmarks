package create2comp

import (
	"testing"

	"github.com/mlange-42/ark/ecs"
	"github.com/mlange-42/go-ecs-benchmarks/bench/comps"
)

func runArk(b *testing.B, n int) {
	world := ecs.NewWorld(1024)

	mapper := ecs.NewMap2[comps.Position, comps.Velocity](world)
	filter := ecs.NewFilter2[comps.Position, comps.Velocity](world)

	mapper.NewBatchFn(n, nil)
	world.RemoveEntities(filter.Batch(), nil)

	entities := make([]ecs.Entity, 0, n)

	initOne := func(pos *comps.Position, vel *comps.Velocity) {
		pos.X, pos.Y = 1, 2
		vel.X, vel.Y = 3, 4
	}

	for b.Loop() {
		for range n {
			e := mapper.NewEntityFn(initOne)
			// Just for fairness, because the others need to do that, too.
			entities = append(entities, e)
		}
		b.StopTimer()

		if n < 64 {
			// Speed up cleanup for low entity counts
			for i := len(entities) - 1; i >= 0; i-- {
				world.RemoveEntity(entities[i])
			}
		} else {
			world.RemoveEntities(filter.Batch(), nil)
		}

		entities = entities[:0]
		b.StartTimer()
	}
}

func runArkBatched(b *testing.B, n int) {
	world := ecs.NewWorld(1024)

	mapper := ecs.NewMap2[comps.Position, comps.Velocity](world)
	filter := ecs.NewFilter2[comps.Position, comps.Velocity](world)

	mapper.NewBatchFn(n, nil)
	world.RemoveEntities(filter.Batch(), nil)

	initBatch := func(_ ecs.Entity, pos *comps.Position, vel *comps.Velocity) {
		pos.X, pos.Y = 1, 2
		vel.X, vel.Y = 3, 4
	}

	for b.Loop() {
		mapper.NewBatchFn(n, initBatch)
		b.StopTimer()
		world.RemoveEntities(filter.Batch(), nil)
		b.StartTimer()
	}
}
