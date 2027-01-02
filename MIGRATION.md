# Migration from Scala

Port of the Scala 3 engine (commit `509da63`) to Go. Scala paths are relative to the main package folder in the Scala source and test folders.

Statuses: `todo`, `partial`, `done`, `not ported` (decided not to port). A file is `partial` if its notes have a "To port" entry. For files that are `todo` or `partial`, the Go path is the plan and can change.

213 source files and 21 test files, listed in porting order.

## What to port

Decided 2026-12-27: GhostPlay is an engine, and most of the games that will use it are not written yet. Port the whole public API and all built-in assets, also those without callers in the Scala code. Leave something out only for one of these reasons, and write it in the notes of the file:

- Go or the engine already has an equivalent.
- It is a Scala or JVM detail.
- It is private code that the Go engine doesn't need.
- The user decided it.

Public functions that are left out for now are "To port" entries in the notes below. There are none at the moment (2026-12-27). To list them, run `grep -n "To port:" MIGRATION.md`. When one is ported, remove it there, and set the file back to `done` when nothing is left.

## How the order was made

- A file comes after the files it uses. References were found by searching the code for `CP` names, so a few may be missing or unneeded.
- Some files use each other in a loop. Their order was picked by hand, and "Uses later files" lists what is not ported yet at that point. Stub those parts or port the files together. Many of these references are in image and animation preview code or in logging.
- The engine comes first, then prefabs, examples and games.

## Things to know before porting

- `CPBubbleSprite` uses `CPFadeOutShader`, which uses `CPDurationShader`. If those shaders were in `prefabs/`, the engine and `prefabs/` would import each other, which Go does not allow. Both are in the root package.
- `internal/` must not import the root package, but `CPJLineTerminal` and `CPLayoutCompiler` use engine types. Their Go versions need plain values or their own small types.
- `CPEmuTerminal` and `CPGuiLog` will not be ported (decided 2026-12-27). They are desktop GUI windows, and GhostPlay runs only in a real terminal. When porting their callers, leave out the `emuTerm` argument of `CPEngine.init` and the `emuterm` argument of the examples and games. `CPJLineTerminal` uses `CPGuiLog` as the root log. In Go the root log is `RootLog()`, which writes to a file.
- The engine and games must never print to stdout or stderr while the terminal is open, because it corrupts the screen. Use `Log`.
- `golang.org/x/term` is used for raw mode and the terminal size (decided 2026-12-27).
- `github.com/gopxl/beep/v2` is used to decode sound files, and `github.com/ebitengine/oto/v3`, which beep also uses, for the audio device (decided 2026-12-27). beep is pinned to commit `0ca406a247a7`, because the release v2.1.1 can't read WAV files with 32-bit floats, such as `games/pong/sounds/bg.wav`. Go back to a release when there is one after v2.1.1.

## Engine

| # | Scala file | Go file | Status | Uses later files |
| --- | --- | --- | --- | --- |
| 1 | `CPAsset.scala` | `asset.go` | done |  |
| 2 | `CPCache.scala` | `cache.go` | done |  |
| 3 | `CPException.scala` | none | not ported |  |
| 4 | `CPIntTuple.scala` | none (methods go on each type) | done |  |
| 5 | `CPDim.scala` | `dim.go` | done |  |
| 6 | `CPInsets.scala` | `insets.go` | done |  |
| 7 | `CPCamera.scala` | `camera.go` | done |  |
| 8 | `CPInt2.scala` | `int2.go` | done |  |
| 9 | `CPInt4.scala` | `int4.go` | done |  |
| 10 | `CPKeyboardKey.scala` | `keyboard_key.go` | done |  |
| 11 | `CPKeyboardEvent.scala` | `keyboard_event.go` | done |  |
| 12 | `CPLifecycle.scala` | `lifecycle.go` | done |  |
| 13 | `CPRenderStats.scala` | `render_stats.go` | done |  |
| 14 | `CPRenderStatsListener.scala` | `render_stats.go` | done |  |
| 15 | `impl/CPVersion.scala` | none | not ported |  |
| 16 | `impl/CPAnsi.scala` | `internal/ansi/ansi.go` | done |  |
| 17 | `CPColor.scala` | `color.go`, `color_names.go` | done |  |
| 18 | `CPRand.scala` | `rand.go` | done |  |
| 19 | `CPGameInfo.scala` | `game_info.go` | done | `impl/CPUtils` |
| 20 | `impl/CPUtils.scala` | `utils.go` | done |  |
| 21 | `CPCurve.scala` | `curve.go` | done |  |
| 22 | `CPGameObject.scala` | `game_object.go` | done |  |
| 23 | `CPPixel.scala` | `pixel.go` | done |  |
| 24 | `CPMarkup.scala` | `markup.go` | done |  |
| 25 | `CPPosPixel.scala` | `pos_pixel.go` | done |  |
| 26 | `CPRect.scala` | `rect.go` | done |  |
| 27 | `CPArray2D.scala` | `array2d.go` | done |  |
| 28 | `CPStyledString.scala` | `styled_string.go` | done |  |
| 29 | `CPZPixel.scala` | `zpixel.go` | done |  |
| 30 | `CPZPixelPane.scala` | `zpixel_pane.go` | done |  |
| 31 | `impl/CPContainer.scala` | `container.go` | done |  |
| 32 | `CPLog.scala` | `log.go`, `log_file.go` | done |  |
| 33 | `CPBaseContext.scala` | `base_context.go` | done |  |
| 34 | `CPImage.scala` | `image.go` | done | `CPAnimation`, `CPAnimationSprite` |
| 35 | `CPArrayImage.scala` | `array_image.go` | done |  |
| 36 | `CPCanvas.scala` | `canvas.go` | done |  |
| 37 | `CPAsciiTable.scala` | `ascii_table.go` | done |  |
| 38 | `CPScreen.scala` | `screen.go` | done |  |
| 39 | `CPTerminal.scala` | `terminal.go` | done |  |
| 40 | `CPSceneObjectContext.scala` | `scene_object_context.go` | done |  |
| 41 | `CPShader.scala` | `shader.go` | done |  |
| 42 | `CPSceneObject.scala` | `scene_object.go` | done |  |
| 43 | `CPScene.scala` | `scene.go` | done |  |
| 44 | `CPDynamicSprite.scala` | `dynamic_sprite.go` | done |  |
| 45 | `CPImageSprite.scala` | `image_sprite.go` | done |  |
| 46 | `CPOffScreenSprite.scala` | `off_screen_sprite.go` | done |  |
| 47 | `CPKeyboardSprite.scala` | `keyboard_sprite.go` | done |  |
| 48 | `CPInputContext.scala` | `input_context.go` | done |  |
| 49 | `CPInput.scala` | `input.go` | done |  |
| 50 | `CPAnimationContext.scala` | `animation_context.go` | done |  |
| 51 | `CPAnimationKeyFrame.scala` | `animation_key_frame.go` | done |  |
| 52 | `CPAnimation.scala` | `animation.go` | done | `CPAnimationSprite` |
| 53 | `CPAnimationSprite.scala` | `animation_sprite.go` | done |  |
| 54 | `CPSound.scala` | `sound.go`, `internal/audio` | done |  |
| 55 | `impl/guilog/CPGuiLog.scala` | none | not ported |  |
| 56 | `impl/jlineterm/CPJLineTerminal.scala` | `internal/term/term.go` (raw terminal), `terminal.go` (rendering) | done |  |
| 57 | `impl/emuterm/CPEmuTerminal.scala` | none | not ported |  |
| 58 | `CPEngine.scala` | `engine.go`, `game_loop.go`, `game_context.go` | done |  |
| 59 | `CPCanvasSprite.scala` | `canvas_sprite.go` | done |  |
| 60 | `CPCenteredImageSprite.scala` | `centered_image_sprite.go` | done |  |
| 61 | `CPFont.scala` | `font.go` | done |  |
| 62 | `CPFIGLetFont.scala` | `figlet_font.go`, `prefabs/fonts/fonts.go` | done |  |
| 63 | `CPListBoxSprite.scala` | `list_box_sprite.go` | done |  |
| 64 | `CPParticle.scala` | `particle.go` | done |  |
| 65 | `CPParticleEmitter.scala` | `particle_emitter.go` | done |  |
| 66 | `CPParticleSprite.scala` | `particle_sprite.go` | done |  |
| 67 | `CPSingletonSprite.scala` | `singleton_sprite.go` | done |  |
| 68 | `CPSpacerSprite.scala` | `spacer_sprite.go` | done |  |
| 69 | `CPStaticImageSprite.scala` | none (`ImageSprite`) | not ported |  |
| 70 | `CPSystemFont.scala` | `system_font.go` | done |  |
| 71 | `CPLabelSprite.scala` | `label_sprite.go` | done |  |
| 72 | `CPTextInputSprite.scala` | `text_input_sprite.go` | done |  |
| 73 | `CPTileMapper.scala` | `tile_mapper.go` | done |  |
| 74 | `CPTitlePanelSprite.scala` | `title_panel_sprite.go` | done |  |
| 75 | `prefabs/shaders/CPDurationShader.scala` | `duration_shader.go` | done |  |
| 76 | `prefabs/shaders/CPFadeOutShader.scala` | `fade_out_shader.go` | done |  |
| 77 | `CPBubbleSprite.scala` | `bubble_sprite.go` | done |  |
| 78 | `impl/layout/CPLayoutCompiler.scala` | `internal/layout/compiler.go` | done | `CPLayoutSprite` |
| 79 | `CPLayoutSprite.scala` | `layout_sprite.go` | done |  |
| 80 | `CPVideo.scala` | `video.go` | done | `CPVideoSprite` |
| 81 | `CPVideoSpriteListener.scala` | `video_sprite.go` | done |  |
| 82 | `CPVideoSprite.scala` | `video_sprite.go` | done |  |

## Prefab shaders, particles and scenes

| # | Scala file | Go file | Status | Uses later files |
| --- | --- | --- | --- | --- |
| 83 | `prefabs/particles/CPConfettiParticle.scala` | `prefabs/particles/confetti_particle.go` | done |  |
| 84 | `prefabs/particles/CPConfettiEmitter.scala` | `prefabs/particles/confetti_emitter.go` | done |  |
| 85 | `prefabs/shaders/CPBeatShader.scala` | `prefabs/shaders/beat_shader.go` | done |  |
| 86 | `prefabs/shaders/CPBorderShader.scala` | `prefabs/shaders/border_shader.go` | done |  |
| 87 | `prefabs/shaders/CPFadeInShader.scala` | `prefabs/shaders/fade_in_shader.go` | done |  |
| 88 | `prefabs/shaders/CPFlashlightShader.scala` | `prefabs/shaders/flashlight_shader.go` | done |  |
| 89 | `prefabs/shaders/CPRandomFadeInShader.scala` | `prefabs/shaders/random_fade_in_shader.go` | done |  |
| 90 | `prefabs/shaders/CPShimmerShader.scala` | `prefabs/shaders/shimmer_shader.go` | done |  |
| 91 | `prefabs/scenes/CPFadeShimmerLogoScene.scala` | `prefabs/scenes/fade_shimmer_logo_scene.go` | done |  |
| 92 | `prefabs/shaders/CPSlideDirection.scala` | `prefabs/shaders/slide_direction.go` | done |  |
| 93 | `prefabs/shaders/CPSlideInShader.scala` | `prefabs/shaders/slide_in_shader.go` | done |  |
| 94 | `prefabs/shaders/CPSlideOutShader.scala` | `prefabs/shaders/slide_out_shader.go` | done |  |
| 95 | `prefabs/scenes/CPSlideShimmerLogoScene.scala` | `prefabs/scenes/slide_shimmer_logo_scene.go` | done |  |
| 96 | `prefabs/shaders/CPSparkleShader.scala` | `prefabs/shaders/sparkle_shader.go` | done |  |
| 97 | `prefabs/shaders/CPStarStreakShader.scala` | `prefabs/shaders/star_streak_shader.go` | done |  |

## Prefab images and videos

