package agents

import (
	"github.com/TheCodingCougar/prisoners-delima/scenario"
)

type AlwaysDefectAgent struct {
	name string
}

func NewAlwaysDefectAgent() *AlwaysDefectAgent {
	return &AlwaysDefectAgent{
		name: "Always Defect",
	}
}

func (agent *AlwaysDefectAgent) MakeChoice(_ int) scenario.Choice {
	return scenario.Defect
}

func (agent *AlwaysDefectAgent) ReceiveChoice(_ int, _ scenario.Choice) {

}

func (agent *AlwaysDefectAgent) Name() string {
	return agent.name
}
