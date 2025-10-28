package agents

import (
	"github.com/TheCodingCougar/prisoners-delima/scenario"
)

type AlwaysCooperateAgent struct {
	name string
}

func NewAlwaysCooperateAgent() *AlwaysCooperateAgent {
	return &AlwaysCooperateAgent{
		name: "Always Cooperate",
	}
}

func (agent *AlwaysCooperateAgent) MakeChoice(_ int) scenario.Choice {
	return scenario.Cooperate
}

func (agent *AlwaysCooperateAgent) ReceiveChoice(_ int, _ scenario.Choice) {

}

func (agent *AlwaysCooperateAgent) Name() string {
	return agent.name
}
