# GhostPlay

Port of CosPlay, the Scala 3 ASCII game engine in ../cosplay, to Go.

- ../cosplay is read-only. Never modify it.
- Scala source: ../cosplay/modules/cosplay/src/main/scala/org/cosplay
- Scala tests: ../cosplay/modules/cosplay/src/test/scala/org/cosplay
- Read the Scala file and its tests before porting. Match its behavior.
- This is an engine for games that are not written yet. Port the whole public API and all built-in assets of a file, also those without callers in the Scala code. "No callers" is never a reason to leave something out.
- Leave something out only if Go or the engine already has an equivalent, it is a Scala or JVM detail, it is private code that nothing needs, or the user decided it. Write the reason in MIGRATION.md.
- Before you write or change a game, read AGENTS.md. It explains how to use the engine and where the four large games solve which problem.
- Update MIGRATION.md after each file (Scala file -> Go file -> status). Create it if it is missing.

## Layout

- Repo root: the engine, one flat package named `ghostplay`
- internal/: term, ansi, audio, layout. Must not import the root package.
- prefabs/, examples/, games/: each example and game has its own folder with a main.go
- Assets go in or below the folder of the package that embeds them (`go:embed` can't read parent folders). Copy all assets of the engine and prefabs. An example or game has only its own assets.

## Go conventions

- Write idiomatic Go. Drop the CP prefix: `CPDim` -> `gp.Dim`.
- Always import the engine with the alias `gp`: `gp "github.com/nivanov/ghostplay"`. Use `gp.` in doc comments and sample code too.
- Overloads and default arguments -> separate functions or option structs.
- Operators -> named methods. Option -> (value, bool). Exceptions -> errors.
- Port the tests with each file.
- Start every Go file with the license header, then a blank line. Put the logo comment after the imports, or after the package line if there are none. Copy both from `dim.go` exactly, including the logo alignment.
- Ask before adding a dependency.
- Before finishing: `gofmt -l .`, `go vet ./...`, `go test ./...`
