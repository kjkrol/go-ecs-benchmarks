package create2comp

import (
	"testing"

	"github.com/mlange-42/arche/ecs"
	"github.com/mlange-42/go-ecs-benchmarks/bench/comps"
)

func runArche(b *testing.B, n int) {
	world := ecs.NewWorld(1024)

	posID := ecs.ComponentID[comps.Position](&world)
	velID := ecs.ComponentID[comps.Velocity](&world)
	ids := []ecs.ID{posID, velID}

	ecs.NewBuilder(&world, ids...).NewBatch(n)
	world.Batch().RemoveEntities(ecs.All(ids...))

	entities := make([]ecs.Entity, 0, n)

	for b.Loop() {
		for range n {
			e := world.NewEntity(ids...)
			*(*comps.Position)(world.Get(e, posID)) = comps.Position{X: 1, Y: 2}
			*(*comps.Velocity)(world.Get(e, velID)) = comps.Velocity{X: 3, Y: 4}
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
			world.Batch().RemoveEntities(ecs.All(ids...))
		}

		entities = entities[:0]
		b.StartTimer()
	}
}

func runArcheBatched(b *testing.B, n int) {
	world := ecs.NewWorld(1024)

	posID := ecs.ComponentID[comps.Position](&world)
	velID := ecs.ComponentID[comps.Velocity](&world)
	ids := []ecs.ID{posID, velID}

	ecs.NewBuilder(&world, ids...).NewBatch(n)
	world.Batch().RemoveEntities(ecs.All(ids...))

	for b.Loop() {
		query := ecs.NewBuilder(&world, ids...).NewBatchQ(n)
		for query.Next() {
			*(*comps.Position)(query.Get(posID)) = comps.Position{X: 1, Y: 2}
			*(*comps.Velocity)(query.Get(velID)) = comps.Velocity{X: 3, Y: 4}
		}
		b.StopTimer()
		world.Batch().RemoveEntities(ecs.All(ids...))
		b.StartTimer()
	}
}