| # | Scala file | Go file | Status | Uses later files |
| --- | --- | --- | --- | --- |
| 98 | `prefabs/images/CPAardvarkImage.scala` | `prefabs/images/aardvark_image.go` | done |  |
| 99 | `prefabs/images/CPAlienImage.scala` | `prefabs/images/alien_image.go` | done |  |
| 100 | `prefabs/images/CPAlienPlanetImage.scala` | `prefabs/images/alien_planet_image.go` | done |  |
| 101 | `prefabs/images/CPAmigaImage.scala` | `prefabs/images/amiga_image.go` | done |  |
| 102 | `prefabs/images/CPArrowImage.scala` | `prefabs/images/arrow_image.go` | done |  |
| 103 | `prefabs/images/CPAstronaut1Image.scala` | `prefabs/images/astronaut1_image.go` | done |  |
| 104 | `prefabs/images/CPAstronaut2Image.scala` | `prefabs/images/astronaut2_image.go` | done |  |
| 105 | `prefabs/images/CPAtari2080STImage.scala` | `prefabs/images/atari2080st_image.go` | done |  |
| 106 | `prefabs/images/CPBananaImage.scala` | `prefabs/images/banana_image.go` | done |  |
| 107 | `prefabs/images/CPBatImage.scala` | `prefabs/images/bat_image.go` | done |  |
| 108 | `prefabs/images/CPBearImage.scala` | `prefabs/images/bear_image.go` | done |  |
| 109 | `prefabs/images/CPBedImage.scala` | `prefabs/images/bed_image.go` | done |  |
| 110 | `prefabs/images/CPBeetleImage.scala` | `prefabs/images/beetle_image.go` | done |  |
| 111 | `prefabs/images/CPBrickNImage.scala` | `prefabs/images/brick_nimage.go` | done |  |
| 112 | `prefabs/images/CPBrickWImage.scala` | `prefabs/images/brick_wimage.go` | done |  |
| 113 | `prefabs/images/CPCactusImage.scala` | `prefabs/images/cactus_image.go` | done |  |
| 114 | `prefabs/images/CPCalculatorImage.scala` | `prefabs/images/calculator_image.go` | done |  |
| 115 | `prefabs/images/CPCapsuleImage.scala` | `prefabs/images/capsule_image.go` | done |  |
| 116 | `prefabs/images/CPCarImage.scala` | `prefabs/images/car_image.go` | done |  |
| 117 | `prefabs/images/CPCastleImage.scala` | `prefabs/images/castle_image.go` | done |  |
| 118 | `prefabs/images/CPCloudImage.scala` | `prefabs/images/cloud_image.go` | done |  |
| 119 | `prefabs/images/CPCrownImage.scala` | `prefabs/images/crown_image.go` | done |  |
| 120 | `prefabs/images/CPCubesImage.scala` | `prefabs/images/cubes_image.go` | done |  |
| 121 | `prefabs/images/CPDogImage.scala` | `prefabs/images/dog_image.go` | done |  |
| 122 | `prefabs/images/CPDolphinImage.scala` | `prefabs/images/dolphin_image.go` | done |  |
| 123 | `prefabs/images/CPFlamingoImage.scala` | `prefabs/images/flamingo_image.go` | done |  |
| 124 | `prefabs/images/CPGameBoyImage.scala` | `prefabs/images/game_boy_image.go` | done |  |
| 125 | `prefabs/images/CPGingerbreadImage.scala` | `prefabs/images/gingerbread_image.go` | done |  |
| 126 | `prefabs/images/CPGitarImage.scala` | `prefabs/images/gitar_image.go` | done |  |
| 127 | `prefabs/images/CPGlobeImage.scala` | `prefabs/images/globe_image.go` | done |  |
| 128 | `prefabs/images/CPGrimReaperImage.scala` | `prefabs/images/grim_reaper_image.go` | done |  |
| 129 | `prefabs/images/CPHelicopterImage.scala` | `prefabs/images/helicopter_image.go` | done |  |
| 130 | `prefabs/images/CPIceCreamImage.scala` | `prefabs/images/ice_cream_image.go` | done |  |
| 131 | `prefabs/images/CPKnifeImage.scala` | `prefabs/images/knife_image.go` | done |  |
| 132 | `prefabs/images/CPLanderImage.scala` | `prefabs/images/lander_image.go` | done |  |
| 133 | `prefabs/images/CPMoon1Image.scala` | `prefabs/images/moon1_image.go` | done |  |
| 134 | `prefabs/images/CPMoon2Image.scala` | `prefabs/images/moon2_image.go` | done |  |
| 135 | `prefabs/images/CPMotorcycleImage.scala` | `prefabs/images/motorcycle_image.go` | done |  |
| 136 | `prefabs/images/CPMouseImage.scala` | `prefabs/images/mouse_image.go` | done |  |
| 137 | `prefabs/images/CPOceanLinerImage.scala` | `prefabs/images/ocean_liner_image.go` | done |  |
| 138 | `prefabs/images/CPPlaneImage.scala` | `prefabs/images/plane_image.go` | done |  |
| 139 | `prefabs/images/CPRocket1Image.scala` | `prefabs/images/rocket1_image.go` | done |  |
| 140 | `prefabs/images/CPRocket2Image.scala` | `prefabs/images/rocket2_image.go` | done |  |
| 141 | `prefabs/images/CPSatellite1Image.scala` | `prefabs/images/satellite1_image.go` | done |  |
| 142 | `prefabs/images/CPSatellite2Image.scala` | `prefabs/images/satellite2_image.go` | done |  |
| 143 | `prefabs/images/CPSatellite3Image.scala` | `prefabs/images/satellite3_image.go` | done |  |
| 144 | `prefabs/images/CPSaturnImage.scala` | `prefabs/images/saturn_image.go` | done |  |
| 145 | `prefabs/images/CPShieldImage.scala` | `prefabs/images/shield_image.go` | done |  |
| 146 | `prefabs/images/CPSkullImage.scala` | `prefabs/images/skull_image.go` | done |  |
| 147 | `prefabs/images/CPSpaceShipImage.scala` | `prefabs/images/space_ship_image.go` | done |  |
| 148 | `prefabs/images/CPSpeckImage.scala` | `prefabs/images/speck_image.go` | done |  |
| 149 | `prefabs/images/CPSunGlassesImage.scala` | `prefabs/images/sun_glasses_image.go` | done |  |
| 150 | `prefabs/images/CPSwordImage.scala` | `prefabs/images/sword_image.go` | done |  |
| 151 | `prefabs/images/CPTelescopeImage.scala` | `prefabs/images/telescope_image.go` | done |  |
| 152 | `prefabs/images/CPTntImage.scala` | `prefabs/images/tnt_image.go` | done |  |
| 153 | `prefabs/images/CPTornadoImage.scala` | `prefabs/images/tornado_image.go` | done |  |
| 154 | `prefabs/images/CPTruckImage.scala` | `prefabs/images/truck_image.go` | done |  |
| 155 | `prefabs/images/CPUmbrellaImage.scala` | `prefabs/images/umbrella_image.go` | done |  |
| 156 | `prefabs/images/ani/CPBikingAniImage.scala` | `prefabs/images/ani/biking_ani_image.go` | done |  |
| 157 | `prefabs/images/ani/CPBirdAniImage.scala` | `prefabs/images/ani/bird_ani_image.go` | done |  |
| 158 | `prefabs/images/ani/CPCubeAniImage.scala` | `prefabs/images/ani/cube_ani_image.go` | done |  |
| 159 | `prefabs/images/ani/CPCurveAniImage.scala` | `prefabs/images/ani/curve_ani_image.go` | done |  |
| 160 | `prefabs/images/ani/CPDancerAniImage.scala` | `prefabs/images/ani/dancer_ani_image.go` | done |  |
| 161 | `prefabs/images/ani/CPHandAniImage.scala` | `prefabs/images/ani/hand_ani_image.go` | done |  |
| 162 | `prefabs/images/ani/CPLogoCatAniImage.scala` | `prefabs/images/ani/logo_cat_ani_image.go` | done |  |
| 163 | `prefabs/images/ani/CPMacarena1AniImage.scala` | `prefabs/images/ani/macarena1_ani_image.go` | done |  |
| 164 | `prefabs/images/ani/CPMacarena2AniImage.scala` | `prefabs/images/ani/macarena2_ani_image.go` | done |  |
| 165 | `prefabs/images/ani/CPMacarena3AniImage.scala` | `prefabs/images/ani/macarena3_ani_image.go` | done |  |
| 166 | `prefabs/images/ani/CPMacarena4AniImage.scala` | `prefabs/images/ani/macarena4_ani_image.go` | done |  |
| 167 | `prefabs/images/ani/CPMacarena5AniImage.scala` | `prefabs/images/ani/macarena5_ani_image.go` | done |  |
| 168 | `prefabs/images/ani/CPPointManAniImage.scala` | `prefabs/images/ani/point_man_ani_image.go` | done |  |
| 169 | `prefabs/images/ani/CPRunnerAniImage.scala` | `prefabs/images/ani/runner_ani_image.go` | done |  |
| 170 | `prefabs/images/ani/CPSomersaultAniImage.scala` | `prefabs/images/ani/somersault_ani_image.go` | done |  |
| 171 | `prefabs/images/ani/CPSpinningGlobeAniImage.scala` | `prefabs/images/ani/spinning_globe_ani_image.go` | done |  |
| 172 | `prefabs/images/circles/CPCircle1aImage.scala` | `prefabs/images/circles/circle1a_image.go` | done |  |
| 173 | `prefabs/images/circles/CPCircle1bImage.scala` | `prefabs/images/circles/circle1b_image.go` | done |  |
| 174 | `prefabs/images/circles/CPCircle1cImage.scala` | `prefabs/images/circles/circle1c_image.go` | done |  |
| 175 | `prefabs/images/circles/CPCircle2aImage.scala` | `prefabs/images/circles/circle2a_image.go` | done |  |
| 176 | `prefabs/images/circles/CPCircle2bImage.scala` | `prefabs/images/circles/circle2b_image.go` | done |  |
| 177 | `prefabs/images/circles/CPCircle3Image.scala` | `prefabs/images/circles/circle3_image.go` | done |  |
| 178 | `prefabs/images/circles/CPCircle4Image.scala` | `prefabs/images/circles/circle4_image.go` | done |  |
| 179 | `prefabs/images/circles/CPCircle5Image.scala` | `prefabs/images/circles/circle5_image.go` | done |  |
| 180 | `prefabs/images/circles/CPCircle6Image.scala` | `prefabs/images/circles/circle6_image.go` | done |  |
| 181 | `prefabs/images/circles/CPCircle9Image.scala` | `prefabs/images/circles/circle9_image.go` | done |  |
| 182 | `prefabs/videos/CPMoonVideo.scala` | `prefabs/videos/moon_video.go` | done |  |

## Examples

| # | Scala file | Go file | Status | Uses later files |
| --- | --- | --- | --- | --- |
| 183 | `examples/animation/CPAnimationExample.scala` | `examples/animation/main.go` | done |  |
| 184 | `examples/camera/CPCameraExample.scala` | `examples/camera/main.go` | done |  |
| 185 | `examples/canvas/CPCanvasExample.scala` | `examples/canvas/main.go` | done |  |
| 186 | `examples/dialog/CPDialogSupport.scala` | `examples/dialog/dialog_support.go` | done |  |
| 187 | `examples/dialog/CPDialogExample.scala` | `examples/dialog/main.go` | done |  |
| 188 | `examples/fonts/CPFontsExample.scala` | `examples/fonts/main.go` | done |  |
| 189 | `examples/image/CPImageCarouselExample.scala` | `examples/imagecarousel/main.go` | done |  |
| 190 | `examples/image/CPImageFormatsExample.scala` | `examples/imageformats/main.go` | done |  |
| 191 | `examples/layout/CPLayoutExample.scala` | `examples/layout/main.go` | done |  |
| 192 | `examples/listbox/CPListBoxExample.scala` | `examples/listbox/main.go` | done |  |
| 193 | `examples/particle/CPParticleExample.scala` | `examples/particle/main.go` | done |  |
| 194 | `examples/shader/CPShaderExample.scala` | `examples/shader/main.go` | done |  |
| 195 | `examples/shader/CPSlideShaderExample.scala` | `examples/slideshader/main.go` | done |  |
| 196 | `examples/sound/CPSoundExample.scala` | `examples/sound/main.go` | done |  |
| 197 | `examples/textinput/CPTextInputExample.scala` | `examples/textinput/main.go` | done |  |
| 198 | `examples/tilemapper/CPTileMapperExample.scala` | `examples/tilemapper/main.go` | done |  |
| 199 | `examples/video/CPVideoClip.scala` | `examples/video/video_clip.go` | done |  |
| 200 | `examples/video/CPVideoExample.scala` | `examples/video/main.go` | done |  |

## Games

| # | Scala file | Go file | Status | Uses later files |
| --- | --- | --- | --- | --- |
| 201 | `games/CPColorPalette.scala` | `palette/palette.go` in `games/godash`, `games/pong`, `games/snake` and `games/yamdigger` | done |  |
| 202 | `games/bird/CPBirdGameScene.scala` | `games/bird/bird_game_scene.go` | done |  |
| 203 | `games/bird/CPBirdTitleScene.scala` | `games/bird/bird_title_scene.go` | done |  |
| 204 | `games/bird/CPBirdGame.scala` | `games/bird/main.go` | done |  |
| 205 | `games/macarena/CPMacarenaGame.scala` | `games/macarena/main.go` | done |  |
| 206 | `games/pong/CPPongTitleScene.scala` | `games/pong/pong_title_scene.go` | done |  |
| 207 | `games/pong/shaders/CPPongBallBoostShader.scala` | `games/pong/court.go` | replaced | `drawBall`, see the new looks below |
| 208 | `games/pong/shaders/CPPongPaddleShader.scala` | `games/pong/court.go` | replaced | `drawPaddle`, see the new looks below |
| 209 | `games/pong/CPPongPlayScene.scala` | `games/pong/pong_play_scene.go` | done |  |
| 210 | `games/pong/CPPongGame.scala` | `games/pong/main.go` | done |  |
| 211 | `games/snake/CPSnakePlayScene.scala` | `games/snake/snake_play_scene.go` | done |  |
| 212 | `games/snake/CPSnakeTitleScene.scala` | `games/snake/snake_title_scene.go` | done |  |
| 213 | `games/snake/CPSnakeGame.scala` | `games/snake/main.go` | done |  |

## Tests

Port each test file with the source file in the "Port with" column, which is the last file in the order that the test uses.

| Scala test | Port with | Go file | Status |
| --- | --- | --- | --- |
| `CPDimTests.scala` | `CPDim.scala` | `dim_test.go` | done |
| `CPInsetsTests.scala` | `CPInsets.scala` | `insets_test.go` | done |
| `CPInt2Tests.scala` | `CPInt2.scala` | `int2_test.go` | done |
| `CPInt4Tests.scala` | `CPInt4.scala` | `int4_test.go` | done |
| `CPColorTests.scala` | `CPColor.scala` | `color_test.go` | done |
| `impl/CPUtilsTests.scala` | `impl/CPUtils.scala` | `utils_test.go` | done |
| `CPPixelTest.scala` | `CPPixel.scala` | `pixel_test.go` | done |
| `CPMarkupTests.scala` | `CPMarkup.scala` | `markup_test.go` | done |
| `CPRectTests.scala` | `CPRect.scala` | `rect_test.go` | done |
| `CPArray2DTests.scala` | `CPArray2D.scala` | `array2d_test.go` | done |
| `CPZPixelPaneTests.scala` | `CPZPixelPane.scala` | `zpixel_pane_test.go` | done |
| `CPAsciiTableTests.scala` | `CPAsciiTable.scala` | `ascii_table_test.go` | done |
| `CPScreenTests.scala` | `CPScreen.scala` | `screen_test.go` | done |
| `impl/CPTerminalTests.scala` | `impl/jlineterm/CPJLineTerminal.scala` | `internal/term/term_test.go` | done |
| `CPEngineTests.scala` | `CPEngine.scala` | `engine_test.go` | done |
| `CPTestEngine.scala` | `CPEngine.scala` | `engine_test.go` (`newTestEngine`) | done |
| `CPArtPolylineApp.scala` | `CPCanvasSprite.scala` | `canvas_sprite_test.go` (`TestCanvasSpriteArtPolyline`) | done |
| `CPFIGLetFontTests.scala` | `CPFIGLetFont.scala` | `figlet_font_test.go`, `prefabs/fonts/fonts_test.go` | done |
| `CPImageTests.scala` | `CPSystemFont.scala` | `image_test.go` | done |
| `impl/layout/CPLayoutTests.scala` | `impl/layout/CPLayoutCompiler.scala` | `internal/layout/compiler_test.go` | done |
| `CPBackgroundFillTest.scala` | `prefabs/images/ani/CPSpinningGlobeAniImage.scala` | `prefabs/images/ani/ani_test.go` | done |

## Notes on ported files

### CPAsset

- `Asset` is an interface with one method, `Origin()`. When porting the other assets, add a line such as `var _ Asset = (*Sound)(nil)` to `asset.go`.
- For assets created in code the origin is `code`, as for images. Scala has the class name.
- `Shader` is not an `Asset`. See CPShader.

### CPCache

