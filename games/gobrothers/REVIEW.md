# GoBrothers playtest and review

On January 1, 2027, I verified all 32 levels on the local `gobrothers` branch. Run `go run ./games/gobrothers` in a terminal of at least 96x41. For the revised castle, add `-level 6-4` and optionally `-quest 2`.

## Difficulty

Each cell is the number of lives lost in quest 1 / quest 2, in 20 games per quest. I used the same seeds, 1 through 20, for every level. The weaker bot decides every 15 ticks, looks 45 ticks ahead, scores moves by estimated distance to the goal and chooses randomly one time in 20. It counts each death once and keeps the world's remaining lives, including extra lives, and halfway progress. I checked repeatability and exhaustion of the initial lives on a map with an impassable gap.

| World | Level 1 | Level 2 | Level 3 | Castle |
| --- | ---: | ---: | ---: | ---: |
| 1 | 2 / 6 | 8 / 21 | 11 / 17 | 24 / 29 |
| 2 | 20 / 14 | 13 / 16 | 11 / 11 | 21 / 41 |
| 3 | 26 / 29 | 20 / 13 | 23 / 8 | 37 / 33 |
| 4 | 23 / 18 | 15 / 20 | 18 / 25 | 36 / 57 |
| 5 | 15 / 15 | 28 / 38 | 13 / 11 | 32 / 45 |
| 6 | 29 / 28 | 31 / 36 | 39 / 53 | 46 / 56 |
| 7 | 34 / 38 | 29 / 24 | 32 / 32 | 38 / 55 |
| 8 | 45 / 52 | 41 / 44 | 44 / 42 | 46 / 58 |

Every castle had the most losses in its world in both quests. In Slagg's Keep I kept the three routes and varied the clearances, wheel directions and Ember crossings after the loop. The previous counts were 24 / 26. The new counts were 46 / 56, with 6 / 3 games won. I recorded both wins again. I left physics and player rules unchanged.

The first-quest results above the informal ranges were 1-4 and 3-4. Below them were 4-2, 4-3, 5-1, 5-3, 6-1 and 7-2. In 2-1 the bot lost fewer lives in quest 2, as it did in several other levels. A person should judge difficulty. In earlier work the authors added a step before halfway in 5-3 to avoid a possible trap.

## What the tests establish

- In 69 replays the player started small, used the real world ticks and finished without a death or warp. I checked file coverage against the level table, including world 5. Missing files, parse errors, wrong headers, noncanonical text and unfinished runs fail. A valid alternate winning recording can pass. I verified gameplay and the recording format. I did not compare files against stored checksums.
- All five previous fallback files failed input validation at tick 0 or 6. I regenerated 1-1, 2-3, 3-1, 4-3 and 5-4 with `-search -fallback`. In the ordinary tests I now check that at least one sequence of at most one key per frame can produce each recording through the rope or lever. I used the game's repeat filter, first half-second restrictions, jump gap and run pulse. The long fallback jump lasts 60 ticks. Ordinary wins prove world playability. The bot can release jump for a single tick between six-tick moves, so these wins alone do not prove exact held-key timing at 30 frames per second.
- With `-rule4` I checked 20 playable states per level per quest, 1,280 total. I used a random prefix of a recorded win and up to four seconds of random input. Previously some attempts ended before the search. I now resample those. At 4-2 column 109 I checked every sequence of five bot moves and found a forced loss within 30 ticks. In long wrong corridors the bot now aims for the loop reset. In short ones it can still try to turn back. I tested both 6-4 and 8-4 after that change.
- Normal tests cover a deep pit with a floor, a sealed room, a roofed pool, an unavoidable fall and a wrong corridor. Full sampled searches require the flag as specified. Rare paths, particular scroll positions, bonus rooms, other seeds and other forms can escape sampling. Limited search and approximate states can also give a false alarm. The samples do not prove that every reachable position is safe.
- I reviewed the three similar stretches of 24 columns. At 3-4 column 153 and 1-4 column 124 the bridge ends differ in the ceiling. At 7-4 column 148 and 1-4 column 118 the differences include the blocks and Warden position. At 2-3 column 144 and 1-2 column 139 the common part is the permitted end staircase, with different ground and enemies. I kept them. The exact comparison misses mirrors and near copies.
- I inspected three gameplay images per level in worlds 5 and 6, the revised 6-4 again, and character, enemy and Warden sheets. I used no original-game material. I relied on prior reviews for areas outside this pass. I did not reread every file or independently reproduce every earlier visual check.

