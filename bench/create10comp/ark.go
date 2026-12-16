package create10comp

import (
	"testing"

	"github.com/mlange-42/ark/ecs"
	"github.com/mlange-42/go-ecs-benchmarks/bench/comps"
)

func runArk(b *testing.B, n int) {
	world := ecs.NewWorld(1024)

	mapper := ecs.NewMap10[
		comps.C1, comps.C2, comps.C3, comps.C4, comps.C5,
		comps.C6, comps.C7, comps.C8, comps.C9, comps.C10,
	](world)
	filter := ecs.NewFilter0(world)

	mapper.NewBatchFn(n, nil)
	world.RemoveEntities(filter.Batch(), nil)

	entities := make([]ecs.Entity, 0, n)

	initOne := func(c1 *comps.C1, c2 *comps.C2, c3 *comps.C3, c4 *comps.C4, c5 *comps.C5, c6 *comps.C6, c7 *comps.C7, c8 *comps.C8, c9 *comps.C9, c10 *comps.C10) {
		c1.X, c1.Y = 1, 2
		c2.X, c2.Y = 1, 2
		c3.X, c3.Y = 1, 2
		c4.X, c4.Y = 1, 2
		c5.X, c5.Y = 1, 2
		c6.X, c6.Y = 1, 2
		c7.X, c7.Y = 1, 2
		c8.X, c8.Y = 1, 2
		c9.X, c9.Y = 1, 2
		c10.X, c10.Y = 1, 2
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

	mapper := ecs.NewMap10[
		comps.C1, comps.C2, comps.C3, comps.C4, comps.C5,
		comps.C6, comps.C7, comps.C8, comps.C9, comps.C10,
	](world)
	filter := ecs.NewFilter0(world)

	mapper.NewBatchFn(n, nil)
	world.RemoveEntities(filter.Batch(), nil)

	initBatch := func(_ ecs.Entity, c1 *comps.C1, c2 *comps.C2, c3 *comps.C3, c4 *comps.C4, c5 *comps.C5, c6 *comps.C6, c7 *comps.C7, c8 *comps.C8, c9 *comps.C9, c10 *comps.C10) {
		c1.X, c1.Y = 1, 2
		c2.X, c2.Y = 1, 2
		c3.X, c3.Y = 1, 2
		c4.X, c4.Y = 1, 2
		c5.X, c5.Y = 1, 2
		c6.X, c6.Y = 1, 2
		c7.X, c7.Y = 1, 2
		c8.X, c8.Y = 1, 2
		c9.X, c9.Y = 1, 2
		c10.X, c10.Y = 1, 2
	}

	for b.Loop() {
		mapper.NewBatchFn(n, initBatch)
		b.StopTimer()
		world.RemoveEntities(filter.Batch(), nil)
		b.StartTimer()
	}
}