- `get[T](key)` is `Get(key)`, which returns `any`. Use a type assertion for the type. `apply(key)` is the same with a check in the caller, and `contains(key)` is the second result.
- `iterator` is `All()`.
- `put`, `remove` and `clear` are delayed to the end of the frame, as in Scala. `reset` is immediate.
- The engine puts cache changes in the same queue as scene switches (`sceneChanges`, `delayedQ1` in Scala). As in Scala, changes queued after a switch on the same frame are dropped.
- `mapValuesInPlace(f)` is `MapValues(f)`. `filterInPlace(f)` is `RemoveFunc(f)`, where `f` returns true for the keys to remove, as in `maps.DeleteFunc`. In Scala it returns true for the keys to keep.

### CPException

Not ported (decided 2026-12-27). No Scala code catches it by type, except `CPMarkupTests`, where the Go test checks for a panic. Use these instead:

| Scala | Go |
| --- | --- |
| `raise(msg)` for bad input or a failed operation (files, terminal, parsing) | return `fmt.Errorf(...)` |
| `raise(msg, cause)` | return `fmt.Errorf("...: %w", err)` |
| `!>(cond, msg)` for a mistake in the calling code, such as a panning step of 0 | `panic("ghostplay: ...")` |
| An error that a caller needs to recognize | a package variable, such as `term.ErrTimeout` |

Games close the engine in a `defer`, so that a panic in game code doesn't leave the terminal in raw mode. The engine doesn't recover panics, so the stack trace is printed.

### CPDim

- The constructor and the arithmetic that can produce an invalid size return an error where Scala throws. `MustDim` panics and is meant for constants.
- `<@`, `<=@`, `>@` and `>=@` are `Less`, `LessOrEqual`, `Greater` and `GreaterOrEqual`. They check both width and height.
- `Compare` orders by area, like `compare` in Scala.
- `CPDim.ZERO` is `Dim{}`, `copy` is assignment, and `nonEmpty` is `!d.IsEmpty()`.
- `dim + int2`, which mixes tuple types, is `d.Int2().Add(p)`. The result is an `Int2`, because it can be negative.
- Not ported, because Go or `Dim` has an equivalent: `isOne` is `d == MustDim(1, 1)`, `isWhole` is always true, `isPositive` is `!d.IsEmpty()`, and `d < 5` is `max(d.Width(), d.Height()) < 5` (`min` for `>`).
- Not ported: `wF`, `hF`, `arity` and `ints`. The first two are `float32(d.Width())` and `float32(d.Height())`, the others are details of the Scala base class.

### CPInt2, CPInt4 and CPInsets

- They are plain structs with exported fields, because any values are valid. Only `Div` and `DivInt` return an error, for division by zero.
- `Int2` has `X` and `Y` only. In Scala they are the same values as `i1` and `i2`.
- `ONE`, `NEG_ONE`, `ZERO` and `TWO_ONE` are written as values, such as `Int2{1, 1}`, `Insets{}` or `NewInsets(2, 1)`.
- `horOffset` and `verOffset` are `Horizontal` and `Vertical`. `withHor` and `withVert` are `WithHorizontal` and `WithVertical`.
- `Int2.Compare` and `Int4.Compare` go value by value, like `compare` in Scala.
- `<`, `<=`, `>` and `>=` between tuples are `Less`, `LessOrEqual`, `Greater` and `GreaterOrEqual`, as for `Dim`. They check that all values are less, and so on.
- `+` is the only arithmetic operator that takes another tuple type in Scala. Convert one of them first: `Dim` has `Int2()`, and `Insets` and `Rect` have `Int4()`.
- Not ported, because Go has an equivalent: `isOne` is `a == Int2{1, 1}`, and `a < 5` is `max(a.X, a.Y) < 5` (`min` for `>`). `CPInt4(p, 3, 4)`, `CPInt4(i)` and the conversions from and to Scala tuples are values such as `Int4{p.X, p.Y, 3, 4}`.
- Not ported: `arity` and `ints`, which are details of the Scala base class.

### CPCamera

- `getX` is `X()`. `getFocusTrackId` is `FocusTrackID()`, which returns false if tracking is off, and `setFocusTrackId(None)` is `SetFocusTrackID("")`.
- The setters panic for invalid values, where Scala throws.
- `newCamera` is private, because only `CPScene` creates cameras. The constructor with an ID and insets is not ported: use `SetFocusTrackID` and `SetFocusFrameInsets` on the camera of the scene.
- Bug in Scala that is fixed here: `setFocusFrameInsets` checks the old insets, so negative ones are accepted.
- The Scala docs for `minPanningX` and `minPanningY` don't say which value is which. In `CPEngine`, `true` stops panning when the object is inside the focus frame, and `false` when it is in the center.

### CPKeyboardKey

- `KeyboardKey` is an integer constant. `KEY_LO_A`, `KEY_UP_A` and `KEY_CTRL_A` are `KeyLoA`, `KeyUpA` and `KeyCtrlA`. `KEY_UP`, the arrow, is `KeyUp`.
- `isPrintable` and `ch` are one method, `Char()`, which returns false if the key doesn't print a character.
- `rawCodes` is the private field `codes`, with strings.
- Backspace, Tab and Enter have the same codes as `Ctrl-H`, `Ctrl-I` and `Ctrl-M`. As in Scala, the engine changes these three to `KeyBackspace`, `KeyTab` and `KeyEnter`, also for keys from an `Input`.
- `Ctrl-L` is not reserved, because there is no log window.
- `ofId(id)` is `KeyFromID(id)`, which returns false for an unknown ID. Scala throws.
- Not ported: the map with metadata in each key. It is global data that any code can change. Use a `map[KeyboardKey]T` in the game.

### CPKeyboardEvent

- `eventFrame` and `lastEventFrame` are `Frame` and `LastFrame`. `eventMs` and `lastEventMs` are `Time` and `LastTime`, of type `time.Time`. Without a last event `LastTime` is the zero time, where Scala has 0.

### CPLifecycle

- `Lifecycle` is a struct to embed. A type overrides a callback by defining a method with the same name on its pointer. There is no need to call the method of `Lifecycle`, because it does nothing.
- `LF_INIT` is `StateInit`, and so on. `getState` is `State()`.
- `x.onStartX()` is `startObject(x)`, and the others are `activateObject`, `deactivateObject` and `stopObject`. As in Scala, they don't check the current state. The checks are in `ensureActive`, `ensureInactive` and `ensureStopped` in `game_loop.go`.
- The interface for scenes and scene objects should embed `lifecycleObject`. Types in other packages can satisfy it only by embedding `Lifecycle`.

### CPRenderStats and CPRenderStatsListener

- `frameCount` and `sceneFrameCount` are `Frame` and `SceneFrame`. `userTimeNs` and `sysTimeNs` are `UserTime` and `SysTime`, of type `time.Duration`. `objCount` and `visObjCount` are `Objects` and `RenderedObjects`.
- `kbEvent` is the method `KeyboardEvent()`, which returns false if there is none. `CPEngine` sets the private fields.
- The Scala docs say that `sysTimeNs` is an average and `visObjCount` is the number of visible objects. In `CPEngine` the time is for the current frame, and only visible objects inside the camera frame are counted. The Go docs describe the code.
- `CPEngine` creates new stats on every third frame, on the first frame of a scene and after a pause, but calls the listeners on every frame. A listener can miss key presses because of this.

### CPVersion

- Not ported (decided 2026-12-27). When porting `CPEngine`, leave the version, tagline and copyright of `CPVersion` out of its startup banner, or write the text there directly.

### CPAnsi

- Names are spelled out: `CLR_SCR` is `ClearScreen`, `CUR_REST` is `CursorRestore`, `USE_PRI_SCR_BUF` is `UsePrimaryScreen`, `WIN_TERM_RESET` is `WindowsTermReset`.
- Not ported: both `str` functions. The package is internal and the engine doesn't need them.

### CPColor

- `Color` is a plain struct with `uint8` fields, so every value is valid. `NewColor` has no error to return.
- Colors have no name. In Scala two colors with the same RGB values are equal even if their names differ, and with a name field `==` would not work like that. `String` always returns the RGB values.
- `C_RED` is `ColorRed`, `C_X11_RED` is `ColorX11Red`, `CS_X11_REDS` is `ColorsX11Reds`, `C_X11_GROUPS` is `ColorsX11Groups` and `C_SYS_GROUP` is `ColorsSystem`.
- `ColorGray1F` is 0x1f1f1f. In Scala `C_GRAY1F` is 0x1fbf1f, a green, which is a typo.
- `CPColor(Int)` is `ColorFromRGB` and `CPColor(String)` is `ParseColor`, which returns an error for invalid text. As in Scala, text without `0x` or `#` is decimal.
- `TransformRGB` with three factors replaces both `transformRGB` functions and `mult`: `c.mult(c.delta(d))` is `c.TransformRGB(c.Delta(d))`.
- `TransformRGB`, `Map` and the arithmetic return an error for an invalid color. `Darker`, `Lighter`, `MixColors` and `ColorGradientFunc` panic on invalid arguments, so that they can be used in expressions.
- `mixture`, `gradientSeq` and `gradientFun` are `MixColors`, `ColorGradient` and `ColorGradientFunc`.
- `hue`, `saturation`, `brightness` and `hsb` are one method, `HSB`.
- The setting for 8-bit colors is the environment variable `GHOSTPLAY_FORCE_8BIT_COLOR`, read once at start. In Scala it is `COSPLAY_FORCE_8BIT_COLOR`.
- `color8Bit` is the function `Uses8BitColors()`, because it is the same for all colors, and `color24Bit` is `!Uses8BitColors()`.
- `<`, `<=`, `>` and `>=` between colors are `Less`, `LessOrEqual`, `Greater` and `GreaterOrEqual`. They compare value by value.
- Not ported, because Go has an equivalent: `isZero` is `c == Color{}`, `isOne` is `c == Color{1, 1, 1}`, `isWhole` is always true, `isPositive` is `min(c.R, c.G, c.B) > 0`, and `c < 5` is `max(c.R, c.G, c.B) < 5`.
- Not ported: `awt` and the `XTERM_COLORS` table that only `awt` uses (needed only for `CPEmuTerminal`, which will not be ported), and the functions in `CPColorTests` that print HTML color swatches.

### CPRand

- `rand(seq)` and `seq.rand` are `Rand(s)`. The functions for random colors are calls like `Rand(ColorsX11Reds)` or `Rand(ColorsXtermAll)`.
- `RandInt(a, b)` replaces `randInt(from, to)`, `randIntExcl`, `randLong`, `randLongExcl` and `between` for ints and longs. The upper end is exclusive. The Scala docs for `randInt(from, to)` and `randLong` say it is inclusive, but the code excludes it.
- `RandFloat(a, b)` is `between` for floats and `RandFloat64(a, b)` for doubles.
- `randLoLetter` and `randUpLetter` are `RandLowerLetter` and `RandUpperLetter`.
- Not ported, because `math/rand/v2` has them: `randFloat()` is `rand.Float32()`, `randDouble()` is `rand.Float64()`, and `randInt()` is `rand.Int()`, or `int32(rand.Uint32())` if negative values are needed too.
- Invalid ranges and empty slices panic. In Scala they throw.

### CPGameInfo

- `CPGameInfo(name = "My Game")` is `NewGameInfo("My Game")`. Other values are set as fields. `semVer` is `Version`, and `minDim = None` is `Dim{}`.
- `id()` is the ID that `CPEngine.init` makes from the name for the folder of the game. Scala keeps only ASCII letters, digits and `_`, so a name such as "Змейка" gives an empty ID. Go keeps all letters and digits.
- Not ported: `initDim`, which only `CPEmuTerminal` uses, and the field `id`. Scala only writes it to the log and sends it in the usage ping, which is not ported.
- `NewEngine` returns an error if `id()` is empty.

### CPUtils

- All functions are private. `aaChar`, `splitBy` and `trimBy` have the same names. `splitByNewLine` is `splitLines`, `zipBytes` is `gzipBytes` and `unzipBytes` is `gunzipBytes`.
- `splitBy` always returns one part more than there are separators. In Scala an empty sequence gives no parts, and a sequence of n separators and nothing else gives n parts.
- `splitLines("")` returns no lines. In Scala it is one empty line. As in Scala, empty lines at the end are dropped, so don't use it to read files where they matter.
- Not ported, because Go has them:
  - `readStrings`, `readBytes`, `isResource`, `getStream` and the functions they use. They read a file, a classpath resource or a URL. Embedded assets and files can both be read with `fs.ReadFile`, so `CPImage`, `CPFIGLetFont` and `CPSound` can take an `fs.FS`. Loading from a URL would need its own code.
  - `par` is a `go` statement, and `sysEnv`, `sysEnvBool` and `isSysEnvSet` are `os.Getenv` and `os.LookupEnv`.
  - `hasDups` has one caller, `CPMarkup`. `newMarkup` compares the tags itself.
- Not ported: `startPing`, which sends usage data to Mixpanel when a game starts (game name, version and ID, OS, locale, time zone and a hash of the MAC address). GhostPlay has no usage tracking (decided 2026-12-27), so leave out the call in `CPEngine.init`.
- Not ported: `initLaF`, `PING_MSG` and the memory and CPU functions, which are only for the GUI windows, and private helpers that the engine doesn't need, such as `gzipFile`, `capitalize` and `mapStream`.

### CPCurve

- `lagrangePoly(Seq(x1 -> y1, x2 -> y2))` is `LagrangePoly([][2]float32{{x1, y1}, {x2, y2}})`. It has the same steps as Apache Commons Math, so no dependency is needed.
- As in Scala, two points with the same x are an error, and here it is a panic. When porting `CPParticleExample`, make sure that a particle never has a speed of 0 in one direction, because then all its points have the same x. `ConfettiParticle` shows how to avoid it.
- `linearGradient` is `LinearGradientFunc`. The Scala docs say that the end is inclusive, but the code stops one step before it. The Go version does the same, and its docs say so. It panics if the number of steps is not positive.
- `colorGradient` is not ported, because it only calls `CPColor.gradientFun`. Use `ColorGradientFunc`.

### CPGameObject

- `GameObject` is a struct to embed, created with `NewGameObject(id, tags...)`. An empty ID gives a random one, which replaces the default argument.
- `getId` is `ID()` and `getTags` is `Tags()`, a sorted slice. `HasAnyTag` is new, for the functions of `CPContainer` that find objects by tags.
- `equals` compares IDs in Scala. In Go compare `a.ID() == b.ID()`.

### CPContainer

- `container` is private and keeps the objects in the order they were added. In Scala the order is that of a hash map. `CPEngine` sorts objects by z-index with a stable sort, so this order decides which of two objects with the same z-index is on top. Use `slices.SortStableFunc` there.
- `add` returns an error for a duplicate ID. `getForTags` is `withAnyTag`, and `countForTags` is its length.
- `apply(id)`, which throws for an unknown ID, is `get(id)` with a check in the caller.
- `foreach` is a loop over `values()`, which is a copy.
- Not ported: `clear`, `contains`, `containsForTags`, `removeForTags` and `isEmpty`. The container is private, and the engine doesn't need them.

