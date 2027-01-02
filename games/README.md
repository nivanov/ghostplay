# Games

Run a game from the root of the repository with `go run ./games/<folder>`, for example `go run ./games/snake`. All of them have sound.

## Goals and keys

| Game | Goal | Keys | Terminal size |
| --- | --- | --- | --- |
| [Yam Digger](yamdigger/README.md) | Take 3 out of 4 yams in 20 levels, shoot holes in brick walls and run from two guards | <kbd>Enter</kbd> start, arrows or <kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> run and climb, <kbd>Z</kbd> <kbd>X</kbd> shoot left and right, <kbd>C</kbd> stop, <kbd>N</kbd> skip the level and lose points, <kbd>P</kbd> pause, <kbd>Space</kbd> menu to continue or start a new game | 100x34 |
| [GoDash](godash/README.md) | Dig through 40 caves, collect diamonds and get to the exit, before a boulder or a firefly gets you. Inspired by Boulder Dash (1984) | <kbd>Enter</kbd> start, arrows or <kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> move, <kbd>Shift</kbd> with <kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> or <kbd>X</kbd> before an arrow take without moving, <kbd>Tab</kbd> run mode, <kbd>C</kbd> stop, <kbd>R</kbd> give up a life, <kbd>N</kbd> next cave without the points of this one, <kbd>P</kbd> pause, <kbd>Space</kbd> menu | 80x24, larger shows more of the cave |
| [BomberGo](bombergo/README.md) | Blow up bricks and enemies in 50 stages, find the exit and beat 5 bosses. Inspired by Bomberman (1985) | <kbd>Enter</kbd> start, arrows or <kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> run, <kbd>C</kbd> stop, <kbd>Space</kbd> bomb, <kbd>X</kbd> detonator, <kbd>Z</kbd> throw, <kbd>R</kbd> give up a life, <kbd>N</kbd> skip the stage, <kbd>P</kbd> pause, <kbd>Esc</kbd> menu | 96x32, larger shows more of the arena |
| [DeepGo](deepgo/README.md) | Dig through the earth, dazzle creatures with your lantern and kick them down the tunnel, so that they take others with them. 24 rounds, then endless ones | <kbd>Enter</kbd> start, arrows or <kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> move and dig, <kbd>Z</kbd> throw the lantern, <kbd>C</kbd> stop, <kbd>R</kbd> give up a life, <kbd>P</kbd> pause, <kbd>Space</kbd> title, <kbd>N</kbd> new game, <kbd>E</kbd> endless mode after round 6 | 80x24, 120x42 shows the whole round |
| [SquallGo](squallgo/README.md) | Shoot the creatures of a storm from your skiff, collect sparks and send them back as lightning that jumps. 30 stages with 5 bosses, then endless ones | <kbd>Enter</kbd> start, <kbd>←</kbd> <kbd>→</kbd> or <kbd>A</kbd> <kbd>D</kbd> move, <kbd>Space</kbd> fire, <kbd>X</kbd> bolt, <kbd>P</kbd> pause, <kbd>Esc</kbd> title, <kbd>E</kbd> endless mode after stage 12 | 96x40 |
| [GoBrothers](gobrothers) | Run, jump and stomp through 32 levels in 8 worlds, and beat the boss of each castle to free its bell. Then a second quest | <kbd>Enter</kbd> start or continue, <kbd>←</kbd> <kbd>→</kbd> choose a reached world on the title, <kbd>T</kbd> change quest after a win, <kbd>N</kbd> start over from the title. Use arrows or <kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> to move, climb, duck and enter flues, <kbd>Space</kbd> <kbd>Z</kbd> <kbd>K</kbd> jump, <kbd>X</kbd> <kbd>J</kbd> run and throw sparks, <kbd>P</kbd> pause, <kbd>Esc</kbd> title. In terminals without key releases a walk goes on until <kbd>↓</kbd>, <kbd>X</kbd> turns running on and off, and <kbd>C</kbd> is a short jump | 96x41, larger shows more of the level |
| [Bird](bird) | Fly between the pipes | <kbd>Space</kbd> start and flap, <kbd>Enter</kbd> try again | 120x40 |
| [Snake](snake) | Eat 100 yams without biting yourself or the border | <kbd>Enter</kbd> start, arrows or <kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> turn | 80x24 |
| [Pong](pong) | Get 10 points before the computer does | <kbd>Enter</kbd> start, <kbd>Space</kbd> serve, <kbd>↑</kbd> <kbd>↓</kbd> or <kbd>W</kbd> <kbd>S</kbd> move | 80x24 |
| [Macarena](macarena) | Get everybody dancing | <kbd>1</kbd> to <kbd>5</kbd> start and stop a dancer | 100x23 |

<kbd>Q</kbd> quits every game. <kbd>Ctrl</kbd>+<kbd>A</kbd> turns the sound on and off.

> [!TIP]
> Press <kbd>Ctrl</kbd>+<kbd>Q</kbd> in any game or example to see the frame rate, and <kbd>F12</kbd> to save the screen as a [REXPaint](https://www.gridsagegames.com/rexpaint/) `.xp` file.
