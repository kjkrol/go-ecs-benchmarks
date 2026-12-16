package create2compalloc

import (
	"testing"

	ecs "github.com/marioolofo/go-gameengine-ecs"
	"github.com/mlange-42/go-ecs-benchmarks/bench/comps"
)

// Component IDs
const (
	PositionComponentID ecs.ComponentID = iota
	VelocityComponentID
)

func runGGEcs(b *testing.B, n int) {
	for b.Loop() {
		b.StopTimer()
		world := ecs.NewWorld(1024)
		world.Register(ecs.NewComponentRegistry[comps.Position](PositionComponentID))
		world.Register(ecs.NewComponentRegistry[comps.Velocity](VelocityComponentID))

		allIDs := []ecs.ComponentID{
			PositionComponentID,
			VelocityComponentID,
		}

		b.StartTimer()
		for range n {
			e := world.NewEntity(allIDs...)
			*(*comps.Position)(world.Component(e, PositionComponentID)) = comps.Position{X: 1, Y: 2}
			*(*comps.Velocity)(world.Component(e, VelocityComponentID)) = comps.Velocity{X: 3, Y: 4}
		}
	}
}