## Frame costs

On an Apple M4 Max, after the parallel searches finished, I measured 120 scrolling frames per level at each size in quest 1. In both sizes 8-4 had the highest median byte count and highest mean frame time. The replay times include the byte counter. Neither timing includes terminal display latency.

| Size | Highest median bytes | Limit | Highest replay mean | Slowest busy benchmark | Time limit |
| --- | ---: | ---: | ---: | ---: | ---: |
| 96x41 | 34,262 | 60,000 | 0.374 ms | 0.234 ms | 10 ms |
| 200x60 | 72,731 | 120,000 | 0.950 ms | 0.641 ms | 20 ms |

I ran `BenchmarkFrame` for surface, underground, treetops, water and castle. The castle was slowest at both sizes. Demo loading averaged 0.036 ms. I verified all three demo wins and transitions. I corrected the end hold from 120 frames to 60. There is no live search on the title. A mean load time cannot rule out an occasional stall.

I reran the 96x41 synthetic writer comparison. Flat areas went from 35,615 to 7,722 bytes per frame and full texture from 192,319 to 169,102. Earlier measurements before the final art were about 10 KB and 20 KB at the two sizes. I have no pre-change timing of the finished game.

The writer change includes `terminal.go`, `internal/ansi`, `internal/term`, tests and the migration note. Cursor positions are omitted only between adjacent printable ASCII characters because half blocks can occupy two columns. The writer review found no engine bug. If the terminal shrinks during output, a single frame could wrap. I did not test that race. I made no engine changes in this pass.

## Implementation choices and limits

These include decisions from the earlier milestones.

- Gravity continues after the fall speed resets to 16,384 to match the jump table. A runner can step up two units to cross a one-tile gap. A kicked shell still bounces off the far side. For stomps the starting foot position counts, and two stomps can occur in one tick. A spring bounce retains spring gravity. A held jump out of water gives a standing jump onto the bank. A large player can slide out of a low dead end in the opposite direction.
- Eels take 16 ticks each to rise and sink, besides 60 up and 60 down. Darts in 7-1 jump every 120 ticks. A replacement Magpie enters from the right faster than a runner. The 25% quest increase applies to walking and rolling enemies except kicked shells. In 2-2, 7-2 and 7-3 the enemy counts are 30, 30 and 34, above the design guide.
- A flue freezes play and time for 48 ticks. On paired lifts the player, awake enemies and items have equal weight. Any weight starts a falling lift. Rope height is from the lower edge to the feet. After five sparks the lever is still needed. The empty Hush can hurt the player but throws nothing. After the lever, time earns points without extra bells.
- In note loops the lamps are visible only inside the room. The bot treats water row 0 as open, so the walls of 7-3 start there. Some one-tile stones in 8-2 can be jumped over. Embers live in bronze gaps and are exempt from the first-enemy gap check.
- The game paints its own effects. Actors stay outside the light map for readability. Dark scenes have light outlines. The world 2 outline contrast against the upper sky is 2.77, below the target of 3. One outline color could not reach 3 against both ends of the sky. Dark skies and deep water can appear gray in 256 colors.
- The surface and night music have 32 bars to fit the 24 MB budget. I counted 60 WAV files totaling 23,922,768 bytes. I ran the generator and sound tests, including reproducibility and committed file comparisons. Nobody has evaluated the audio by ear.
- A terminal below the minimum size pauses play. With `-level` the player skips the title and progress is unsaved. Closing the window mid-level can lose that level's points for the high score. On a read failure the game attempts to rename the save to `.bad`. A second bad save can replace the first.

## Verification and human review

I ran `gofmt -l .`, `go vet ./...` and the repository tests, including an uncached run. I used separate temporary home directories in tmux at 96x41 and 200x60. In the regular build I checked the logo, title, card, movement, pause, leave and continue, life loss, game over and restart. For flue entry, quitting during a boss, the ending and the second quest I used a temporary Go build overlay to start on the flue or replay up to the bridge or lever. I did not play those approaches manually.

A person should try both control modes, check scrolling in iTerm2, kitty, Ghostty and WezTerm, judge difficulty, listen to the music and effects, and review resemblance of the characters, levels and melodies to the reference. Before publication, review the name and choose README pictures. The owner should update the game count in `CLAUDE.md` from five to six.
