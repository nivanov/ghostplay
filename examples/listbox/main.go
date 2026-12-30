/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *      https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

// Command listbox is a file chooser that shows the list box sprite. It starts in the current
// directory and needs a terminal of at least 100x40. Up and Down move the selection, Home and
// Ctrl-Down jump to the first and last file, Left and Right scroll long names, Space or Enter opens
// a directory and Q or Ctrl-C exits:
//
//	go run ./examples/listbox
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/scenes"
	"github.com/nivanov/ghostplay/prefabs/shaders"
)

/*
   ______________              ___________________
   __  ____/__  /________________  /___  __ \__  /_____ _____  __
   _  / __ __  __ \  __ \_  ___/  __/_  /_/ /_  /_  __ `/_  / / /
   / /_/ / _  / / / /_/ /(__  )/ /_ _  ____/_  / / /_/ /_  /_/ /
   \____/  /_/ /_/\____//____/ \__/ /_/     /_/  \__,_/ _\__, /
                                                        /____/

                    2D ASCII GAME ENGINE FOR GO
                     (C) 2027 Rowan Games, Inc.
                        All rights reserved.
*/

// Size of the list box.
const listW, listH = 40, 10

var (
	bg     = gp.ColorBlack
	fg     = gp.ColorGreen
	liteFg = fg.Lighter(0.5)

	bgPx   = gp.NewPixelBg(' ', gp.ColorGray2, gp.ColorBlack)
	markup = gp.NewMarkupBg(fg, bg,
		gp.MarkupElement{OpenTag: "<%", CloseTag: "%>", Skin: pixel(liteFg, bg)}, // Light.
		gp.MarkupElement{OpenTag: "<@", CloseTag: "@>", Skin: pixel(bg, liteFg)}, // Dark.
	)
)

func pixel(fg, bg gp.Color) func(rune) gp.Pixel {
	return func(ch rune) gp.Pixel { return gp.NewPixelBg(ch, fg, bg) }
}

// file is one row of the list.
type file struct {
	path string
	line []gp.Pixel
}

func (f file) Line() []gp.Pixel { return f.line }
func (f file) Value() string    { return f.path }

// fileModel is the list of the files of one directory.
type fileModel struct {
	files []file
	sel   int
}

func (m *fileModel) Size() int           { return len(m.files) }
func (m *fileModel) SelectionIndex() int { return m.sel }

func (m *fileModel) Element(i int) (gp.ListBoxElement[string], bool) {
	if i < 0 || i >= len(m.files) {
		return nil, false
	}
	return m.files[i], true
}

// selectIndex selects the file with the index i, or the closest one.
func (m *fileModel) selectIndex(i int) { m.sel = max(0, min(i, len(m.files)-1)) }

// scan reads the files of dir, without hidden ones. On an error the model is not changed.
func (m *fileModel) scan(dir string) error {
	entries, err := os.ReadDir(dir) // Sorted by name.
	if err != nil {
		return err
	}
	entries = slices.DeleteFunc(entries, func(e os.DirEntry) bool { return strings.HasPrefix(e.Name(), ".") })
	width := listW
	for _, e := range entries {
		width = max(width, len([]rune(e.Name())))
	}
	newFile := func(path, name string, isDir bool) file {
		line := gp.StyledStringBg(name, fg, bg)
		for len(line) < width {
			line = append(line, gp.NewPixelBg(' ', fg, bg))
		}
		if isDir {
			for i := range line {
				line[i] = line[i].WithDarkerFg(0.5)
			}
		}
		return file{path: path, line: line}
	}

	files := []file{newFile(dir, ".", false)}
	if parent := filepath.Dir(dir); parent != dir {
		files = append(files, newFile(parent, "..", false))
	}
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		files = append(files, newFile(path, e.Name(), isDir(path)))
	}
	m.files, m.sel = files, 0
	return nil
}

func isDir(path string) bool {
	info, err := os.Stat(path) // Follows symbolic links.
	return err == nil && info.IsDir()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "listbox:", err)
		os.Exit(1)
	}
}

