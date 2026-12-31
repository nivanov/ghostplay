# How to package DeepGo

[`package.sh`](package.sh) builds DeepGo for macOS, Linux and Windows, for both Intel/AMD and ARM processors. It works like the script of Yam Digger. The [Yam Digger packaging guide](../../yamdigger/packaging/README.md) explains how to build a single executable, what players see on each system, and how to sign the macOS version. For DeepGo, replace `yamdigger` with `deepgo` in its commands.

Run this in the root of the repository. You need Go and `zip`:

```sh
./games/deepgo/packaging/package.sh 1.0.0
```

The version is used only in the file names. The archives are in `dist/`, about 10 MB each:

```
dist/deepgo-1.0.0-macos-arm64.tar.gz
dist/deepgo-1.0.0-macos-amd64.tar.gz
dist/deepgo-1.0.0-linux-amd64.tar.gz
dist/deepgo-1.0.0-linux-arm64.tar.gz
dist/deepgo-1.0.0-windows-amd64.zip
dist/deepgo-1.0.0-windows-arm64.zip
```

In each archive there is a folder with:

- the executable, with all rounds, sounds and music inside
- [`PLAY.txt`](PLAY.txt), which tells the player how to start the game, and the keys
- `licenses/`, with the licenses of Go, GhostPlay and the libraries they use

## Before you publish

Unpack the archive for your system in a folder outside the repository, and start the game as `PLAY.txt` says. The terminal must be at least 80x24.
