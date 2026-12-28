# GhostPlay

Port of CosPlay, the Scala 3 ASCII game engine in ../cosplay, to Go.

- ../cosplay is read-only. Never modify it.
- Scala source: ../cosplay/modules/cosplay/src/main/scala/org/cosplay
- Scala tests: ../cosplay/modules/cosplay/src/test/scala/org/cosplay
- Read the Scala file and its tests before porting. Match its behavior.
- Update MIGRATION.md after each file (Scala file -> Go file -> status). Create it if it is missing.

## Layout

- Repo root: the engine, one flat package named `ghostplay`
- internal/: term, ansi, audio, layout. Must not import the root package.
- prefabs/, examples/, games/: each example and game has its own folder with a main.go
- Assets go in or below the folder of the package that embeds them (`go:embed` can't read parent folders). Copy only the assets in use.

## Go conventions

- Write idiomatic Go. Drop the CP prefix: `CPDim` -> `ghostplay.Dim`.
- Overloads and default arguments -> separate functions or option structs.
- Operators -> named methods. Option -> (value, bool). Exceptions -> errors.
- Port the tests with each file.
- Start every Go file with the license header, then a blank line. Put the logo comment after the imports, or after the package line if there are none. Copy both from `dim.go` exactly, including the logo alignment.
- Ask before adding a dependency.
- Before finishing: `gofmt -l .`, `go vet ./...`, `go test ./...`