### CPPixel

- `Pixel` is a plain value that can be compared with `==`. `Char`, `Fg` and `Tag` are fields. The background is private, because it is optional: `Bg()` returns the color and whether there is one.
- `'x'&fg` is `NewPixel('x', fg)` and `'x'&&(fg, bg)` is `NewPixelBg('x', fg, bg)`. For a tag, add `.WithTag(tag)`.
- `withBg(Some(c))` is `WithBg(c)` and `withBg(None)` is `WithoutBg()`. `withFgBg` is `WithFg` followed by one of them.
- `CPPixel.XRAY` is `XRayPixel`, which is also the zero value `Pixel{}`.
- `CPPixel.seq` is `PixelRange` for a range of characters and `PixelSeq` for a string. Both take one function that returns the pixel for a character, instead of separate colors or color functions.
- `ansi` is the method `ANSI()`, built on each call. In Scala it is built once per pixel.
- New in Go: `Luma()` is the brightness of the whole pixel, including how much of its area the character fills. `Image.Sobel` uses it.

### CPMarkup

- `CPMarkup(fg, None, elements)` is `NewMarkup(fg, elements...)` and `CPMarkup(fg, Some(bg), elements)` is `NewMarkupBg(fg, bg, elements...)`. They replace the constructors with tuples and with a single element.
- Invalid tags panic, because they are mistakes in the calling code.
- `Process` panics for a closing tag without an opening one, where Scala throws `NoSuchElementException`. As in Scala, any closing tag ends the last opened element, and elements can be left open.
- `fg`, `bg` and `elements` are `Fg()`, `Bg()` and `Elements()`.

### CPPosPixel

- `PosPixel` is a plain struct with the fields `Px`, `X` and `Y`. `char`, `fg`, `bg` and `tag` are `Px.Char`, `Px.Fg`, `Px.Bg()` and `Px.Tag`. `p.withChar(ch)` is `p.Px = p.Px.WithChar(ch)`.
- `pos` and `toInt2` are `Pos()`.
- Not ported: the functions that compare positions. `X` and `Y` are fields, so `p.isTopOf(q)` is `p.Y < q.Y`, `p.isSameRow(q)` is `p.Y == q.Y`, `p.isSamePos(q)` is `p.Pos() == q.Pos()`, and so on.

### CPRect

- `new CPRect(x, y, dim)` is `NewRect(x, y, dim)`, and there is no constructor with a separate width and height. `Dim` can't be negative, so there is no error to return. `CPRect.ZERO` is `Rect{}`.
- `loop`, `loopHor` and `exists` are loops: `for x, y := range r.Points()`. `loopVert` is the same with `PointsByColumn`.
- `intersectWith` is `Intersect`, and `contains` for a rectangle is `ContainsRect`.
- Bugs in Scala that are fixed here:
  - `growTo` and `union` return a wrong size if the result doesn't start at 0. The union of (1,1,2,2) and (4,5,2,2) has size 6x7 in Scala, and the right size is 5x6.
  - `randX` and `randY` never return the last column or row, and throw if the width or height is 1. `CPSparkleShader` and `CPStarStreakShader` use them.
  - The constructor with two `CPInt2` points always sets the height to 1. The constructors with two points also need the top left corner first. `RectFromPoints` takes any two opposite corners.
- The functions inherited from `CPInt4` are called on `r.Int4()`, for example `r.Int4().Compare(other.Int4())`.
- Not ported: `xMin`, `yMin`, `w` and `h` (duplicates of `x`, `y`, `width` and `height`), and the float versions (use `float32(...)`).

### CPArray2D

- `NewArray2D` fills the array with zero values, where Scala has `null`. For pixels the zero value is `XRayPixel`, so the `null` checks in `CPArrayImage` and `CPFIGLetFont` need to be changed when porting them.
- The factory functions are `Array2DFromSlice` (pixels and width), `Array2DFromPosPixels` and `Array2DFromLines`. Lines are split into runes.
- `loop`, `foreach`, `contains`, `count` and the folds are loops over `a.Rect().Points()`. `isValid(x, y)` is `a.Rect().Contains(x, y)`.
- `Map` is one method, and its function always gets the position. `trim(blank)` is `Trim` with a function.
- As in Scala, `Extract` returns the array itself if the rectangle is not fully inside, and `Get` and `Set` fail outside the array (here with a panic).
- Bugs in Scala that are fixed here: `trim` throws if all values are blank, and doesn't trim the bottom if only one row is left and nothing else is trimmed.
- `column(i)` is `Column(x)`, which panics for a wrong x like `Row`. `split(num)` is `SplitN(n)`.
- Bug in Scala that is fixed here: `split(num)` returns num * num parts for a square array, and too many parts for some arrays that are higher than wide. `SplitN` always returns n parts.

### CPStyledString

- `styleStr(s, fg)` is `StyledString(s, fg)` and `styleStr(s, fg, bg)` is `StyledStringBg(s, fg, bg)`. Join the results with `slices.Concat` where Scala has `++`.
- The class `CPStyledString` is `StyledBuilder`. `build()` is `Pixels()`, `fgbg(fg, bg)` is `Fg(fg).Bg(bg)`, and `bg(None)` is `NoBg()`. The first foreground color is an argument of `NewStyledBuilder`, so it can't be missing.

### CPZPixel

- `ZPixel` is a plain struct with the fields `Px` and `Z`. `char`, `fg`, `bg` and `tag` are `Px.Char`, `Px.Fg`, `Px.Bg()` and `Px.Tag`. `p.withChar(ch)` is `p.Px = p.Px.WithChar(ch)`.

### CPZPixelPane

- The interface is `zpixelPane`. It is private, because only `CPCanvas` and `CPScreen` use it. `CPZPixelPane(arr, bgPx)` is `newArrayPane`.
- `getPixel(x, y)` is `ZPixel(x, y)`. Both `addPixel` functions are `SetZPixel(x, y, zpx)`, with the position first, as in `Array2D.Set`.
- The Scala docs for `addPixel` say that a pixel with a smaller z-index doesn't replace one with a larger z-index, but the code always replaces it. `CPCanvas` compares the z-indexes. The Go code does the same.
- Outside the pane, `SetZPixel` of the array pane panics, as in Scala. `screen` ignores such pixels.
- Not ported: `optPixel`. The interface is private, and the engine doesn't need it.

### CPBaseContext

- `BaseContext` is an interface. The other contexts embed it.
- `getLog`, `getGameCache` and `getSceneCache` are `Log()`, `GameCache()` and `SceneCache()`.
- `getFrameCount` and `getSceneFrameCount` are `Frame()` and `SceneFrame()`, as in `RenderStats`. Both start at 0.
- `getStartGameMs`, `getStartSceneMs` and `getFrameMs` are `GameStart()`, `SceneStart()` and `FrameStart()`. They return a `time.Time`, so `ctx.getFrameMs - startMs` is `ctx.FrameStart().Sub(start)`.

### CPSceneObjectContext

- `SceneObjectContext` is an interface that embeds `BaseContext`. `CPEngine` implements it.
- `getId`, `getOwner`, `getCanvas` and so on have no `get`. `getKbEvent` is `KeyboardEvent()`, `isKbKey` is `IsKeyPressed` and `consumeKbEvent` is `ConsumeKeyboardEvent`. `receiveMessage` is `ReceiveMessages`.
- `runLater(delayMs, f)` is `RunLater(delay, f)` with a `time.Duration`.
- Methods that are written with other methods:

| Scala | Go |
| --- | --- |
| `deleteMyself()` | `DeleteObject(ctx.ID())` |
| `acquireMyFocus()`, `releaseMyFocus()` | `AcquireFocus(ctx.ID())`, `ReleaseFocus(ctx.ID())` |
| `isFocusOwner(id)` | compare the result of `FocusOwner()` |
| `grabObject(id)` | `Object(id)` with a check in the caller |
| `countObjectsForTags(tags)` | `len(ctx.ObjectsWithAnyTag(tags...))` |
| `deleteObjectsForTags(tags)` | a loop over `ObjectsWithAnyTag` with `DeleteObject` |
| `addObject(obj, replace = true)` | `DeleteObject(obj.ID())`, then `AddObject(obj)` |
| `addScene(sc, switchTo = true)` | `AddScene(sc)`, then `SwitchScene(sc.ID())` |
| `addScene(sc, replace = true)` | `DeleteScene(sc.ID())`, then `AddScene(sc)` |
| `switchScene(id, delCur = true)` | `DeleteAndSwitchScene(id)` |
| `switchScene(id, delCur, props)` | `GameCache().Put(...)`, then a switch |
| `collisions(rect, zs)` | `CollisionsWith(rect, zs...)` |
| `collisions(x, y, zs)` | `CollisionsWith(NewRect(x, y, MustDim(1, 1)), zs...)` |

- The Scala docs say that an object must have all of the given tags, but the code needs only one. The Go version does the same, and its name says so.
- Bug in Scala that is fixed here: `collisions(zs)` returns the object itself too, because its shape overlaps itself.
- `collisions` finds only visible objects. The Scala docs don't say it, the Go docs do.
- Functions for `runLater` and `runNextFrame` get a context without an owner, or with the owner that switched the scene. The Go docs say not to use the owner there.

### CPShader

- `Shader` is an interface with only `Render`. It has no `Origin()`, because nothing in Scala reads the origin of a shader, and each shader would have to define it.
- A shader without state, such as `new CPShader { ... }` in the games, can be a `ShaderFunc`.

### CPSceneObject

- `SceneObject` is an interface, and `BaseSceneObject` is the struct to embed, with the defaults of the Scala class. A type has to define `Rect()` and `Z()`.
- `getX`, `getY`, `getDim`, `getWidth`, `getHeight`, `getX2` and `getY2` are all replaced by `Rect()`, for example `o.Rect().X` and `o.Rect().XMax()`.
- `show()` and `hide()` are `SetVisible(true)` and `SetVisible(false)`.
- A method of `BaseSceneObject` can't call `Rect()` of the type that embeds it. See `CollisionRect` in CPDynamicSprite.
- An invalid ID panics. An empty one gives a random ID, where Scala throws.
- `toExtStr` is `describeObject(o)`, for the log of `CPEngine`.

### CPScene

- `Scene` is an interface, and `BaseScene` is the struct. `new CPScene(id, None, bgPx, objs)` is `NewScene(id, Dim{}, bgPx, objs...)`. The zero `Dim` means the size of the terminal.
- A Scala object or class that extends `CPScene` is a struct that embeds `*BaseScene`. It is only needed for fields or lifecycle callbacks.
- `addObjects` is protected in Scala. In Go it is public, but it panics once the scene is started.
- `getBgColor` is `BgPixel().Bg()`.
- The engine uses `sc.base()` for the objects, camera, dimension and background pixel, but passes `sc` itself to `startObject` and the other lifecycle functions. Otherwise the callbacks of the embedding type are not called.

### CPDynamicSprite

- `DynamicSprite` is a struct to embed, like `BaseSceneObject`. The common constructor arguments are in `SpriteOptions`, which the other dynamic sprites take too: `new CPXyzSprite("id", x, y, z, ..., collidable, shaders, tags)` is `NewXyzSprite(..., SpriteOptions{ID: "id", X: x, ...})`.
- Each sprite type that embeds `DynamicSprite` has to define `Rect()` and also `CollisionRect()`, as `return s.Rect(), s.IsCollidable()`. If `CollisionRect()` is missing, the `Collidable` option has no effect.
- `getX` and `getY` are `X()` and `Y()`. `incrX(d)` is `SetX(s.X() + d)`. `setXYZ` is `SetXY` and `SetZ`.
- `resetXYZ` is `Reset()`, and `resetXY` is `ResetXY()`.
- `initX`, `initY` and `initZ` are `InitX()`, `InitY()` and `InitZ()`.
- Some Scala sprites override `getX` and `getY` to return a rounded `float`. In Go `Rect()` and `Render` of the embedded sprite don't call such overrides, so call `SetXY` with the rounded values in `Update`.
- Random IDs have no prefix such as `img-spr-`. This is the same for all sprites.

### CPImageSprite

- `new CPImageSprite(id, x, y, z, img)` is `NewImageSprite(img, SpriteOptions{...})`. `getImage` is `Image()`.
- A Scala sprite that overrides `update` is a struct that embeds `*ImageSprite` and defines `Update`.
- `initImg` is `InitImage()`. `CPImageSprite(xf = ..., yf = ..., img = img)` is `NewImageSpriteFunc(img, pos, opts)`, with one function that returns both coordinates.

### CPCanvasSprite

- `new CPCanvasSprite(id, shaders, tags)` with an overridden `render` is `NewCanvasSprite(id, draw, shaders, tags...)`, where `draw` is the body of `render`.
- A Scala sprite that has its own state or overrides `update` is a struct that embeds `*CanvasSprite`. Its `Update` has to call `CanvasSprite.Update`, like `super.update(ctx)`.
- As in Scala, `Rect()` is the camera frame at the time of `Update`. If the camera moves on the same frame, `Rect()` is one frame behind.
- `CPArtPolylineApp` is an app to look at, without checks. In Go it is a test. The expected picture is the output of the Go version, checked by eye and not compared with a run of the Scala app.

### CPCenteredImageSprite

- `new CPCenteredImageSprite(id, img, z, orient = HOR)` is `NewCenteredImageSprite(img, CenterHor, SpriteOptions{ID: id, Z: z})`. The orientation has no default: `BOTH` is `CenterBoth`, and `VERT` is `CenterVert`.
- With `CenterHor` or `CenterVert` the other coordinate can be set in `SpriteOptions`. In Scala it needs a call of `setY` or `setX`.
- There is no Scala test.

### CPOffScreenSprite

- `new CPOffScreenSprite(shaders)` is `NewOffScreenSprite("", shaders)`, and for one shader `NewOffScreenSprite("", []Shader{sh})`.
- `CPOffScreenSprite(f)` is `NewUpdateSprite(f)`.

### CPKeyboardSprite

- There is no separate type. The constructors are functions that return an `*OffScreenSprite`:
  - `new CPKeyboardSprite((ctx, key) => ...)` is `NewKeyboardSprite(f)`.
  - `CPKeyboardSprite(_.exitGame(), KEY_LO_Q, KEY_UP_Q)` is `NewKeySprite(SceneObjectContext.ExitGame, KeyLoQ, KeyUpQ)`.

### CPAnimationContext and CPAnimationKeyFrame

- `AnimationContext` is an interface that embeds `BaseContext`. `getX` is `X()` and so on, and `receiveMessage` is `ReceiveMessages()`.
- `AnimationKeyFrame` is a plain struct with the fields `AnimationID`, `Image` and `Index`.

### CPAnimation

