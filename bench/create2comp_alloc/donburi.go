package create2compalloc

import (
	"testing"

	"github.com/mlange-42/go-ecs-benchmarks/bench/comps"
	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/component"
)

func runDonburi(b *testing.B, n int) {
	position := donburi.NewComponentType[comps.Position]()
	velocity := donburi.NewComponentType[comps.Velocity]()
	allIDs := []component.IComponentType{position, velocity}

	for b.Loop() {
		b.StopTimer()
		world := donburi.NewWorld()

		b.StartTimer()
		for range n {
			e := world.Create(allIDs...)
			entry := world.Entry(e)
			*position.Get(entry) = comps.Position{X: 1, Y: 2}
			*velocity.Get(entry) = comps.Velocity{X: 3, Y: 4}
		}
	}
}
