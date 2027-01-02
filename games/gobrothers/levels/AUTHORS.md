# Notes for map authors

Delete when all levels are done. Examples: 1-2 lifts, 1-3 flues and a bonus
room, 1-4 castle, 2-3 water, 3-4 loop.
## A fast way of working
- One small Python script per level in your scratch folder: a grid of 13 rows with
  `put(col, row, text)` and `fill(col, col2, row, row2, ch)`, and it writes the file.
- After each change, from the repo root (all of it takes a few seconds):
  `go test ./games/gobrothers -run Maps/3-2`, then `-run Search -search 3-2` (also
  `-quest 2`), `-run Rule4 -rule4 3-2`, `-run Worse -worse 3-2`, each with `-v`.
- `-run Show -show <id> -v` draws the way of the bot. Read it: is the idea used?
- `-worse -v` says in which stretch of 10 columns lives were lost. Tune there.
- After a change, record both wins again (`-fallback` too: 1-1, 2-3, 3-1, 4-3, 5-4).
## Distances
- Rows: ground 11-12, the player stands in row 10, blocks to hit in row 7.
- Gaps of 2-3 are relaxed, 4 needs care. A gap of 4 next to an enemy or with a
  2-wide landing is where the worse bot dies most.
- A wall or ledge of 2-3 tiles is easy, 4 is the limit of a standing jump.
- Lives lost by the worse bot in 20 games, first quest: 1-1 0, 1-2 13, 1-3 6,
  1-4 22, 2-3 19, 3-4 28. Quest 2 is harder, mostly at lifts (2 wide there).
## Lifts
- `vertical -4` goes up from the start row. `horizontal 5` with width 3 covers
  `col` to `col+7`: leave gaps of 1-2 tiles to the ground at both ends.
- Introduce a lift over solid ground, then make one needed (a gap over 7 tiles).
## Flues and rooms
- `flue: 98 room keg 3`: without a rim in column 3 of the room the player drops in
  from the top, so put ground below. A lying flue is the easy way out:
  `lying: 12 9 4` and `exit: 12 main 148`, with an upright flue at main column 148.
- Room chimes count for the 20 to 60. `TestRooms` enters and leaves each room.
## Castles
- Floor 11-12 and ceiling 0-1 of `X`. Pit: row 11 empty, `^` in row 12, 3 wide.
- A Sparkwheel with its center in row 8 or 9 sweeps the floor and is very hard.
  Row 6 is safe to walk under and catches jumps: use that to show one first.
- End: raise the floor to row 10 (`fill rows 10-12`), a bridge of 14 `=` in row
  10 over `^` in row 12, `G` in row 9 three columns before its right end, then
  floor again with `!` two columns behind the bridge and a wall after it.
- Castle ends easily fail the check of 24 equal columns: vary ceiling and approach.
- Embers: `k` in the cell above a `^`. `*` is an Ember only in the second quest.
## Loops
- `loop: 44 94 at 68 right 1 ways 2-5 7-10`: a shelf in row 6 splits the corridor,
  a step of 2x2 at columns `from`..`from+1` leads up, the shelf starts at `from+4`.
- Draw columns `from-7`..`from+9` and `to-7`..`to+9` with one function. The shelf
  ends 8 or more columns before `to`, and after `to` starts again for a few.
- No chimes, drums, full bricks or lifts from `from` to `to`, nor chimes in the
  9 columns after `to` (the check of equal looks fails).
## Water
- `kind: water` needs no `water:` lines. Gaps and block heights are not checked:
  a pit is a hole in rows 11-12 with `current: col width` above it.
- Pillars from the floor (up to row 5) and from the top (down to row 5) in turn
  make a slalom. The surface is row 1.
- Few enemies are harmless. Two jellies next to a pit are deadly.
## The bot
- It wins these in under 1 s. If it can't win: no way back, ledge over 4, gap over 7?
- It ignores chimes and secrets, and takes flues only if there is no other way.
- It jumps on whatever is solid: don't let the player get on top of a ceiling.