- `Animation` is an interface. `keyFrame(ctx)` is `KeyFrame(ctx)`, which returns false for `None`. `getKeyFrameCount` is `KeyFrameCount()`.
- `CPAnimation.filmStrip("ani", 100.ms, imgs = imgs)` is `NewFilmStrip("ani", 100*time.Millisecond, LoopForward, imgs...)`. `CPAnimation.timeBased("ani", frames = Seq(img -> 100.ms))` is `NewTimeBasedAnimation("ani", LoopForward, TimedImage{img, 100 * time.Millisecond})`.
- `loop` and `bounce` are one argument: `LoopForward` is the default in Scala, `LoopBounce` is `bounce = true`, and `LoopNone` is `loop = false`. `bounce` without `loop`, which throws in Scala, can't be written.
- As in Scala, an image changes on the first frame after its time has passed, so it is shown a little longer than its duration.
- `CPAnimation.previewAnimation(ani, dim)` is `PreviewAnimation(ani, dim)`. `CPImage.previewAnimation(imgs)` is the same with a `NewFilmStrip` of 200 ms.
- Bug in Scala that is fixed here: a bouncing animation with one image throws when the time of the image has passed.
- `ani.isFirstFrame(kf)` and `ani.isLastFrame(kf)` are `kf.IsFirstOf(ani)` and `kf.IsLastOf(ani)`. As methods of the interface, each animation would have to define them.

### CPAnimationSprite

- `new CPAnimationSprite("id", anis, x, y, z, "ani", collidable, shaders)` is `NewAnimationSprite(anis, "ani", SpriteOptions{ID: "id", X: x, ...})`.
- `getCurrentAnimation` is `Animation()`.
- `change(id)` is `Change(id)`, and `change(id, finish = false)` is `ChangeNow(id)`. `splice` is `Splice` and `SpliceNow` in the same way. For `reset = false` use `ChangeWith` or `SpliceWith` with `ChangeOptions{Continue: true}`.
- `setOnKeyFrameChange(id, Some(f))` is `SetOnKeyFrameChange(id, f)`, and `None` is `nil`. The function is called after the sprite has the new image. In Scala it is called before that.
- A Scala sprite that overrides `update` is a struct that embeds `*AnimationSprite`. Its `Update` has to call `s.AnimationSprite.Update(ctx)`.
- As in Scala, `Change` shows the last image of the old animation for only one frame of the game.
- Bugs in Scala that are fixed here:
  - After an animation without a loop ends, the sprite shows its last image forever. The docs of `keyFrame` say that the sprite is hidden, and here it is.
  - For the same reason, the old animation never continues after `splice`.
  - A change that waits for the last image is not canceled by later calls. After `change("a")` and `change("b", finish = false)`, the sprite still changes to `a` when `b` reaches its last image. In `CPAnimationExample` a call of `change` with the current animation doesn't cancel it either, so the player can stop walking while the key is held. In Go the last call wins.
  - `rewind` ignores its arguments.
  - A waiting change never happens while the sprite is hidden or outside of the camera.
- `getAnimations` is `Animations()`, and `contains(id)` is `HasAnimation(id)`. `rewind()` is `Rewind()`, and `rewind(finish = false)` is `RewindNow()`. For `rewind(reset = false)` use `ChangeWith` with the ID of the first animation. `resetAni()` is `s.Animation().Reset()`.

### CPImage

- `Image` is a struct with a function that returns the pixels, so there are no subclasses. `getPixel(x, y)` is `Pixel(x, y)`, `toArray2D` is `Array2D()`, `isSameAs` is `SamePixels` and `getOrigin` is `Origin()`.
- `loop`, `loopHor`, `loopVert`, `foreach` and `exists` are loops over `img.Rect().Points()` or `PointsByColumn()`.
- `load(path, skin)` is `LoadImage(fsys, name)` followed by `img.Skin(f)`. `fsys` is an `embed.FS` or `os.DirFS(dir)`. It also replaces `loadRexXp`, `loadRexCsv` and `loadTxt`, and picks the format by the file extension. Loading from a URL is not ported.
- As in Scala, `Skin`, `HorFlip` and `VerFlip` don't store pixels. `copy(skin)` is `Skin(f).Copy()`.
- `trimBg(isBgPx)` is `ReplaceBg(isBg, XRayPixel)`. There are no default background pixels, so pass `XRayPixel`.
- Bugs in Scala that are fixed here:
  - `isSameAs` returns true if only one pixel is the same.
  - `resizeByDim` ignores `bgPx`, and the result is one row or column off if the difference in size is odd.
  - `stitchBelow` and `stitchRight` throw with the default `bgPx`, because a canvas can't have a transparent background.
  - `horFlip` and `verFlip` don't change an image with one pixel.
- `previewImage(img)` is `PreviewImage(img)`. For `previewAnimation(imgs)` see CPAnimation. They return an error. For another background use `PreviewImageBg` and `PreviewAnimationBg`. Ctrl-C also exits.
- `vertImage` and `horImage` are `VertImage` and `HorImage`. `copyRect(rect, skin)` is `CopyRect(r).Skin(f).Copy()`. As in Scala, it copies the whole image if the rectangle is not fully inside.
- New in Go: `Image.Sobel`, `Canvas.Sobel`, `SolidLuma` and `Gradient` in `sobel.go` find edges with a Sobel filter. There is no Scala file for it.

### CPArrayImage

- There is no separate type. The constructors are functions that return an `Image`:
  - `new CPArrayImage(arr)` is `NewImage(arr)`.
  - `new CPArrayImage(prepSeq(s), skin)` is `ImageFromLines(ArtLines(s), skin)`. `prepSeq('#', s, true)` is `ArtLinesMargin('#', s)`.
  - `new CPArrayImage(s, fg)` is `ImageFromPixels(StyledString(s, fg))`, and with a background color `StyledStringBg`.
  - `CPArrayImage(pxs, spacePx, align)` is `ImageFromText`. The alignments -1, 0, 1 and 2 are `AlignLeft`, `AlignCenter`, `AlignRight` and `AlignNone`.
- A Go raw string can't contain a backtick. For art with backticks, join raw strings with the backtick in double quotes.
- `prepPadSeq(len, s)` is `PadLines(ArtLines(s), len)`.
- `prepSeq('|', s, trim = false)` is `ArtLinesUntrimmed('|', s)`. Lines at the end that have only a margin character are kept. Scala drops them.

### CPCanvas

- Overloads for one pixel, several pixels and a function are one method with a `PixelFunc`. `SolidPixel(px)` and `CyclePixels(pxs...)` return such functions. Overloads for coordinates and dimensions are one method with a `Rect`, for example `RectFromPoints(Int2{x1, y1}, Int2{x2, y2})`.
- `CPCanvas(dim, bgPx)` is `NewCanvas`. `new CPCanvas(pane, clip)` is `newCanvas`, for `CPScreen`.
- `getZPixel` is `ZPixel`. `isValid(x, y)` is `c.Rect().Contains(x, y)`, `xMax` is `c.Rect().XMax()` and `xCenter` is `c.Rect().CenterX()`.
- `drawString(x, y, z, s, fg)` is `DrawPixels(StyledString(s, fg), x, y, z)`.
- `drawArtVector` is `DrawArtLine(start, VectorEnd(start, deg, length, xFactor, yFactor), ...)`, and `drawVector` is the same with `DrawLine`.
- The factors, `densFactor` and `fillGaps` of `drawCircle` are in `CircleStyle`. `DefaultCircle` has the values 2, 1, 0.5 and true, which the Scala docs recommend.
- `drawRectBorder` is `DrawBorder` with `NewBorder(chars, f)`, and `drawSimpleBorder` is `DrawBorder` with `SimpleBorder(vert, hor, corner)`. The title is drawn separately with `DrawPixels`. The skin function takes the pixel first, as in `Image.Skin`.
- `capture()` is `Capture(c.Rect())`. Z-indexes are optional arguments.
- Pixel functions are called once per drawn point. In Scala art lines and circles call them twice, and `fill` can call them several times for one point. The function for art lines gets the pixel with the character of the line.
- Polylines with fewer than two points draw nothing. In Scala they throw.
- Bugs in Scala that are fixed here:
  - `antialias` changes the canvas while it checks the neighbors, so a circle gets different characters on its left and right sides. The canvas example uses it.
  - `antialias`, `fill` and art lines throw if they go outside the canvas.
  - `antialias` ignores the clipping region.
  - `copyRect` uses the X offset for Y. It also reads pixels that it has already changed if the two areas overlap, and throws if the source is partly outside of the canvas.
- Lines, art lines, vectors, circles, `fill`, flips and the XP format were compared with the output of the compiled Scala code (2026-12-27), and they are the same.
- `linePixels`, `polylinePixels` and `circlePixels` are the functions `LinePixels`, `PolylinePixels` and `CirclePixels`, because they don't need a canvas. `artLinePixels` is a method of `Canvas`. `vectorPixels` is `LinePixels(start, VectorEnd(...), pxf)`.
- `drawLine` with separate end pixels is `DrawLine` with `EndPixels(a, b, startPx, linePx, endPx)`.
- `drawStyledString(x, y, z, ss)` is `DrawPixels(b.Pixels(), x, y, z)`, and `drawPixels(x, y, z, len, pxf)` is `FillRect(NewRect(x, y, MustDim(len, 1)), z, pxf)`.
- `InversePixel` ignores positions outside of the clipping region. In Scala it throws outside of the canvas.

### CPAsciiTable

- `CPAsciiTable(hdrs*)` is `NewAsciiTable(header...)`, and `tbl += (a, b)` is `tbl.AddRow(a, b)`.
- `tbl.info(log, Some("Header:"))` is `log.Infof("Header:\n%v", tbl)`, and so on for the other levels.
- A cell with several lines is text with `\n`. In Scala it is a sequence.
- The style string is replaced by the fields of `TableCell`. `leftPad: 0` is `LeftPad: -1`, because 0 is the default of one space, and so is `rightPad`. The alignments are the same constants as for `ImageFromText`.
- A row with a wrong number of cells panics in `AddRow`. In Scala it fails when the table is converted to a string.
- `nil` is written as `<nil>`, where Scala has `<null>`.
- Bugs in Scala that are fixed here:
  - With `maxWidth`, lines can be one character too long, and a word that is longer than `maxWidth` adds empty lines and is not split.
  - A line with only spaces is dropped.
- Tables without `maxWidth` were compared with the output of the compiled Scala code (2026-12-27), and they are the same. This includes the padding, margins, borders and `breakUpByWords = false`.
- `visLength` from `CPEngine` is `visLen`. `visOnly` is not ported: it is a private helper.
- `margin(...)` is the field `Margin`, `insideBorder` is `RowBorders` and `multiLineAutoBorder` is `MultiLineBorders`. `breakUpByWords = false` is `BreakWords: true` in a `TableCell`, because in Go the header is created before a field of the table can be set.
- `toImage(skin)` is `Image(skin)`. The left and right margins are kept. Scala removes them, but keeps the lines of the top and bottom margins. Control characters are left out, because they can't be drawn.
- Not ported: `render`, which is `fmt.Fprintln(w, tbl)` or `os.WriteFile`. `startRow`, `endRow` and the functions that add single cells are `AddRow(cells...)` with a slice, and `of(hdrs, data)` is a loop over the rows.

### CPScreen

- `screen` is private, because only `CPEngine` and the terminal use it. `newCanvas()` is `canvas()` and `getRect` is `rect()`.
- A transparent background pixel panics in `newScreen`. Scala doesn't check it, so check the background pixel when porting `CPScene`.
- Not ported: `copy`, `copyTo`, `equals`, `apply`, `optPixel` and `newCanvas(clip)`. Only the tests use some of them, and `screen_test.go` uses the array of the screen.

### CPTerminal

- There is one terminal, so `terminal` is a private struct. The interface `terminalDevice` is the part that tests replace.
- Unlike Scala, which writes a cursor position and both colors for each changed pixel, `render` leaves out the position after a printable ASCII character directly to the left, and colors that are the same as the last ones of the frame. Each frame with changes is written as synchronized output (`CSI ?2026h` and `CSI ?2026l`), so that terminals that support it show complete frames. `Close` turns it off.
- `render`, `getDim`, `setTitle`, `nativeKbRead` and `dispose` are `render`, `dim`, `SetTitle`, `ReadChar` and `Close`. All of them return an error.
- The setting `COSPLAY_TERM_CLASSNAME` is not ported.
- Not ported: `isNative` (it is always true), `kbRead` (only for `CPEmuTerminal`) and `getRootLog` (use `RootLog()`).

### CPLog

- `Log` is a struct, and there is one implementation. It replaces `CPGuiLog`, and `Log4jMirrorLog` and `BufferedLog` from `CPEngine`.
- `CPEngine.rootLog()` is `RootLog()`, with the category `ghostplay`. It works before the engine is initialized: messages are kept in memory until the file is open.
- `getLog(category)` is `Sub(category)`. `trace(obj, ex)` is `Tracef(format, args...)`, and so on for the other levels. Errors are ordinary arguments: `log.Errorf("can't load %s: %v", name, err)`. `Fatalf` doesn't exit the program.
- `tracex(n, obj)` and the other functions with `x` are `log.Every(n).Tracef(...)`.
- The file is `~/.ghostplay/<game ID>/log/log.txt`. At 10 MB it is renamed to `log.txt.old`, and only one old file is kept. Scala starts a new file every day and at 250 MB, and compresses the old ones.
- A line is the time, level, category and message. Unlike in Scala, there is no thread name.
- Bug in Scala that is fixed here: `enable`, `disable` and `setThrottle` on a log from the engine don't affect the file, and `getLog` on it doesn't copy the levels and the throttle.
- `snapshot()` is `Snapshot(stats)`. `Log` doesn't know the engine, so the caller passes the result of `ctx.RenderStats()`. The last column is called `RndObj#`, see CPRenderStats.

### CPJLineTerminal

- `internal/term` has the part that doesn't need engine types: raw mode, the alternate screen, size, title, keyboard input and restoring the terminal. Rendering is in `terminal.go` in the root package. See CPTerminal.
- `nativeKbRead(timeoutMs)` is `ReadChar(timeout)`. It returns `ErrTimeout` or `io.EOF` where Scala returns -2 or -1.
- `getDim` is `Size`, which asks the system on each call. There is no thread that polls the size.
- The shutdown hook is a signal handler. It restores the terminal and exits on SIGINT, SIGTERM and SIGHUP. As in Scala, Ctrl-C is an ordinary key, so a game needs its own way to exit. After a panic the terminal is restored only if `Close` is deferred.
- `TestOpen` needs a real terminal, so `go test` skips it. The comment on the test has the command to run it.
- On Windows, `Open` turns on escape sequences in the output with `SetConsoleMode`, and `Close` restores the mode. The code compiles for Windows but was not run there.

### CPInputContext and CPInput

