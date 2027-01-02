# GoBrothers

<img src="../../docs/media/gobrothers.webp" width="100%" alt="Pip collects chimes in the hills, jumps between rooftop lifts and drops the bridge beneath Rime to free a bell">

The Hush stole the eight great bells. Help the bell founders Pip and Tam bring them back. As Pip, run across rooftops, swim beneath the ice and outwit the Warden at the end of each world. After all 32 levels, try the second quest as Tam with faster enemies and shorter lifts.

From the repository root, run

```sh
go run ./games/gobrothers
```

Use a terminal of at least 96x41. Press **Enter** to start. Hold **Left** or **Right** to move, **X** to run and **Space** to jump. Hold Space longer to jump higher.

In terminals without key releases, tap a direction to keep walking, press **Down** to stop and tap **X** to switch between walking and running. Press **C** for a short jump. See [more controls](../README.md#goals-and-keys).

<table>
<tr>
<td width="50%"><img src="../../docs/media/gobrothers-water.webp" alt="Pip swims between ice shelves and dodges a jelly and a dart"></td>
<td width="50%"><img src="../../docs/media/gobrothers-keep.webp" alt="Pip slips under low ceilings and jumps over molten bronze between Sparkwheels"></td>
</tr>
<tr>
<td align="center">Swim under the ice in 5-1</td>
<td align="center">Time the jumps in Slagg's Keep in 6-4</td>
</tr>
</table>

To practice a level, add `-level 6-4` or `-level 6-4 -quest 2`. Practice runs leave your progress unchanged.

## How it's made

| Topic | Where to look |
| --- | --- |
| Running and jumping | [Physics](physics.go), [player movement](player.go) and [tuning](tuning.go) use integer positions at 60 ticks per second. |
| Scrolling | In [view.go](view.go) the camera and actors share one coordinate system. The player can see more in a wide terminal, but the rules always use a 16-tile view. |
| Level design | Read the [map syntax](level.go) alongside [the first level](levels/1-1.txt). |
| Recorded wins | The [bot](bot.go) searches copies of the world. The [replay tests](wins_test.go) check both quests and five wins with fallback controls. |
| Sound | The [generator](internal/gensounds) makes the music and effects from notes and waveforms in Go. |

See the [game specification](spec.md) and [playtest results](REVIEW.md) for the rules, difficulty measurements and frame costs.
