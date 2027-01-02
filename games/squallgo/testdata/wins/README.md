# Wins of the bot

Each NN.txt is a win of stage NN with 3 lives: the seed, then the actions (format in `wins_test.go`).
`go test ./games/squallgo` replays them. After a change of the rules or of `tuning.go`, record them again:

    go test ./games/squallgo -run TestRecordWins -record=all

Lives lost and seconds per stage, means of 16 games with enough lives to finish
(`-run TestMeasure -measure=all -v`). "Average" is a player who reacts 15 ticks late,
looks 30 ticks ahead, aims a few dots wrong and does not foresee hits of its own shots.

| Stage | Full bot lost | s | Average lost | s | Average won |
| --- | --- | --- | --- | --- | --- |
| 1 | 0.00 | 37 | 0.00 | 38 | 16/16 |
| 2 | 0.00 | 37 | 0.00 | 37 | 16/16 |
| 4 | 0.00 | 45 | 0.00 | 48 | 16/16 |
| 5 | 0.00 | 44 | 0.00 | 44 | 16/16 |
| 6 | 0.00 | 95 | 0.81 | 94 | 16/16 |
| 7 | 0.00 | 43 | 0.06 | 44 | 16/16 |
| 8 | 0.00 | 48 | 0.00 | 48 | 16/16 |
| 10 | 0.00 | 49 | 0.00 | 53 | 16/16 |
| 11 | 0.00 | 49 | 0.00 | 48 | 16/16 |
| 12 | 0.00 | 30 | 0.44 | 92 | 16/16 |
| 13 | 0.00 | 49 | 0.00 | 46 | 16/16 |
| 14 | 0.00 | 39 | 0.12 | 40 | 16/16 |
| 16 | 0.00 | 47 | 0.12 | 49 | 16/16 |
| 17 | 0.00 | 50 | 0.19 | 49 | 16/16 |
| 18 | 0.00 | 71 | 1.75 | 174 | 15/16 |
| 19 | 0.00 | 39 | 0.38 | 41 | 16/16 |
| 20 | 0.00 | 49 | 0.06 | 48 | 16/16 |
| 22 | 0.00 | 49 | 0.56 | 49 | 16/16 |
| 23 | 0.00 | 50 | 0.69 | 51 | 16/16 |
| 24 | 0.38 | 58 | 1.62 | 109 | 16/16 |
| 25 | 0.00 | 37 | 0.69 | 41 | 16/16 |
| 26 | 0.00 | 50 | 0.44 | 53 | 16/16 |
| 28 | 0.00 | 50 | 0.94 | 58 | 16/16 |
| 29 | 0.00 | 67 | 1.19 | 74 | 16/16 |
| 30 | 0.38 | 43 | 1.62 | 88 | 16/16 |