- `InputContext` is `BaseContext` with `RenderStats()`. `poll(ctx)` is `Poll(ctx)`, which returns a `KeyboardKey` and false if there is none.
- As in Scala, all devices are polled on each frame. If several return a key, the one that was added first wins. In Scala the order is that of a hash set.

### CPEngine

- `CPEngine` is a singleton in Scala. In Go it is a struct, created with `NewEngine(info)`. A process can have only one, because there is one terminal and one log file.
- `engine.go` has the public API, `keyboard_reader.go` the keyboard reader, `game_loop.go` the loop (`gameLoop`), and `game_context.go` the `SceneObjectContext`.

| Scala | Go |
| --- | --- |
| `init(gameInfo)`, `dispose()` | `NewEngine(info)`, `eng.Close()` |
| `startGame(scs)`, `startGame(startSc, scs)` | `StartGame(scenes...)`, `StartGameAt(id, scenes...)` |
| `initEff`, `startGameEff`, `disposeEff` | the same functions, which return an error |
| `fps`, `frameMillis`, `frameMicros`, `frameNanos` | the constants `FPS` and `FrameTime` |
| `enableCtrlFps`, `isCtrlFps`, `showFpsOverlay` | `EnableCtrlFPS`, `IsCtrlFPS`, `ShowFPSOverlay` |
| `homeFile`, `homeDir`, `tempFile` | `HomeFile`, `HomeDir`, `TempFile`, which return a path |
| `rootLog()` | `RootLog()`, see CPLog |

- The files of a game are in `~/.ghostplay/<game ID>`. `HomeFile` and `HomeDir` return an error for a path that leads out of the `data` folder.
- `StartGame` returns an error for bad arguments, a small terminal, a scene without objects and a failed terminal. Mistakes in game code during the game panic, as the docs of `SceneObjectContext` say.
- After an escape character the keyboard reader waits 10 ms for the rest of the key, where Scala waits 1 ms. With 1 ms a busy computer could split an arrow key into Esc and other keys.
- As in Scala, a panning step below 0.5 is rounded to 0, so the camera doesn't move.
- Bugs in Scala that are fixed here:
  - The check of `minDim` fails only if the terminal is both narrower and lower.
  - When a scene is deleted, its objects are not stopped.
  - An object that is added on the frame of a scene switch is deactivated without being started, and is never started later.
  - `runLater` with no delay, called from a `runLater` function, is lost.
  - A `runLater` function that switches the scene is called again by the switch, without end.
  - The low 1% FPS misses new slow frames until an old one leaves the list.
  - Messages from `CPEngine.sendMessage` arrive one frame later than the docs say.
  - After a pause, the first frame has the time from before the pause.
  - `releaseFocus` ignores an `acquireFocus` from the same frame.
  - A failed screenshot ends the game. In Go it is logged.
- Different from Scala: a panic in `OnStop` is not caught. In Scala it is logged.
- Not ported: `openLog`, `enableCtrlLog`, `isCtrlLog`, `debugStep` and `startDebug`, which are only for the log window, the startup logo, `isInit`, which only `CPSound` and the tests use, the setting `COSPLAY_KB_LOG`, and the global helpers at the top of the file, such as `x.?` and `x.seq`.

### Key releases (not in Scala)

Added on 2027-01-01 for games that need held keys, such as shooters and platformers. CosPlay has no such feature.

- `GameInfo.KeyReleases` turns on the Kitty keyboard protocol with all five of its flags, and focus events. `HasKeyReleases`, `IsKeyDown` and `LastKeyDown` are in `SceneObjectContext`. Without `KeyReleases`, the terminal gets the same codes as before.
- The code is in `keyboard_reader.go` and `internal/term`. The example is `examples/heldkeys`.
- `HasKeyReleases` is true only after the first repeat or release. If the user has turned off the setting for it, iTerm2 says that it reports releases, but doesn't.
- All keys are released when the window loses the focus or Cmd is pressed or released, because the terminal may not report releases then.
- `Close` waits for 50 ms after it has turned the protocol off. Otherwise the release of the key that ended the game could end up in the shell as text.
- For all games: an unknown code that starts with `ESC [` is now read up to its end. Before, the rest of a long one could arrive as other keys.

### CPSound

| Scala | Go |
| --- | --- |
| `CPSound(src, tags)` | `LoadSound(fsys, name, tags...)`, which returns an error |
| `CPSound(src, vol)` | `LoadSound`, then `SetVolume(vol)` |
| `play(fadeInMs)`, `play(fadeInMs, endFun)` | `Play(fadeIn)`, `PlayFunc(fadeIn, onEnd)` |
| `loop(fadeInMs)`, `loop(fadeInMs, endFun)` | `Loop(fadeIn)`, `LoopFunc(fadeIn, onEnd)` |
| `replay`, `fadeIn`, `toggle`, `stop` | `Replay`, `FadeIn`, `Toggle`, `Stop`, with a `time.Duration`. Without a fade it is 0. |
| `getTotalDuration`, `getCurrentTime` | `Duration()`, `Position()` |
| `getVolume`, `getBalance`, `getRate` | `Volume()`, `Balance()`, `Rate()` |
| `dispose()` | `Close()` |
| `CPSound.stopAll(fadeOutMs, tags)` | `StopSounds(fadeOut, tags...)` |
| `CPSound.foreach(f, tags)`, `CPSound.disposeAll(tags)` | a loop over `Sounds(tags...)` |

- The formats are WAV, MP3, Ogg Vorbis and FLAC. AIFF, AU, MIDI and loading from a URL are not ported (decided 2026-12-27). All sounds of CosPlay are WAV files.
- A sound is decoded into memory when it is loaded. Playback, fades, balance and rate are in `internal/audio`. beep is used only for decoding, because its speaker doesn't report a missing audio device on Linux.
- The engine doesn't have to exist before a sound is loaded. Without an audio device there is a warning in the log, and sounds play silently, so callbacks still work.
- As in Scala, `Play` doesn't restart a sound that is playing, `Loop` goes on from the position where the sound was paused (the Scala docs say it starts from the beginning), and callbacks are called on another goroutine.
- `Seek` also works when the sound is stopped, and sets where it will start.
- `SampleRate` and `Samples` are new in Go. `BeatShader` needs them, because Scala reads the sound file a second time.
- Bugs in Scala that are fixed here:
  - `dispose` calls `tracks.remove(src)`, but the sounds are stored by their random ID, so they are never removed.
  - `toggle` turns a paused loop into a sound that is played once.
  - `play` or `loop` during a fade-out doesn't cancel it, so the sound stops soon after.
  - `setVolume` during a fade is overwritten by the fade, and a second `fadeIn` during a fade-in makes the sound quieter for good.
  - `getVolume` can be outside of the range from 0 to 1 after `adjustVolume`.
- There is no Scala test. The example is `examples/sound`.

### CPFont

- `Font` is an interface with the methods `Origin`, `Height`, `Baseline`, `MaxWidth` (`getWidth`), `Render` and `RenderBg`.
- `font.render(s, fg)` is `font.Render(s, fg)`, and with a background color `font.RenderBg(s, fg, bg)`. They return no error. A character that the font doesn't have is a mistake in the calling code (`!>` in Scala), so `Render` panics.
- `font.renderMulti(s, fg, bg, align)` is `RenderText(font, s, fg, align)` or `RenderTextBg(font, s, fg, bg, align)`. The alignments -1, 0 and 1 are `AlignLeft`, `AlignCenter` and `AlignRight`. There is no default, which is 0 in Scala.
- As in Scala, blank lines are left out, and text with only blank lines is a mistake in the calling code (a panic).
- `font.renderSeq(ss, fg, bg, align)` is `RenderLines(font, lines, fg, align)` or `RenderLinesBg(font, lines, fg, bg, align)`. As in Scala, they keep blank lines.
- Not ported: `isSystem` (use `font == SystemFont`) and `getEncoding`, because Go strings are always UTF-8.
- There is no Scala test. `CPFIGLetFontTests` belongs to `CPFIGLetFont`.

### CPSystemFont

- `CPSystemFont` is the variable `SystemFont`, of the type `Font`.
- `CPSystemFont.renderAsSeq(s, fg, bg)` is `StyledString(s, fg)` or `StyledStringBg(s, fg, bg)`.
- As in Scala, `Render` makes one row of pixels, also if the text has line ends. For several lines use `RenderText`.
- The tests in `CPImageTests` that use this font were ported with `CPImage`.

### CPFIGLetFont

| Scala | Go |
| --- | --- |
| `CPFIGLetFont(path)` | `LoadFIGletFont(fsys, name)`, which returns an error |
| `FIG_OGRE`, `FIG_3X5` | `fonts.Ogre()`, `fonts.Fig3x5()`, in the package `prefabs/fonts` |
| `withKerning()`, `withFullWidth()` | `WithKerning()`, `WithFullWidth()` |
| `withControlSmushing()`, `withUniversalSmushing()` | `WithControlSmushing()`, `WithUniversalSmushing()` |

- `prefabs/fonts` has all 277 fonts (decided 2026-12-27). They are embedded in each program that imports the package, about 3 MB. A font is loaded on the first call of its function, like the `lazy val` in Scala. `Patorjk's Cheese.flf` is renamed to `Patorjks Cheese.flf`, because `go:embed` doesn't allow the apostrophe.
- All 277 fonts were loaded in both languages, and 10 texts were rendered in the 5 layouts. The images are the same, except for the fixed bugs below.
- As in Scala, blank rows and columns around the text are removed, so the height of an image depends on the text. The smushing also differs from the `figlet` program in the same way as in Scala: characters can move over each other by one column even if no rule applies.
- Bugs in Scala that are fixed here:
  - A character that moves to the start of the image is not checked for an overlap there, so a part of it can be lost. An example is " x" in Ogre and Big.
  - The character after a narrow one that is below a part of its neighbor, as in "T.T", can lose a part.
  - Text with only spaces throws in some fonts, and in others blank rows are left at the bottom. The cause is `trim`, see CPArray2D.
  - The fallback to windows-1252 works only for resources. For a file on disk the constructor throws.
- `ALL_FIG_FONTS` is `fonts.All()`, and `HEIGHT_8_FIGLET_FONTS` is `fonts.ByHeight(8)`.

### Prefab images

- `CPAlienImage` is `images.Alien`, and `CPSpinningGlobeAniImage` is `ani.SpinningGlobe`. They are variables of the type `*ghostplay.Image`.
- Some sizes in the Scala comments are wrong. The Go docs have the real ones.
- `CPGuitarImage`, which is in `CPGitarImage.scala`, is `images.Guitar`. `images.Guitar` and `images.Speck` are loaded from embedded files. `speck.csv` is copied too, but nothing uses it in Go or in Scala.
- The `preview...` main functions are replaced by `examples/preview`. Add each new image to its `previews` map, with the size of a frame for an animation.

### CPMoonVideo

- `CPMoonVideo` is `videos.Moon`. The frames are in `prefabs/videos/moon.txt`, with a form feed between them. They are decoded on first use.
- `previewMoonVideo` is `go run ./examples/preview moon`.
- There is no Scala test.

### CPDurationShader

- `DurationShader` is a struct to embed. In Scala each shader with a number of frames (`CPFadeOutShader`, `CPFadeInShader`, `CPRandomFadeInShader`, `CPSlideInShader` and `CPSlideOutShader`) has its own copy of the frame counter, `start`, `setDuration`, `setOnFinish`, `isActive` and the loop over the pixels. In Go they are all in `DurationShader`, and the constructor arguments are in `DurationShaderOptions`.
- `checkDuration` and `checkBgPixel` are part of `NewDurationShader` and `SetDuration`. They panic, where Scala throws.
- `CPShimmerShader` and `CPSparkleShader` only use `checkDuration`. They measure time instead of counting frames, have no background pixel and can last forever, so they don't embed `DurationShader`. In Go they and `CPStarStreakShader` embed `timedShader` in `prefabs/shaders/timed_shader.go`, which has the duration, `Start`, `Stop`, `Toggle` and `IsActive`.
- `AutoStart` is false by default. In Scala it is true by default for all shaders with a number of frames, except for the ones that fade or slide out. Set it when porting their callers.
- `start(onFinish)` is `SetOnFinish(onFinish)` and then `Start()`.
- Bug in Scala that is fixed here: if `setDuration` makes an active effect shorter than the time that has passed, the shader throws or never ends. In Go the next frame is the last one.

### CPFadeOutShader

- `new CPFadeOutShader(true, 300, bgPx, onFinish)` is `NewFadeOutShader(DurationShaderOptions{EntireFrame: true, Duration: 300 * time.Millisecond, BgPx: bgPx, OnFinish: onFinish})`.
- The Scala docs for `balance` are the wrong way around for this shader: 0 is the color of the pixel, and 1 is the background.
- There is no Scala test.

### CPFadeInShader

- `new CPFadeInShader(true, 500, bgPx)` is `shaders.NewFadeInShader(ghostplay.DurationShaderOptions{EntireFrame: true, Duration: 500 * time.Millisecond, BgPx: bgPx, AutoStart: true})`. In Scala `autoStart` is true by default, see CPDurationShader.
- There is no Scala test.

### CPRandomFadeInShader

- `new CPRandomFadeInShader(true, 2500, bgPx, keyFrame = 3)` is `shaders.NewRandomFadeInShader(shaders.RandomFadeInOptions{DurationShaderOptions: ghostplay.DurationShaderOptions{EntireFrame: true, Duration: 2500 * time.Millisecond, BgPx: bgPx, AutoStart: true}, KeyFrame: 3})`. In Scala `autoStart` is true by default, see CPDurationShader.
- The constructor panics if `KeyFrame` is not positive. Scala throws later, in `render`, if it is 0.
- As in Scala, a pixel never gets a random character if its foreground color is the same as the one of the background pixel.
- Bugs in Scala that are fixed here:
  - Between key frames Scala draws all characters of the last key frame again, also the real ones. If the image has changed since then, the old characters are drawn, and a pixel that was background on the key frame gets the character 0. In Go only the random characters are kept.
  - If the object moves, Scala picks new characters on each frame and ignores `keyFrame`. In Go the characters move with the object, as for CPShimmerShader.
  - If the effect is started again between key frames, it starts with the characters from the end of the last effect. In Go it starts with new ones.
- There is no Scala test.

### CPShimmerShader

- `new CPShimmerShader(false, colors, 7, autoStart = true, skip)` is `shaders.NewShimmerShader(shaders.ShimmerOptions{Colors: colors, KeyFrame: 7, AutoStart: true, Skip: skip})`.
- `durMs` is `Duration`, and 0 means that the effect has no end (`Long.MaxValue` in Scala). `onDuration` is `OnFinish`.
- The constructor panics if there are no colors or `KeyFrame` is not positive. Scala throws later, in `render`.
- Bugs in Scala that are fixed here:
  - Between key frames Scala draws the pixels of the last key frame again. If the object has moved or changed its image since then, the old pixels are drawn at the old place. In Go only the colors are kept, and they move with the object. `skip` is called on each frame.
  - With `autoStart` the duration is counted from the creation of the shader, so it can be over before the scene starts. In Go it is counted from the first frame.
