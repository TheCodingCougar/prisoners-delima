package agents

import (
	"github.com/TheCodingCougar/prisoners-delima/scenario"
)

type TitForTatAgent struct {
	name            string
	previousActions []scenario.Choice
}

func NewTitForTatAgent(numberOfCounterparts int) *TitForTatAgent {
	previousChoices := make([]scenario.Choice, numberOfCounterparts)
	for i := range numberOfCounterparts {
		previousChoices[i] = scenario.Cooperate
	}
	return &TitForTatAgent{
		name:            "Tit For Tat",
		previousActions: previousChoices,
	}
}

func (agent *TitForTatAgent) MakeChoice(counterpartId int) scenario.Choice {
	return agent.previousActions[counterpartId]
}

func (agent *TitForTatAgent) ReceiveChoice(counterpartId int, counterpartChoice scenario.Choice) {
	agent.previousActions[counterpartId] = counterpartChoice
}

func (agent *TitForTatAgent) Name() string {
	return agent.name
}
