# Credits

GoDash is inspired by Boulder Dash (1984) by Peter Liepa with Chris Gray. "Boulder Dash" is a registered trademark of BBG Entertainment GmbH. GoDash isn't connected with its owner.

## Files

All of these files are unchanged copies from [GDash](https://github.com/meonwax/gdash) at commit `545308ac13b926da7fc1e0e08f0dbfb7bdee816b`.

| File | Source in GDash | Content |
| --- | --- | --- |
| `Boulder_Dash_1.bd` | `caves/various/Boulder_Dash_1.bd` | The 20 caves of the first game |
| `Boulder_Dash_2.bd` | `caves/various/Boulder_Dash_2.bd` | The 20 caves of the second game |
| `../testdata/replays_example.bd` | `replays_example.bd` | 12 recorded games, used only in tests |
| `../testdata/Boulder_Dash-The_Expert_Levels.bd` | `caves/Dustin/Boulder_Dash-The_Expert_Levels.bd` | 94 recorded games in harder caves by Dustin Bachstein, used only in tests |
| `../testdata/Boulder_Dash_2-The_Expert_Levels.bd` | `caves/Dustin/Boulder_Dash_2-The_Expert_Levels.bd` | 97 recorded games in harder caves by Dustin Bachstein, used only in tests |

The color schemes in `../colors.go` are from the `Colors` lines of `Boulder_Dash_1_Atari.bd` and `Boulder_Dash_2_Atari.bd` in the same repository. The rules of GoDash follow those of GDash.

## Open question before publishing

BBG Entertainment GmbH also claims the copyright in the original game. The license below covers the work of the GDash authors. It can't give permission for the caves of the original game. Somebody has to decide if the caves and the recorded games can be published before this folder is pushed to a public place. The two cave files also have a `TitleScreen` line with an encoded picture. GoDash ignores it.

## License of GDash

```text
Copyright (c) 2007-2013, Czirkos Zoltan https://bitbucket.org/czirkoszoltan/gdash

Permission is hereby granted, free of charge, to any person obtaining
a copy of this software and associated documentation files (the
"Software"), to deal in the Software without restriction, including
without limitation the rights to use, copy, modify, merge, publish,
distribute, sublicense, and/or sell copies of the Software, and to
permit persons to whom the Software is furnished to do so, subject to
the following conditions:

The above copyright notice and this permission notice shall be
included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.
IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR
ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF
CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION
WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```