- There is no Scala test.

### CPFadeShimmerLogoScene

- `new CPFadeShimmerLogoScene(id, dim, bgPx, colors, nextSc)` is `scenes.NewFadeShimmerLogoScene(id, scenes.FadeShimmerLogoOptions{Dim: dim, BgPx: bgPx, Colors: colors, NextScene: nextSc})`. It returns a `*ghostplay.BaseScene`.
- `fadeInMs`, `fadeOutMs` and `shimmerKeyFrame` are `FadeIn`, `FadeOut` and `KeyFrame`. 0 means the default value, which is the same as in Scala, except for `KeyFrame`: the colors change every 2.5 frames on average instead of every 2, because the user wanted a shimmer that is 20% slower.
- The logo is the one of GhostPlay instead of CosPlay. It is 62 characters wide.
- Not ported: `skipFn`, which is public in Scala, but only the shimmer shader of the scene uses it.
- The sprite with the logo and the shimmer shader is in `logo.go`, because `CPSlideShimmerLogoScene` uses the same one.
- There is no Scala test.

### CPCanvasExample

- The alien is `images.Alien`. Scala has a copy of the same image in the example.
- Ctrl-C also exits, because it is an ordinary key in GhostPlay. As in Scala, no key works while the logo is shown.
- The panel is filled together with its border area. In Scala the border is left out, but it is drawn over anyway.

### CPSlideDirection

- `CPSlideDirection.LEFT_TO_RIGHT` is `shaders.SlideLeftToRight`, and so on. It is the zero value, because it is the default of the logo scene. `CPSlideDirection.values` is `SlideDirections()`, in another order.
- `mkMatrix(dir, dim, maxFrmCnt)` is `dir.Matrix(dim, frames)`, which returns an `Array2D[int]`.
- Bugs in Scala that are fixed here:
  - `TOP_TO_BOTTOM` and `BOTTOM_TO_TOP` divide the time by the width instead of the height. In an area that is wider than high, all rows finish near the end of the effect, so there is hardly a slide. In an area that is higher than wide, the rows at the start of the slide are finished on the first frame.
  - If the height is odd, the middle row of `HOR_COLLAPSE` and `HOR_EXPAND` is finished on the first frame. For `HOR_COLLAPSE` it should be the last one. `VER_COLLAPSE` and `VER_EXPAND` have the same bug with the middle column.
- The matrices of the directions that are not random were compared with the output of the compiled Scala code for 7 sizes (2026-12-27). Apart from the fixed bugs, they are the same, except that a few pixels are finished one frame earlier or later, because Scala adds up rounding errors.
- There is no Scala test.

### CPSlideInShader, CPSlideOutShader

- `new CPSlideInShader(dir, false, 500, bgPx)` is `shaders.NewSlideInShader(dir, ghostplay.DurationShaderOptions{Duration: 500 * time.Millisecond, BgPx: bgPx, AutoStart: true})`. `AutoStart` is true by default in Scala for the slide in, see CPDurationShader.
- `CPSlideInShader.sigmoid(...)` and `CPSlideOutShader.sigmoid(...)` are the same functions with `Balance: ghostplay.SigmoidBalance`. It also works for the other shaders with a number of frames.
- As in Scala, the second argument of `Balance` is the frame on which the pixel is finished, instead of the number of frames of the effect.
- The Scala docs for `balance` are the wrong way around for `CPSlideOutShader`, as for `CPFadeOutShader`.
- Bug in Scala that is fixed here: after `setDuration` the pixels are still finished on the frames for the old duration, if the shader was already used.
- There is no Scala test.

### CPSlideShimmerLogoScene

- `new CPSlideShimmerLogoScene(id, dim, bgPx, colors, nextSc)` is `scenes.NewSlideShimmerLogoScene(id, scenes.SlideShimmerLogoOptions{Dim: dim, BgPx: bgPx, Colors: colors, NextScene: nextSc})`.
- `slideInMs`, `slideInDir`, `slideOutMs`, `slideOutDir` and `shimmerKeyFrame` are `SlideIn`, `SlideInDir`, `SlideOut`, `SlideOutDir` and `KeyFrame`. The zero values mean the defaults, which are the same as in Scala, except for `KeyFrame`. See CPFadeShimmerLogoScene.
- For the logo and `skipFn` see CPFadeShimmerLogoScene.
- There is no Scala test.

### CPSlideShaderExample

- The directions are played in the order of `SlideDirections()`, which starts with `LEFT_TO_RIGHT`. In Scala the first one is `HOR_COLLAPSE`.
- As in Scala, the image stays visible without a label after the last direction.
- Ctrl-C also exits, see CPCanvasExample.

### CPBubbleSprite

- `new CPBubbleSprite(id, img, x, y, z, dxf, dyf, bgPx, durMs, onFinish)` is `NewBubbleSprite(img, BubbleOptions{DX: dxf, DY: dyf, BgPx: bgPx, Duration: d, OnFinish: onFinish}, SpriteOptions{ID: id, X: x, ...})`. `DX` and `DY` can be nil.
- `autoDelete = false` is `Keep: true`. Setting the variable `onFinish` is `SetOnFinish`.
- New in Go: the sprite can have other shaders and a collision shape, because it takes `SpriteOptions`.
- Bug in Scala that is fixed here: `setX`, `setY` and `reset` have no effect, because the next `update` overwrites the position.
- There is no Scala test.

### CPLayoutCompiler

- `CPLayoutCompiler.compile(src)` is `layout.Compile(src)`, which returns an error. The parser is written by hand, so ANTLR is not needed. `CPLayoutSpec`, `CPLayoutRelation` and `CPLayoutDirection` are `Spec`, `Relation` and `Direction`, without `toString`, which only the test uses.
- The specs are sorted so that each object comes after the ones it refers to. A cycle is an error here. In Scala it is found on the first frame.
- Bugs in Scala that are fixed here:
  - Keywords and numbers, such as `x`, `top` or `7`, can't be used as IDs.
  - IDs with letters outside of ASCII are a syntax error, although a scene object can have such an ID.
- 3000 generated specifications, most of them with syntax errors, were compared with the output of the compiled Scala code (2026-12-27). The results are the same, except for the IDs above.
- `CPLayoutTests` is an `object`, and JUnit doesn't run those. Its specification has `offset` instead of `off`, which is a syntax error in both languages, so it is one of the error cases in Go.

### CPLayoutSprite

- `new CPLayoutSprite(id, spec, shaders, tags)` is `NewLayoutSprite(id, spec, shaders, tags...)`, which returns an error if the specification is wrong.
- `updateSpec` is private in Scala, although the docs say to use it. In Go `UpdateSpec` is public. If it returns an error, the old specification is kept.
- Any object with a `SetXY(x, y int)` method can be moved. In Scala it has to extend `CPDynamicSprite`.
- A missing object or one that can't be moved is a panic in the game, where Scala throws.
- As in Scala, `left`, `right`, `top` and `bottom` leave one column or row free, for the border of a panel. This is also the case at the edges of the scene. The Scala docs don't say this.
- Bug in Scala that is fixed here: `y: same(id)` uses the object in the `x` item instead of `id`.

### CPVideo

- `Video` is an interface. `getFrameCount`, `getFrameDim` and `getFrame(i)` are `FrameCount()`, `FrameDim()` and `Frame(i)`. A Scala object that extends `CPVideo` is a struct that embeds `GameObject` and defines these methods and `Origin`.
- `CPVideo.previewVideo(vid)` is `PreviewVideo(vid)`, and with another background `PreviewVideoBg`. They return an error. The help text has no entry for Ctrl-L, because there is no log window. Ctrl-C also exits. The line in the log about the video is left out.
- There is no Scala test.

### CPVideoSprite, CPVideoSpriteListener

- `new CPVideoSprite(id, vid, x, y, z, fps, autoPlay, loop)` is `NewVideoSprite(vid, VideoOptions{FPS: fps, AutoPlay: true, Loop: true}, SpriteOptions{ID: id, X: x, ...})`.
- `CPVideoSpriteListener` is an interface with the method `OnFrame`, also in `video_sprite.go`. Listeners are called in the order they were added.
- `getFrameIndex` is `FrameIndex()`. `Video()` is new.
- As in Scala, the playback pauses while the sprite is not drawn, and `IsPlaying()` stays true after the last frame of a video without a loop.
- Bugs in Scala that are fixed here:
  - The rectangle and the collision shape stay at the initial position when the sprite moves.
  - The first frame is shown for only one frame of the game, and often so is the first one after a pause or `seek`.
  - The video is too slow: a frame of the video changes on the first frame of the game that is later than its time, and the delay is never made up for. At 30 FPS some frames are shown twice. In Go the average speed is right.
  - `seek` accepts an index outside of the video, and the next `render` throws. In Go `Seek` panics.
- There is no Scala test.

### CPParticle, CPParticleEmitter

- `Particle` is an interface with `Update`, `X()`, `Y()`, `Z()`, `Pixel()` and `IsAlive()`.
- `CPParticleEmitter` is the interface `ParticleEmitter` and the struct `BaseParticleEmitter`. An emitter embeds the struct and defines `Emit`, and `Reset` if it has a state. As in Scala it is paused at first, and `Emit` has to check `IsPaused()`.
- `resume(reset = true)` is `Reset()` and then `Resume()`. An embedded struct can't call the `Reset` of the type that embeds it. This is the same for the sprite.
- `Origin()` is `"code"`. In Scala it is the class name.
- There is no Scala test.

### CPParticleSprite

- `new CPParticleSprite(id, emitters, collidable, shaders, tags)` is `NewParticleSprite(emitters, ParticleSpriteOptions{ID: id, ...})`. It doesn't take `SpriteOptions`, because the position comes from the particles.
- `setOnStart(Option(f))` and `setOnEnd(Option(f))` are the options `OnStart` and `OnEnd`, or `SetOnStart(f)` and `SetOnEnd(f)`. `None` is `nil`.
- `getX` and `getY` are the position of `Rect()`.
- As in Scala, a particle that dies in `Update` is still drawn on that frame.
- Bugs in Scala that are fixed here:
  - The size of the sprite is 1 too small in both directions. If all particles are in one row or column, the size is 0, and the engine doesn't draw the sprite.
  - `isPaused` returns `true` if no emitter is paused. In Go it is `true` if all are.
  - The start callback is called again without an end if new particles come on the frame when the last ones are dropped. In Go this continues the effect.
- There is no Scala test.

### CPConfettiParticle, CPConfettiEmitter

- The arguments `maxAge`, `colors`, `bgFg`, `chf` and `z` are in `ConfettiOptions`, which both take. `new CPConfettiEmitter(xf, yf, genSize, ...)` is `NewConfettiEmitter(pos, genSize, ConfettiOptions{...})`, with one function that returns both coordinates.
- As in Scala, the emission always takes 15 frames. `MaxAge` is only the age of the particles.
- Bugs in Scala that are fixed here:
  - `genSize` is ignored, and there are always 11 particles per frame. In Go it is used. To keep the look of the Scala games, pass 11 when porting `CPSnakePlayScene` (10 there), `CPBirdGameScene` (10) and `CPPongPlayScene` (15).
  - A particle with a speed of 0, or very close to it, in one direction throws an exception. In Go it doesn't move in this direction. The path of all other particles is the same.
  - The color goes one step further on each call of `getPixel`, so it is wrong after the sprite was invisible. In Go it depends on the age.
- There is no Scala test.

### CPStarStreakShader

- `new CPStarStreakShader(true, bg, streaks, autoStart = true, skip)` is `shaders.NewStarStreakShader(shaders.StarStreakOptions{EntireFrame: true, Bg: bg, Streaks: streaks, AutoStart: true, Skip: skip})`.
- `CPStarStreak('.', cs, 0.025, 30, (-.5f, 0f), 0)` is `shaders.StarStreak{Char: '.', Colors: cs, Ratio: 0.025, Steps: 30, DX: -0.5}`. It is in the same file.
- `durMs` is `Duration`, and 0 means that the effect has no end (`Long.MaxValue` in Scala). `onDuration` is `OnFinish`. `setStreaks` and `getStreaks` are `SetStreaks` and `Streaks`. `SetDuration` is new in Go, and the duration has the same minimum as for the shimmer and sparkle shaders.
- The constructor and `SetStreaks` also panic if `Steps` is not positive. Scala throws later, in `render`.
- As in Scala, `Ratio` is relative to the size of the canvas, also if the stars are only in the area of an object or in a smaller camera frame. `Skip` is only called for the positions of new stars, and stars can move out of the area.
- Bugs in Scala that are fixed here:
  - If `skip` returns `true` for all pixels, `render` never returns. In Go there are no new stars on that frame.
  - If the object is partly outside of the canvas, a new star there throws an exception. In Go new stars appear only on the canvas.
  - With `autoStart` and a duration, the effect ends on the first frame, because the start time is 0. In Go the duration is counted from the first frame.
  - Two equal streaks have the stars of only one.
- There is no Scala test.

### CPSparkleShader

- `new CPSparkleShader(true, colors, autoStart = true, skip)` is `shaders.NewSparkleShader(shaders.SparkleOptions{EntireFrame: true, Colors: colors, AutoStart: true, Skip: skip})`.
- `Ratio` and `Steps` are 0.04 and 40 if they are 0, which are the defaults in Scala. A ratio of 0 is allowed in Scala, but then the shader does nothing.
- `durMs` is `Duration`, and 0 means that the effect has no end (`Long.MaxValue` in Scala). `onDuration` is `OnFinish`.
- The constructor panics if `Steps` is less than 2. Scala throws later, in `render`.
- As in Scala, `Ratio` is relative to the size of the canvas, also if the shader is attached to a small object.
- Not ported: the class `Sparkle`, which is public in Scala, but only the shader uses it.
- Bugs in Scala that are fixed here:
  - If there are fewer pixels to pick from than the ratio asks for, `render` never returns. This happens with a small object: on a canvas of 100x50 the default ratio needs 200 pixels. It also happens if `skip` returns `true` for too many pixels. In Go all pixels that are left sparkle.
  - If the object is partly outside of the canvas, a pixel there throws an exception.
  - A sparkle draws the pixel that was there when it started. If the object has moved or changed its image since then, the old pixel is drawn at the old place. In Go only the color is kept. It moves with the object, and `Skip` is called on each frame.
  - With `autoStart` the duration is counted from the creation of the shader, as for CPShimmerShader.
- There is no Scala test.

### CPBeatShader