func run() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	model := &fileModel{}
	if err := model.scan(dir); err != nil {
		return err
	}

	dim := gp.MustDim(100, 40)
	layout, err := gp.NewLayoutSprite("layout", `
		border = x: center(), y: center(); // Center layout.
		listbox = x: center(border), y: center(border); // Centered within 'panel'.
		label = x: same(border), y: below(border), off: [1, 1];
		path = x: after(label), y: same(label), off: [1, 0];
		btns1 = x: center(), y: below(path), off: [0, 3];
		btns2 = x: same(btns1), y: below(btns1);
	`, nil)
	if err != nil {
		return err
	}

	eng, err := gp.NewEngine(gp.NewGameInfo("ListBox Example - File Chooser"))
	if err != nil {
		return err
	}
	defer eng.Close()

	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    1500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	list := gp.NewListBoxSprite(model, gp.MustDim(listW, listH), gp.ListBoxOptions[string]{
		OnKey: func(ctx gp.SceneObjectContext, _ gp.ListBoxModel[string], key gp.KeyboardKey) {
			onKey(ctx, model, key)
		},
		SelSkin: func(_ int, px gp.Pixel) gp.Pixel { return px.WithFg(bg).WithBg(fg) },
	}, gp.SpriteOptions{ID: "listbox", Z: 1})

	// The bordered panel below the list box. Its border gets darker towards the bottom.
	border := gp.NewTitlePanelSprite(gp.MustDim(listW+2, listH+2), gp.TitlePanelOptions{
		Bg:     bg,
		Border: gp.NewBorder("-.|'-'|.", pixel(fg, bg)),
		Title: slices.Concat(
			gp.StyledString("< ", fg),
			gp.StyledString("File Selector", gp.ColorDarkOrange3),
			gp.StyledString(" >", fg),
		),
		BorderSkin: func(px gp.Pixel, _, y int) gp.Pixel {
			return px.WithDarkerFg(0.8 - float32(min(y, 6))/20)
		},
	}, gp.SpriteOptions{ID: "border", Z: -1})

	buttons := func(id, text string) gp.SceneObject {
		img := gp.ImageFromPixels(markup.Process(text))
		return gp.NewImageSprite(img, gp.SpriteOptions{ID: id})
	}
	label := func(id, text string, color gp.Color) *gp.LabelSprite {
		return gp.NewLabelSpriteBg(
			text, color, bg, gp.LabelOptions{}, gp.SpriteOptions{ID: id},
		)
	}

	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			Dim:       dim,
			BgPx:      bgPx,
			Colors:    []gp.Color{gp.ColorSteelBlue1, gp.ColorLime, gp.ColorOrange1},
			NextScene: "scene",
		}),
		gp.NewScene("scene", dim, bgPx,
			gp.NewOffScreenSprite("", []gp.Shader{fadeIn}), // Only for the shader.
			gp.NewKeySprite(
				gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC,
			),
			list,
			// Gives the keyboard focus to the list box.
			gp.NewSingletonSprite(
				func(ctx gp.SceneObjectContext) { ctx.AcquireFocus("listbox") },
				gp.SingletonOptions{Scope: gp.SingletonScene},
			),
			border,
			buttons("btns1", "<%[Up]%>/<%[Down]%>/<%[Left]%>/<%[Right]%>    Selection Move    "+
				"<%[Space]%>/<%[Enter]%> Select    <%[Q]%> Quit"),
			buttons("btns2", "<%[Home]%>/<%[Ctrl-Down]%>/<%[Ctrl-Up]%>"),
			label("label", "Path:", liteFg),
			&pathSprite{LabelSprite: label("path", "", fg), model: model},
			layout,
		),
	)
}

// onKey handles the keys of the list box. It has the keyboard focus, so it also handles the keys
// that exit.
func onKey(ctx gp.SceneObjectContext, m *fileModel, key gp.KeyboardKey) {
	switch key {
	// Ctrl-Up and Ctrl-Down don't work on macOS by default.
	case gp.KeyUp:
		m.selectIndex(m.sel - 1)
	case gp.KeyDown:
		m.selectIndex(m.sel + 1)
	case gp.KeyCtrlUp, gp.KeyHome:
		m.selectIndex(0)
	case gp.KeyCtrlDown:
		m.selectIndex(m.Size() - 1)
	case gp.KeySpace, gp.KeyEnter:
		if path, ok := gp.SelectedValue[string](m); ok && isDir(path) {
			// A directory that can't be read is not opened.
			_ = m.scan(path)
		}
	case gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC:
		ctx.ExitGame()
	}
}

// pathSprite shows the path of the selected file.
type pathSprite struct {
	*gp.LabelSprite
	model *fileModel
}

// Update implements [gp.SceneObject].
func (s *pathSprite) Update(gp.SceneObjectContext) {
	if path, ok := gp.SelectedValue[string](s.model); ok && path != s.Text() {
		s.SetText(path)
	}
}
