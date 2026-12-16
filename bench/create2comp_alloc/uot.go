package create2compalloc

import (
	"testing"

	"github.com/mlange-42/go-ecs-benchmarks/bench/comps"
	"github.com/unitoftime/ecs"
)

func runUot(b *testing.B, n int) {
	for b.Loop() {
		b.StopTimer()
		world := ecs.NewWorld()

		allIDs := []ecs.Component{
			ecs.C(comps.Position{X: 1, Y: 2}),
			ecs.C(comps.Velocity{X: 3, Y: 4}),
		}

		b.StartTimer()
		for range n {
			id := world.NewId()
			ecs.Write(world, id, allIDs...)
		}
	}
}
