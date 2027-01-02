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
| 1 | 0.00 | 10 | 0.15 | 15 | 48 | 66 | 3.8 | 0.00 |
| 2 | 0.00 | 12 | 0.21 | 18 | 48 | 62 | 4.2 | 0.00 |
| 4 | 0.00 | 16 | 0.21 | 25 | 48 | 75 | 6.7 | 0.00 |
| 5 | 0.00 | 16 | 0.12 | 27 | 47 | 55 | 8.9 | 0.00 |
| 6 | 0.00 | 74 | 0.54 | 108 | 48 | - | - | - |
| 7 | 0.00 | 14 | 0.23 | 22 | 48 | 57 | 6.8 | 0.00 |
| 8 | 0.00 | 25 | 0.33 | 41 | 48 | 70 | 17.1 | 0.00 |
| 10 | 0.00 | 22 | 0.27 | 53 | 43 | 76 | 12.8 | 0.00 |
| 11 | 0.00 | 21 | 0.21 | 40 | 47 | 72 | 17.2 | 0.00 |
| 12 | 0.00 | 28 | 0.71 | 97 | 47 | - | - | - |
| 13 | 0.00 | 13 | 0.25 | 16 | 48 | 56 | 3.8 | 0.00 |
| 14 | 0.00 | 20 | 0.27 | 30 | 48 | 72 | 13.5 | 0.00 |
| 16 | 0.00 | 15 | 0.29 | 29 | 47 | 65 | 11.3 | 0.00 |
| 17 | 0.00 | 20 | 0.29 | 40 | 48 | 75 | 10.3 | 0.00 |
| 18 | 0.00 | 33 | 0.58 | 101 | 48 | - | - | - |
| 19 | 0.00 | 17 | 0.35 | 36 | 47 | 68 | 17.4 | 0.00 |
| 20 | 0.00 | 16 | 0.25 | 21 | 48 | 50 | 8.5 | 0.00 |
| 22 | 0.00 | 31 | 0.69 | 42 | 48 | 81 | 29.7 | 0.00 |
| 23 | 0.00 | 17 | 0.46 | 21 | 48 | 53 | 9.6 | 0.00 |
| 24 | 0.42 | 44 | 2.65 | 116 | 48 | - | - | - |
| 25 | 0.00 | 21 | 0.96 | 46 | 46 | 82 | 27.7 | 0.00 |
| 26 | 0.00 | 21 | 0.48 | 31 | 48 | 82 | 20.2 | 0.00 |
| 28 | 0.00 | 23 | 0.58 | 37 | 48 | 60 | 23.9 | 0.00 |
| 29 | 0.00 | 35 | 1.02 | 37 | 48 | 70 | 29.5 | 0.00 |
| 30 | 0.02 | 30 | 1.29 | 122 | 43 | - | - | - |
