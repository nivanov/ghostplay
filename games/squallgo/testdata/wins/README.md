# Wins of the bot

Each NN.txt is a win of stage NN with 3 lives: the seed, then the actions (format in `wins_test.go`).
`go test ./games/squallgo` replays them. After a change of the rules or of `tuning.go`, record them again:

    go test ./games/squallgo -run TestRecordWins -record=all

Means of 48 games per player with 9 lives and at most 4 minutes (`-run TestMeasure -measure=all -v`).
"Average" is a player who reacts 15 ticks late, looks 30 ticks ahead, aims wrong by up to 12 dots,
misjudges the lead on moving targets and does not foresee hits of its own shots.
"In slots" is the largest part of the squads that sat in the storm at one time.
`TestStormsFormAndDive` keeps these limits for the storms.

| Stage | Full lost | s | Average lost | s | Won of 48 | Most in slots % | Dives | Squad bonuses |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 0.00 | 5 | 0.04 | 8 | 48 | 21 | 1.5 | 0.42 |
| 2 | 0.00 | 6 | 0.02 | 10 | 48 | 29 | 1.4 | 0.48 |
| 4 | 0.00 | 6 | 0.04 | 13 | 48 | 36 | 3.6 | 0.15 |
| 5 | 0.00 | 8 | 0.00 | 10 | 48 | 18 | 1.7 | 1.67 |
| 6 | 0.00 | 39 | 0.60 | 58 | 48 | - | - | - |
| 7 | 0.00 | 6 | 0.06 | 10 | 48 | 33 | 1.6 | 0.79 |
| 8 | 0.00 | 11 | 0.17 | 15 | 48 | 46 | 5.5 | 0.10 |
| 10 | 0.00 | 7 | 0.02 | 11 | 48 | 25 | 3.1 | 0.25 |
| 11 | 0.00 | 12 | 0.21 | 16 | 48 | 45 | 7.1 | 0.04 |
| 12 | 0.00 | 30 | 1.40 | 114 | 48 | - | - | - |
| 13 | 0.00 | 6 | 0.17 | 10 | 48 | 26 | 2.1 | 0.58 |
| 14 | 0.00 | 10 | 0.21 | 14 | 48 | 40 | 7.6 | 0.31 |
| 16 | 0.00 | 8 | 0.29 | 12 | 48 | 30 | 6.7 | 1.00 |
| 17 | 0.00 | 10 | 0.08 | 14 | 48 | 32 | 1.2 | 0.46 |
| 18 | 0.00 | 32 | 0.85 | 125 | 48 | - | - | - |
| 19 | 0.00 | 8 | 0.21 | 13 | 48 | 25 | 6.4 | 0.60 |
| 20 | 0.00 | 8 | 0.12 | 12 | 48 | 26 | 5.2 | 0.67 |
| 22 | 0.00 | 11 | 0.44 | 17 | 48 | 50 | 12.6 | 0.00 |
| 23 | 0.00 | 7 | 0.31 | 12 | 48 | 19 | 5.7 | 1.21 |
| 24 | 0.48 | 44 | 1.02 | 73 | 48 | - | - | - |
| 25 | 0.00 | 8 | 0.44 | 14 | 48 | 26 | 7.4 | 0.46 |
| 26 | 0.00 | 12 | 0.23 | 14 | 48 | 19 | 8.7 | 1.06 |
| 28 | 0.00 | 10 | 0.40 | 15 | 48 | 20 | 8.8 | 1.29 |
| 29 | 0.00 | 10 | 0.65 | 16 | 48 | 29 | 14.0 | 0.23 |
| 30 | 0.00 | 30 | 1.52 | 59 | 48 | - | - | - |
