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

// Package layout has the compiler for layout specifications. The language is described in the docs
// of LayoutSprite in the root package.
package layout

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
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

// Direction is where an object is in relation to another one.
type Direction string

const (
	Same   Direction = "same"
	Center Direction = "center"

	// Only for X.
	Before Direction = "before"
	Left   Direction = "left"
	Right  Direction = "right"
	After  Direction = "after"

	// Only for Y.
	Above  Direction = "above"
	Top    Direction = "top"
	Bottom Direction = "bottom"
	Below  Direction = "below"
)

var (
	xDirections = []Direction{Same, Before, Left, Center, Right, After}
	yDirections = []Direction{Same, Above, Top, Center, Bottom, Below}
)

// Relation is a position on one axis.
type Relation struct {
	Dir Direction
	Ref string // ID of the other object, or empty for the entire scene.
}

// Spec is the position of one object.
type Spec struct {
	ID         string
	OffX, OffY int
	X, Y       Relation
}

// Compile returns the positions in src. They are sorted so that each object comes after the ones that
// it refers to. It returns an error if src has a syntax error, if there are two positions for one
// object, or if objects refer to each other in a cycle.
func Compile(src string) ([]Spec, error) {
	p := parser{src: []rune(src), line: 1, col: 1}
	if err := p.next(); err != nil {
		return nil, err
	}
	var specs []Spec
	for p.tok.text != "" {
		tok := p.tok
		spec, err := p.decl()
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(specs, func(s Spec) bool { return s.ID == spec.ID }) {
			return nil, tok.errorf("duplicate ID %q", spec.ID)
		}
		specs = append(specs, spec)
	}
	return sortSpecs(specs)
}

func sortSpecs(specs []Spec) ([]Spec, error) {
	const visiting, done = 1, 2
	state := map[string]int{}
	sorted := make([]Spec, 0, len(specs))
	var visit func(id string) error
	visit = func(id string) error {
		i := slices.IndexFunc(specs, func(s Spec) bool { return s.ID == id })
		if i < 0 || state[id] == done { // An object without a position can be anywhere.
			return nil
		}
		if state[id] == visiting {
			return fmt.Errorf("the position of %q depends on itself", id)
		}
		state[id] = visiting
		for _, ref := range []string{specs[i].X.Ref, specs[i].Y.Ref} {
			if err := visit(ref); err != nil {
				return err
			}
		}
		state[id] = done
		sorted = append(sorted, specs[i])
		return nil
	}
	for _, s := range specs {
		if err := visit(s.ID); err != nil {
			return nil, err
		}
	}
	return sorted, nil
}

// token is a word, which is an ID, a keyword or a number, or a single other character. The text is
// empty at the end of the source.
type token struct {
	text      string
	line, col int
}

func (t token) errorf(format string, args ...any) error {
	return fmt.Errorf("%d:%d: %s", t.line, t.col, fmt.Sprintf(format, args...))
}

func (t token) String() string {
	if t.text == "" {
		return "the end"
	}
	return strconv.Quote(t.text)
}

func isWordChar(ch rune) bool {
	return unicode.IsLetter(ch) || unicode.IsDigit(ch) || strings.ContainsRune("-_$", ch)
}

func (t token) isWord() bool { return t.text != "" && isWordChar([]rune(t.text)[0]) }

type parser struct {
	src       []rune // The rest of the source.
	line, col int
	tok       token // The current token.
}

// skip removes the first n characters from the source.
func (p *parser) skip(n int) {
	for _, ch := range p.src[:n] {
		p.col++
		if ch == '\n' {
			p.line++
			p.col = 1
		}
	}
	p.src = p.src[n:]
}

func (p *parser) hasPrefix(s string) bool {
	return len(p.src) >= len(s) && string(p.src[:len(s)]) == s
}

// next reads the next token.
func (p *parser) next() error {
	for {
		p.tok = token{line: p.line, col: p.col}
		n := 0
		switch {
		case len(p.src) == 0:
			return nil
		case unicode.IsSpace(p.src[0]):
			n = 1
		case p.hasPrefix("//"):
			for n < len(p.src) && p.src[n] != '\n' {
				n++
			}
		case p.hasPrefix("/*"):
			n = 4
			for n <= len(p.src) && string(p.src[n-2:n]) != "*/" {
				n++
			}
			if n > len(p.src) {
				return p.tok.errorf("comment has no end")
			}
		default:
			for n < len(p.src) && isWordChar(p.src[n]) {
				n++
			}
			n = max(n, 1)
			p.tok.text = string(p.src[:n])
			p.skip(n)
			return nil
		}
		p.skip(n)
	}
}

// expect checks that the next tokens are the given ones, and reads the token after them.
func (p *parser) expect(texts ...string) error {
	for _, text := range texts {
		if p.tok.text != text {
			return p.tok.errorf("got %v, want %q", p.tok, text)
		}
		if err := p.next(); err != nil {
			return err
		}
	}
	return nil
}

// decl parses a position, such as "a = off: [1, 0], x: left(b);".
func (p *parser) decl() (Spec, error) {
	spec := Spec{ID: p.tok.text, X: Relation{Dir: Left}, Y: Relation{Dir: Top}}
	if !p.tok.isWord() {
		return spec, p.tok.errorf("got %v, want an ID", p.tok)
	}
	err := p.next()
	for sep := "="; err == nil; sep = "," {
		if err = p.expect(sep); err == nil {
			err = p.item(&spec)
		}
		if err == nil && p.tok.text == ";" {
			return spec, p.next()
		}
		if err == nil && p.tok.text != "," {
			err = p.tok.errorf("got %v, want \",\" or \";\"", p.tok)
		}
	}
	return spec, err
}

func (p *parser) item(spec *Spec) error {
	tok := p.tok
	if err := p.next(); err != nil {
		return err
	}
	switch tok.text {
	case "off":
		return p.offset(spec)
	case "x":
		return p.relation(&spec.X, xDirections)
	case "y":
		return p.relation(&spec.Y, yDirections)
	}
	return tok.errorf("got %v, want \"off\", \"x\" or \"y\"", tok)
}

// offset parses the rest of an item with an offset, such as ": [1, 0]".
func (p *parser) offset(spec *Spec) error {
	if err := p.expect(":", "["); err != nil {
		return err
	}
	if err := p.number(&spec.OffX); err != nil {
		return err
	}
	if err := p.expect(","); err != nil {
		return err
	}
	if err := p.number(&spec.OffY); err != nil {
		return err
	}
	return p.expect("]")
}

func (p *parser) number(n *int) error {
	v, err := strconv.Atoi(p.tok.text)
	if err != nil {
		return p.tok.errorf("got %v, want a number", p.tok)
	}
	*n = v
	return p.next()
}

// relation parses the rest of an item for one axis, such as ": left(b)".
func (p *parser) relation(rel *Relation, dirs []Direction) error {
	if err := p.expect(":"); err != nil {
		return err
	}
	rel.Dir, rel.Ref = Direction(p.tok.text), ""
	if !slices.Contains(dirs, rel.Dir) {
		return p.tok.errorf("got %v, want one of %v", p.tok, dirs)
	}
	if err := p.next(); err != nil {
		return err
	}
	if err := p.expect("("); err != nil {
		return err
	}
	if p.tok.isWord() {
		rel.Ref = p.tok.text
		if err := p.next(); err != nil {
			return err
		}
	}
	return p.expect(")")
}
