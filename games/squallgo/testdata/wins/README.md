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
| 1 | 0.00 | 11 | 0.17 | 14 | 48 | 64 | 3.7 | 0.00 |
| 2 | 0.00 | 14 | 0.12 | 19 | 48 | 65 | 4.3 | 0.00 |
| 4 | 0.00 | 18 | 0.15 | 23 | 48 | 77 | 6.6 | 0.00 |
| 5 | 0.00 | 15 | 0.06 | 22 | 48 | 68 | 5.9 | 0.00 |
| 6 | 0.00 | 39 | 0.60 | 58 | 48 | - | - | - |
| 7 | 0.00 | 13 | 0.19 | 22 | 48 | 70 | 6.6 | 0.00 |
| 8 | 0.00 | 21 | 0.31 | 29 | 48 | 81 | 11.2 | 0.00 |
| 10 | 0.00 | 19 | 0.27 | 26 | 48 | 79 | 10.6 | 0.00 |
| 11 | 0.00 | 21 | 0.48 | 32 | 48 | 83 | 14.0 | 0.00 |
| 12 | 0.00 | 30 | 1.40 | 114 | 48 | - | - | - |
| 13 | 0.00 | 13 | 0.15 | 18 | 48 | 64 | 5.5 | 0.00 |
| 14 | 0.00 | 18 | 0.44 | 28 | 48 | 78 | 11.9 | 0.00 |
| 16 | 0.00 | 14 | 0.25 | 22 | 48 | 71 | 8.7 | 0.02 |
| 17 | 0.00 | 17 | 0.25 | 29 | 48 | 74 | 6.1 | 0.00 |
| 18 | 0.00 | 32 | 0.85 | 125 | 48 | - | - | - |
| 19 | 0.00 | 17 | 0.42 | 25 | 48 | 73 | 11.9 | 0.00 |
| 20 | 0.00 | 17 | 0.31 | 24 | 48 | 69 | 10.8 | 0.00 |
| 22 | 0.00 | 22 | 0.77 | 33 | 48 | 85 | 23.8 | 0.00 |
| 23 | 0.00 | 17 | 0.73 | 24 | 48 | 62 | 12.2 | 0.00 |
| 24 | 0.48 | 44 | 1.02 | 73 | 48 | - | - | - |
| 25 | 0.00 | 21 | 1.17 | 30 | 48 | 84 | 23.9 | 0.00 |
| 26 | 0.00 | 22 | 0.69 | 29 | 48 | 74 | 21.5 | 0.00 |
| 28 | 0.00 | 21 | 1.04 | 31 | 48 | 67 | 24.4 | 0.00 |
| 29 | 0.00 | 25 | 1.08 | 35 | 48 | 80 | 29.2 | 0.00 |
| 30 | 0.02 | 29 | 1.25 | 54 | 48 | - | - | - |
