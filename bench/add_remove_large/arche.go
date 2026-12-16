package addremovelarge

import (
	"testing"

	"github.com/mlange-42/arche/ecs"
	"github.com/mlange-42/go-ecs-benchmarks/bench/comps"
)

func runArche(b *testing.B, n int) {
	world := ecs.NewWorld(1024)

	posID := ecs.ComponentID[comps.Position](&world)
	velID := ecs.ComponentID[comps.Velocity](&world)
	ids := []ecs.ID{velID}

	allIDs := []ecs.ID{
		posID,
		ecs.ComponentID[comps.C1](&world),
		ecs.ComponentID[comps.C2](&world),
		ecs.ComponentID[comps.C3](&world),
		ecs.ComponentID[comps.C4](&world),
		ecs.ComponentID[comps.C5](&world),
		ecs.ComponentID[comps.C6](&world),
		ecs.ComponentID[comps.C7](&world),
		ecs.ComponentID[comps.C8](&world),
		ecs.ComponentID[comps.C9](&world),
		ecs.ComponentID[comps.C10](&world),
	}

	entities := make([]ecs.Entity, 0, n)
	for range n {
		entities = append(entities, world.NewEntity(allIDs...))
	}
	// Iterate once for more fairness
	for _, e := range entities {
		world.Add(e, ids...)
		*(*comps.Velocity)(world.Get(e, velID)) = comps.Velocity{X: 3, Y: 4}
	}
	for _, e := range entities {
		world.Remove(e, ids...)
	}

	for b.Loop() {
		for _, e := range entities {
			world.Add(e, ids...)
			*(*comps.Velocity)(world.Get(e, velID)) = comps.Velocity{X: 3, Y: 4}
		}
		for _, e := range entities {
			world.Remove(e, ids...)
		}
	}
}

func runArcheBatched(b *testing.B, n int) {
	world := ecs.NewWorld(1024)

	posID := ecs.ComponentID[comps.Position](&world)
	velID := ecs.ComponentID[comps.Velocity](&world)
	ids := []ecs.ID{velID}

	allIDs := []ecs.ID{
		posID,
		ecs.ComponentID[comps.C1](&world),
		ecs.ComponentID[comps.C2](&world),
		ecs.ComponentID[comps.C3](&world),
		ecs.ComponentID[comps.C4](&world),
		ecs.ComponentID[comps.C5](&world),
		ecs.ComponentID[comps.C6](&world),
		ecs.ComponentID[comps.C7](&world),
		ecs.ComponentID[comps.C8](&world),
		ecs.ComponentID[comps.C9](&world),
		ecs.ComponentID[comps.C10](&world),
	}

	world.Batch().New(n, allIDs...)

	filterPos := ecs.All(posID)
	filterPosVel := ecs.All(posID, velID)

	addVel := func() {
		query := world.Batch().AddQ(&filterPos, ids...)
		for query.Next() {
			*(*comps.Velocity)(query.Get(velID)) = comps.Velocity{X: 3, Y: 4}
		}
	}

	// Iterate once for more fairness
	addVel()
	world.Batch().Remove(&filterPosVel, ids...)

	for b.Loop() {
		addVel()
		world.Batch().Remove(&filterPosVel, ids...)
	}
}
