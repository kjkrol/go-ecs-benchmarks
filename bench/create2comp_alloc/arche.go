package create2compalloc

import (
	"testing"

	"github.com/mlange-42/arche/ecs"
	"github.com/mlange-42/go-ecs-benchmarks/bench/comps"
)

func runArche(b *testing.B, n int) {
	for b.Loop() {
		b.StopTimer()
		world := ecs.NewWorld(1024)

		posID := ecs.ComponentID[comps.Position](&world)
		velID := ecs.ComponentID[comps.Velocity](&world)
		ids := []ecs.ID{posID, velID}

		b.StartTimer()
		for range n {
			e := world.NewEntity(ids...)
			*(*comps.Position)(world.Get(e, posID)) = comps.Position{X: 1, Y: 2}
			*(*comps.Velocity)(world.Get(e, velID)) = comps.Velocity{X: 3, Y: 4}
		}
	}
}

func runArcheBatched(b *testing.B, n int) {
	for b.Loop() {
		b.StopTimer()
		world := ecs.NewWorld(1024)

		posID := ecs.ComponentID[comps.Position](&world)
		velID := ecs.ComponentID[comps.Velocity](&world)
		ids := []ecs.ID{posID, velID}

		b.StartTimer()
		query := ecs.NewBuilder(&world, ids...).NewBatchQ(n)
		for query.Next() {
			*(*comps.Position)(query.Get(posID)) = comps.Position{X: 1, Y: 2}
			*(*comps.Velocity)(query.Get(velID)) = comps.Velocity{X: 3, Y: 4}
		}
	}
}
