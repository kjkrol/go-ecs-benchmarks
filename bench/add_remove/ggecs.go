package addremove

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
	world := ecs.NewWorld(1024)
	world.Register(ecs.NewComponentRegistry[comps.Position](PositionComponentID))
	world.Register(ecs.NewComponentRegistry[comps.Velocity](VelocityComponentID))

	entities := make([]ecs.EntityID, 0, n)
	for i := 0; i < n; i++ {
		entities = append(entities, world.NewEntity(PositionComponentID))
	}

	// Iterate once for more fairness
	for _, e := range entities {
		world.AddComponent(e, VelocityComponentID)
		*(*comps.Velocity)(world.Component(e, VelocityComponentID)) = comps.Velocity{X: 3, Y: 4}
	}
	for _, e := range entities {
		world.RemComponent(e, VelocityComponentID)
	}

	for b.Loop() {
		for _, e := range entities {
			world.AddComponent(e, VelocityComponentID)
			*(*comps.Velocity)(world.Component(e, VelocityComponentID)) = comps.Velocity{X: 3, Y: 4}
		}
		for _, e := range entities {
			world.RemComponent(e, VelocityComponentID)
		}
	}
}
