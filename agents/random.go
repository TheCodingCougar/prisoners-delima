package agents

import (
	"math/rand"

	"github.com/TheCodingCougar/prisoners-delima/scenario"
)

type RandomAgent struct {
	name string
}

func NewRandomAgent() *RandomAgent {
	return &RandomAgent{
		name: "Random",
	}
}

func (agent *RandomAgent) MakeChoice(_ int) scenario.Choice {
	return scenario.Choice(rand.Intn(2) + 1)
}

func (agent *RandomAgent) ReceiveChoice(_ int, _ scenario.Choice) {

}

func (agent *RandomAgent) Name() string {
	return agent.name
}
