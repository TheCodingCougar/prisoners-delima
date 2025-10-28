package scenario

import (
	"context"
)

func One(ctx context.Context, agents []OneAgent, decisionChannel chan<- Round) []uint64 {
	scoreboard := make([]uint64, len(agents))
	numberOfRounds := 0
	for ctx.Err() == nil {
		numberOfRounds++
		thisMatchupHasAlreadyHappened := make([][]bool, len(agents))
		for i := range thisMatchupHasAlreadyHappened {
			thisMatchupHasAlreadyHappened[i] = make([]bool, len(agents))
		}
		round := Round{
			Matchups: make([]Matchup, 0),
		}
		for idA, a := range agents {
			for idB, b := range agents {
				if idA == idB {
					continue
				}
				if thisMatchupHasAlreadyHappened[idA][idB] {
					continue
				}
				choiceA := a.MakeChoice(idB)
				thisMatchupHasAlreadyHappened[idA][idB] = true
				thisMatchupHasAlreadyHappened[idB][idA] = true
				choiceB := b.MakeChoice(idA)
				a.ReceiveChoice(idB, choiceB)
				b.ReceiveChoice(idA, choiceA)
				round.Matchups = append(round.Matchups, Matchup{
					A: Player{
						Id:     idA,
						Choice: choiceA,
					},
					B: Player{
						Id:     idB,
						Choice: choiceB,
					},
				})
				if choiceA == Cooperate && choiceB == Cooperate {
					scoreboard[idA] += 3
					scoreboard[idB] += 3
					continue
				}
				if choiceA == Defect && choiceB == Defect {
					scoreboard[idA] += 1
					scoreboard[idB] += 1
					continue
				}
				if choiceA == Cooperate && choiceB == Defect {
					scoreboard[idB] += 5
					continue
				}
				if choiceA == Defect && choiceB == Cooperate {
					scoreboard[idA] += 5
					continue
				}
			}
		}
		decisionChannel <- round
	}
	close(decisionChannel)
	return scoreboard
}

type OneAgent interface {
	MakeChoice(counterpartId int) Choice
	ReceiveChoice(counterpartId int, counterpartChoice Choice)
	Name() string
}

type Choice int

const (
	NoChoice Choice = iota
	Cooperate
	Defect
	Donate
	Attack
)

var ChoiceToText = map[Choice]string{
	NoChoice:  "No Choice",
	Cooperate: "Cooperate",
	Defect:    "Defect",
	Donate:    "Donate",
	Attack:    "Attack",
}

type Round struct {
	Matchups    []Matchup
	ScoreDeltas []int
}

type Matchup struct {
	A Player
	B Player
}

type Player struct {
	Id     int
	Choice Choice
}
