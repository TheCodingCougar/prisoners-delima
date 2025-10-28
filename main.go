package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"time"

	"github.com/TheCodingCougar/prisoners-delima/agents"
	"github.com/TheCodingCougar/prisoners-delima/scenario"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	playerCount := 4
	players := make([]scenario.OneAgent, 0, playerCount)
	players = append(players, agents.NewAlwaysCooperateAgent())
	players = append(players, agents.NewRandomAgent())
	players = append(players, agents.NewAlwaysDefectAgent())
	players = append(players, agents.NewTitForTatAgent(playerCount))
	summary := Summary{
		Scenario: "Scenario One",
		Rounds:   make([]scenario.Round, 0),
	}
	for i, player := range players {
		summary.Players[i] = player.Name()
	}
	roundChannel := make(chan scenario.Round)
	go func() {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		summary.ScoreBoard = scenario.One(ctx, players, roundChannel)
	}()
	roundCounter := 0
	for round := range roundChannel {
		fmt.Printf("Round %d\n", roundCounter)
		for _, matchup := range round.Matchups {
			fmt.Printf("\t%s vs %s: %s %s\n", players[matchup.A.Id].Name(), players[matchup.B.Id].Name(), scenario.ChoiceToText[matchup.A.Choice], scenario.ChoiceToText[matchup.B.Choice])
		}
		roundCounter++
	}
	playerRankings := make([]int, playerCount)
	for i := range playerRankings {
		playerRankings[i] = i
	}
	sort.Slice(playerRankings, func(i, j int) bool {
		return summary.ScoreBoard[playerRankings[i]] > summary.ScoreBoard[playerRankings[j]]
	})
	printer := message.NewPrinter(language.English)
	for i := range playerRankings {
		_, _ = printer.Printf("%s: %d\n", players[playerRankings[i]].Name(), scoreboard[playerRankings[i]])
	}
}

type Summary struct {
	Scenario   string
	Players    []string
	ScoreBoard []uint64
	Rounds     []scenario.Round
}
