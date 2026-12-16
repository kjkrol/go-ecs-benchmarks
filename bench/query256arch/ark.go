package query256arch

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/mlange-42/ark/ecs"
	"github.com/mlange-42/go-ecs-benchmarks/bench/comps"
)

func runArk(b *testing.B, n int) {
	world := ecs.NewWorld(1024)

	posID := ecs.ComponentID[comps.Position](world)
	_ = ecs.ComponentID[comps.Velocity](world)
	c1ID := ecs.ComponentID[comps.C1](world)
	c2ID := ecs.ComponentID[comps.C2](world)
	c3ID := ecs.ComponentID[comps.C3](world)
	c4ID := ecs.ComponentID[comps.C4](world)
	c5ID := ecs.ComponentID[comps.C5](world)
	c6ID := ecs.ComponentID[comps.C6](world)
	c7ID := ecs.ComponentID[comps.C7](world)
	c8ID := ecs.ComponentID[comps.C8](world)

	extraIDs := []ecs.ID{c1ID, c2ID, c3ID, c4ID, c5ID, c6ID, c7ID, c8ID}

	mapper := ecs.NewMap2[comps.Position, comps.Velocity](world)
	mapper.NewBatchFn(n, func(_ ecs.Entity, _ *comps.Position, vel *comps.Velocity) {
		vel.X, vel.Y = 1, 1
	})

	ids := []ecs.ID{}
	for i := range n * 4 {
		ids = append(ids, posID)
		for j, id := range extraIDs {
			m := 1 << j
			if i&m == m {
				ids = append(ids, id)
			}
		}
		world.Unsafe().NewEntity(ids...)

		ids = ids[:0]
	}

	filter := ecs.NewFilter2[comps.Position, comps.Velocity](world)

	loop := func() {
		query := filter.Query()
		for query.Next() {
			pos, vel := query.Get()
			pos.X += vel.X
			pos.Y += vel.Y
		}
	}
	for b.Loop() {
		loop()
	}

	sum := 0.0
	query := filter.Query()
	for query.Next() {
		pos, _ := query.Get()
		sum += pos.X + pos.Y
	}
	if sum != float64(n*b.N*2) {
		panic(fmt.Sprintf("Expected sum %d, got %.2f", n*b.N*2, sum))
	}
	runtime.KeepAlive(sum)
}

func runArkTables(b *testing.B, n int) {
	world := ecs.NewWorld(1024)

	posID := ecs.ComponentID[comps.Position](world)
	_ = ecs.ComponentID[comps.Velocity](world)
	c1ID := ecs.ComponentID[comps.C1](world)
	c2ID := ecs.ComponentID[comps.C2](world)
	c3ID := ecs.ComponentID[comps.C3](world)
	c4ID := ecs.ComponentID[comps.C4](world)
	c5ID := ecs.ComponentID[comps.C5](world)
	c6ID := ecs.ComponentID[comps.C6](world)
	c7ID := ecs.ComponentID[comps.C7](world)
	c8ID := ecs.ComponentID[comps.C8](world)

	extraIDs := []ecs.ID{c1ID, c2ID, c3ID, c4ID, c5ID, c6ID, c7ID, c8ID}

	mapper := ecs.NewMap2[comps.Position, comps.Velocity](world)
	mapper.NewBatchFn(n, func(_ ecs.Entity, _ *comps.Position, vel *comps.Velocity) {
		vel.X, vel.Y = 1, 1
	})

	ids := []ecs.ID{}
	for i := range n * 4 {
		ids = append(ids, posID)
		for j, id := range extraIDs {
			m := 1 << j
			if i&m == m {
				ids = append(ids, id)
			}
		}
		world.Unsafe().NewEntity(ids...)

		ids = ids[:0]
	}

	filter := ecs.NewFilter2[comps.Position, comps.Velocity](world)

	loop := func() {
		query := filter.Query()
		for query.NextTable() {
			positions, velocities := query.GetColumns()
			for i := range positions {
				pos, vel := &positions[i], &velocities[i]
				pos.X += vel.X
				pos.Y += vel.Y
			}
		}
	}
	for b.Loop() {
		loop()
	}

	sum := 0.0
	query := filter.Query()
	for query.Next() {
		pos, _ := query.Get()
		sum += pos.X + pos.Y
	}
	if sum != float64(n*b.N*2) {
		panic(fmt.Sprintf("Expected sum %d, got %.2f", n*b.N*2, sum))
	}
	runtime.KeepAlive(sum)
}
