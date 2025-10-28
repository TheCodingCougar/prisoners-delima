# Prisoner's Delima Experiments

The [Prisoner's Delima](https://en.wikipedia.org/wiki/Prisoner%27s_dilemma) is a scenario in [Game Theory](https://en.wikipedia.org/wiki/Game_theory).
This [Veritasium video](https://www.youtube.com/watch?v=mScpHTIi-kM) covers what this server is aiming to do in various ways.

## Scenario 1 - Not implemented yet
It is as the video describes.
Each agent will choose to either cooperate or defect in a pairing matchup with every other agent in the game.
Each agent can employ whatever strategy it wants in order to come to whatever decision it wants.
The winner at the end of the game will be the one with the most points.
### Rules
1. If both agents cooperate, both agents will get +3 points
2. If one agent cooperates, and one agent defects, the defector will get +5 point while the cooperator will get +0 points.
3. If both agents defect, then both agents will get +1 point.
4. The length of play will be randomly determined and unknown to the agents.
5. Each agent will have 250ms to respond. Failure to respond will result in a random choice being made for that agent.
6. An agent that makes random choices, an agent that always chooses to cooperate, an agent that always chooses to defect, and an agent that chooses tit-for-tat will already be built, so be original!

## Scenario 2 - Not implemented yet
It is identical to Scenario 1 except for the following
1. If one agent cooperates and one agent defects, the defector will get +3 points while the cooperator will get -2 points.

## Scenario 3 - Not implemented yet
It is identical to Scenario 2 except for the following:
1. Each agent will start with a certain amount of points.
2. If an agent reaches 0 points, that agent is eliminated.
3. If an agent reaches double the amount of points, that agent can spawn a partner. The points that partners make will be summed up at the end as though they were all the same agent.

## Scenario 4 - Not implemented yet
It is identical to Scenario 3 except for the following:
1. A new option is available: donate.
   - If both agents choose to donate, it will be the same as if both agents choose to cooperate.
   - If one agent chooses to donate and the other agent chooses to cooperate, then the donator will get +0 points and the cooperator will get +6 points.
   - If one agent chooses to donate and the other agent chooses to defect, then the donator will get -3 points and the defector will get +6 points.