- `new CPBeatShader(Some(snd), SMOOTH_NONE, 0.8f, 1000)` is `shaders.NewBeatShader(snd, shaders.BeatOptions{Smoothing: shaders.BeatSmoothNone, ThresholdGain: 0.8, ThresholdTail: time.Second})`. Without a sound `snd` is `nil`.
- The zero values of the options are the defaults, which are the same as in Scala. A gain of 0, which turns the threshold off, can't be set. Use a very small one.
- As in Scala, the level of the sound is the average of the samples in 10 ms, scaled so that the lowest one is 0 and the highest one is 1. Samples can be negative, so silence is usually about 0.5, and mostly low tones change the level. The Scala docs say that it is the amplitude.
- As in Scala, the shader measures the time since `Start` and doesn't use the position of the sound.
- Bugs in Scala that are fixed here:
  - The threshold is calculated from the last frames of the game instead of the last 10 ms parts of the sound. At 30 FPS the default of 2 seconds is really more than 6. This may change the look a little.
  - The number of samples in 10 ms is rounded down, so at 44100 Hz the effect is 0.2% too slow, so it is 0.4 seconds late after 3 minutes.
  - The last part of the sound is usually shorter than 10 ms, and is calculated with old samples of the part before it. The result can be much too large, and then all other levels are too close together.
  - A silent sound throws an exception.
  - If the object is invisible, the shader changes the objects behind it.
- There is no Scala test.

### CPBorderShader

- `new CPBorderShader(true, 5, true, -.03f, true)` is `shaders.NewBorderShader(shaders.BorderOptions{EntireFrame: true, Width: 5, MixPerStep: -0.03, AutoStart: true})`.
- `compensateWidth` is true by default in Scala, so in Go it is the opposite option, `NarrowSides`.
- The Scala docs say that `colorMixPerStep` is in `[0,1]`, but the code allows `[-1,1]`. A negative value makes the border darker. Go has the same range.
- Bugs in Scala that are fixed here:
  - If the object is so small that the opposite sides of the border meet or overlap, pixels there are changed more than once, and are too dark or too light. In Go each pixel is changed once, by its distance from the closest edge.
  - If the object is partly outside of the canvas, `render` throws an exception.
- There is no Scala test.

### CPFlashlightShader

- `new CPFlashlightShader(6, autoStart = true, skip)` is `shaders.NewFlashlightShader(shaders.FlashlightOptions{Radius: 6, AutoStart: true, Skip: skip})`.
- The Scala shader imports `BG_PX` from the Pong game, and only changes pixels with its character, a dot. In Go it changes all pixels, and `Skip` can leave some out. When porting `CPPongPlayScene`, pass a `Skip` that returns `true` if the character is not the one of the background, to get the same look.
- As in Scala, the light is also drawn if the object is outside the camera frame, and colors get at most 20% lighter.
- The constructor panics if the radius is not positive. In Scala a radius of 0 throws later, in `render`, and a negative one does nothing.
- There is no Scala test.

### CPShaderExample

- The line `[CTRL+L] Open Log` is left out of the help text, because `CPGuiLog` is not ported.
- The light is a shader in the example, as in Scala, because it shows how to write one. `FlashlightShader` is similar, but its light is weaker.
- Ctrl-C also exits, see CPCanvasExample.

### CPColorPalette

- It is a package, `palette`, and each game that needs it has its own copy in its folder, because `games/` has only games. `CS` is `Colors()`, which returns a new slice.
- There is no Scala test.

### New looks of Snake, Pong, Bird and Macarena

- On 2027-01-01 the user decided that these games should look as good as the large ones. Rules, keys, speeds, collisions and the size of the fields are still the ones of Scala. Everything that is only there to be looked at is new, and has no Scala file: `colors.go`, `look.go`, `dialog.go` and the drawing in `garden.go`, `demo.go`, `court.go`, `world.go` and `art.go`.
- The title screens are drawn by code, with a demo that plays by itself. `snake_logo.xp`, `pong_logo.xp` and `bird_logo.xp` are deleted, because nothing uses them.
- The confetti, the falling stars, the sparkling windows and the shaders for the ball, the paddles and the eyes of the snake are replaced by particles, lights and waves.
- The dialog at the end of a round appears after the effects, up to 2 seconds later. In Snake and Pong, Space already works before.
- Bird has a best score, which is not saved, and medals. Both are only in the dialog.
- Macarena got the same kind of looks later on 2027-01-01. The five dances, their speed and the keys 1 to 5 are still the ones of Scala. The club in `club.go`, the letters in `title.go` and the equalizer in `music.go` are new. The text with the keys, Ctrl-A for the sound and the party when all five dance are new too.

### Prefabs without a Scala file

- `RGB`, `Hash`, `Noise`, `LightMap`, `LightShader`, `Waves`, `WaveShader` and `IrisShader` in `prefabs/shaders`, and `Particle` and `Effects` in `prefabs/particles`, come from the Go games, which all had copies of this code.
- Snake, Pong, Bird and Macarena use them, and connect them in `look.go`. GoDash, BomberGo and Yam Digger use them too, with their own light shaders.
- DeepGo uses `RGB`, `Gradient` and `LightMap`. Its particles stay in the game, because they start with a delay and the round sprite draws them. It also has its own `hash`, which decides how its textures look, and a wider light.
- SquallGo uses only `RGB`. Its particles turn and fall into the sea, and its light map skips what isn't lit.
- With white ambient light and no added lights, `LightShader` leaves the picture as it is. Bird depends on this, because its only lights are flashes.
- The shaders must not import `prefabs/particles`, because `Effects` uses `shaders`.

### CPSnakeGame, CPSnakeTitleScene, CPSnakePlayScene

- `audioOn` and the sounds are in the `audio` struct, which both scenes use. All sounds are loaded before the game starts. In Scala the play scene loads its sounds each time it is created.
- The snake and the first yam are created with the scene, whose size is fixed. In Scala this is done in the first `update`. The code that resets a scene on activation is left out, because there is a new play scene for each round.
- The game needs a terminal of at least 80x24. Scala has no minimum, and throws in a very small terminal.
- The line `[CTRL+L]  Log Console` is left out, because `CPGuiLog` is not ported. `FPD Overlay` is corrected to `FPS Overlay`.
- Ctrl-C also exits, see CPCanvasExample.
- Bugs in Scala that are fixed here:
  - After the 100th yam the player sees `YOU LOST` and hears the sound for it. In Go it is `YOU WON` with its own sound.
  - All bubbles have the same ID, so the game throws if the snake eats two yams within a second. In Go a yelp is not a scene object.
  - Each press of Space at the end starts the fade-out again, so it never ends while the key is held down. In Go only the first one counts.
- As in Scala, a yam can appear on the snake, and two quick turns can make the snake bite itself.
- There is no Scala test.

### CPPongGame, CPPongTitleScene, CPPongPlayScene, CPPongBallBoostShader, CPPongPaddleShader

- `audioOn` and the sounds are in the `audio` struct, which both scenes use, as in the snake game.
- The state is in `playScene`, `paddle` and `ball`. Both paddles have the same type, with a different `move` function. As in Scala there is only one play scene, and it starts over in `OnActivate`.
- The game needs a terminal of at least 80x24. Scala has no minimum.
- As in Scala, the ball and the computer are a little slower on Windows. This was not tested.
- The line `[CTRL+L]  Log Console` is left out, because `CPGuiLog` is not ported.
- Ctrl-C also exits, see CPCanvasExample.
- Bugs in Scala that are fixed here:
  - A ball that is still outside the top or bottom on the frame after a bounce turns around again, so it can get stuck at the wall. This can happen after a paddle hits the ball in a corner. In Go it bounces only if it moves outward.
  - Each press of Enter on the title screen starts the slide-out again, so it never ends while the key is held down. In Go only the first one counts.
  - The position of the computer's score is calculated with the height of the image instead of its width.
  - Turning the sound off doesn't stop the sounds for a boost and a missed ball.
- There is no Scala test.

### CPStaticImageSprite

- Not ported, because `ImageSprite` does the same. `CPStaticImageSprite(x, y, z, img)` is `NewImageSprite(img, SpriteOptions{X: x, Y: y, Z: z})`.

### CPLabelSprite

- `new CPLabelSprite(x, y, z, text, fg)` is `NewLabelSprite(text, fg, LabelOptions{}, SpriteOptions{X: x, Y: y, Z: z})`. With a background color it is `NewLabelSpriteBg(text, fg, bg, ...)`. `font` and `skin` are in `LabelOptions`.
- Bug in Scala that is fixed here: the constructor with an ID, a text and two colors ignores the background color.
- There is no Scala test.

### CPSingletonSprite

- `new CPSingletonSprite(fun = f)` is `NewSingletonSprite(f, SingletonOptions{})`. `isMon` is `InMonitor`, and `CPSingletonScope.GAME` is `SingletonGame`, and so on.
- Bug in Scala that is fixed here: with `isMon` and the scope `OBJECT` the function is never called, because `update` marks the sprite as used before `monitor` is called.
- There is no Scala test.

### CPSpacerSprite

- `CPSpacerSprite(w, h)` is `NewSpacerSprite(MustDim(w, h), SpriteOptions{})`. `setSize` is `SetDim(MustDim(w, h))`.
- There is no Scala test.

### CPTitlePanelSprite

- It is `NewTitlePanelSprite(dim, TitlePanelOptions{Bg: bg, Border: border, Title: title, BorderSkin: skin}, SpriteOptions{...})`. The border characters and colors are in a `Border`, see `NewBorder`.
- The skin gets the pixel first, then the coordinates, as in the other functions of the engine. It is not called for the title.
- There is no Scala test.

### CPTileMapper

- `CPTileMapper.layout(x, y, map, tileDim, mapping)` is `LayoutTiles(x, y, tileMap, tileDim, tile)`.
- There is no Scala test.

### CPListBoxSprite

- `CPListBoxElement` and `CPListBoxModel` are the generic interfaces `ListBoxElement[T]` and `ListBoxModel[T]`. `getSelectedValue` is the function `SelectedValue(m)`.
- `NewListBoxSprite(model, dim, ListBoxOptions[T]{OnKey: f, SelSkin: skin}, SpriteOptions{...})`. Both functions are optional. It panics if the width or height is 0.
- Bug in Scala that is fixed here: with a selection index of -1 the list starts at the element -1.
- There is no Scala test.

### CPTextInputSprite

- `NewTextInputSprite(visLen, maxBuf, onSkin, offSkin, TextInputOptions{...}, SpriteOptions{...})`. The initial text, `next`, `prev`, the keys and the key filter are in `TextInputOptions`.
- `getResult` is `Result()`, which returns the key, the text and whether it was submitted. `getCurrentText` is `Text()`. `clear(s)` is `SetInitText(s)` and `Clear()`. `Next()` and `Prev()` return "" if there is none.
- As in Scala, all text inputs get the keys while no object has the focus.
- Bug in Scala that is fixed here: if the buffer is full and the cursor is not at its end, typing makes the text longer than `maxBuf`.
- There is no Scala test.

### CPListBoxExample

- Ctrl-C also exits, see CPCanvasExample.
- Bugs in Scala that are fixed here: the example throws for an empty directory and for one that can't be read. In Go such a directory is not opened if it can't be read, and at the start this is an error.
- The test is for reading a directory. There is no Scala test.

### CPLayoutExample, CPFontsExample

- The FIGlet text is `GhostPlay` instead of `CosPlay`.
- Ctrl-C also exits, see CPCanvasExample.

### CPTextInputExample

- Ctrl-C exits. Scala has no key for it. The text inputs are embedded in a type that handles Ctrl-C, because other objects get no keys while a text input has the focus.

### CPDialogSupport, CPDialogExample

- The `onStart` arguments are left out, because the example doesn't use them.
- Ctrl-C also exits, see CPTextInputExample.
- Bug in Scala that is fixed here: `[ESC]` has no brackets in the dialog after a cancel.

### CPAnimationExample, CPCameraExample

- Ctrl-C also exits, but without the fade-out of Q.
- For the animation of the player while a key is held down see CPAnimationSprite.

### CPParticleExample

- The explosion is a `particles.ConfettiEmitter` with the same numbers. Scala has its own particle and emitter in the example, with the same code as the confetti.
- `[CTRL-L] Log` is left out of the help line, because `CPGuiLog` is not ported. This is also done in the image carousel and video examples.
- Ctrl-C also exits, see CPCanvasExample.

### CPSoundExample

- The music is in FLAC files instead of WAV files (110 MB in Scala, 65 MB here). The samples are the same. The files are still large, because they are embedded in the binary.
- Ctrl-C also exits, see CPCanvasExample.

### CPImageCarouselExample, CPImageFormatsExample, CPTileMapperExample

- `guitar.txt` is copied for the image formats example, because it uses other colors than `images.Guitar`.
- The tiles are added in reverse order, as in Scala, so that the alien is in front of the bricks.
- Ctrl-C also exits, see CPCanvasExample.

### CPVideoClip, CPVideoExample

- `CPVideoClip` is `tunnel`. The music is the same FLAC file as in the sound example.
- The test checks that there are 40 frames of the same size. There is no Scala test.
- Ctrl-C also exits, see CPCanvasExample.

### CPBirdGame, CPBirdTitleScene, CPBirdGameScene

- `audioOn` and the sounds are in the `audio` struct, which both scenes use, as in the snake game.
- `initDim` is left out, see CPGameInfo. The game needs a terminal of at least 120x40, as in Scala.
- The buildings are drawn in the render function of a `CanvasSprite`, and in Scala in `update`.
- The sounds of a crash end on another goroutine. It only sets a flag, and the dialog appears in the next `Update` of the bird.
- The private field `speed` is left out, because nothing reads it.
- The line `[CTRL+L]  Log Console` is left out of the dialog, because `CPGuiLog` is not ported. `FPD Overlay` is corrected to `FPS Overlay`.
- Ctrl-C also exits, see CPCanvasExample.
- Bug in Scala that is fixed here: if the sound is off, the dialog never appears after a crash, so the player can't restart. In Go it appears when the bird has fallen down.
- As in Scala, `pipeWidth` grows to 13 with the score, but pipes are always drawn with the same width. It only changes how far in front of the pipe the bird is put after a crash.
- There is no Scala test.

### CPMacarenaGame

- `initDim` is left out, see CPGameInfo. The scenes fill the terminal, which must be at least 100x23. In Scala they are always 100x23, and there is no minimum.
- The title no longer uses `CPBeatShader`. Its letters hop on the beat, and get brighter with the tones of the music. The dancers stand further apart, and have colors.
- Ctrl-A sets the volume to 0 and back, so that the lights stay in time with the music.
- The sound is loaded before the game starts.
- The exit code is 1 for all errors. In Scala it is 1 to 3, depending on the phase.
- Ctrl-C also exits, see CPCanvasExample.
- There is no Scala test.
