package create2comp

import (
	"testing"

	"github.com/mlange-42/go-ecs-benchmarks/bench/comps"
	"github.com/unitoftime/ecs"
)

func runUot(b *testing.B, n int) {
	world := ecs.NewWorld()

	allIDs := []ecs.Component{
		ecs.C(comps.Position{X: 1, Y: 2}),
		ecs.C(comps.Velocity{X: 3, Y: 4}),
	}

	entities := make([]ecs.Id, 0, n)
	for range n {
		id := world.NewId()
		ecs.Write(world, id, allIDs...)
		entities = append(entities, id)
	}
	for _, e := range entities {
		ecs.Delete(world, e)
	}
	entities = entities[:0]

	for b.Loop() {
		for range n {
			id := world.NewId()
			ecs.Write(world, id, allIDs...)
			entities = append(entities, id)
		}
		b.StopTimer()
		for _, e := range entities {
			ecs.Delete(world, e)
		}
		entities = entities[:0]
		b.StartTimer()
	}
}
