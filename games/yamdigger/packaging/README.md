# How to package a game

This folder shows how to turn a GhostPlay game into files that players can download and run. Yam Digger is the example, and the same steps work for your own game.

Players don't need Go or this repository. The maps and the sounds are inside the executable, because the game loads them with `go:embed` (see [`audio.go`](../audio.go) and [`level.go`](../level.go)).

You can build for macOS, Linux and Windows on any one of them. You need only Go, without a C compiler.

## Build one executable

Run these commands in the root of the repository.

For the computer you are on:

```sh
go build -o yamdigger ./games/yamdigger
./yamdigger
```

For another system, set `GOOS` and `GOARCH`. This is a Windows executable, built on macOS or Linux:

```sh
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o yamdigger.exe ./games/yamdigger
```

The same in PowerShell on Windows, for a Mac:

```powershell
$env:CGO_ENABLED="0"; $env:GOOS="darwin"; $env:GOARCH="arm64"
go build -o yamdigger ./games/yamdigger
Remove-Item Env:CGO_ENABLED, Env:GOOS, Env:GOARCH
```

| Players with | `GOOS` | `GOARCH` |
| --- | --- | --- |
| Mac with Apple silicon (M1 or newer) | `darwin` | `arm64` |
| Mac with an Intel processor | `darwin` | `amd64` |
| Linux on a PC | `linux` | `amd64` |
| Linux on ARM, such as a 64-bit Raspberry Pi | `linux` | `arm64` |
| Windows on a PC | `windows` | `amd64` |
| Windows on ARM | `windows` | `arm64` |

## Build everything

[`package.sh`](package.sh) builds all six and packs them. It runs on macOS and Linux, and on Windows in WSL. It needs `zip`, which some Linux systems don't have by default.

```sh
./games/yamdigger/packaging/package.sh 1.0.0
```

The version is used only in the file names. The archives are in `dist/`, about 9 MB each:

```
dist/yamdigger-1.0.0-macos-arm64.tar.gz
dist/yamdigger-1.0.0-macos-amd64.tar.gz
dist/yamdigger-1.0.0-linux-amd64.tar.gz
dist/yamdigger-1.0.0-linux-arm64.tar.gz
dist/yamdigger-1.0.0-windows-amd64.zip
dist/yamdigger-1.0.0-windows-arm64.zip
```

In each archive there is a folder with:

- the executable
- [`PLAY.txt`](PLAY.txt), which tells the player how to start the game, and the keys
- `licenses/`, with the licenses of Go, GhostPlay and the libraries they use. Most of them require that you include their text when you give the program to others.

The macOS and Linux files are `.tar.gz` because it keeps the permission to run the file.

## Try it before you publish

Unpack the archive for your system in a folder outside the repository and start the game as `PLAY.txt` says. If a file isn't embedded, you will notice it here. Then do the same on the other systems, or ask a friend who has one.

To publish on GitHub, create a release and attach the archives. With the [GitHub CLI](https://cli.github.com):

```sh
gh release create v1.0.0 dist/yamdigger-1.0.0-* --title "Yam Digger 1.0.0"
```

## What players will see

**macOS** blocks downloaded programs that Apple hasn't checked. `PLAY.txt` has the command that allows the game. To avoid the warning, [sign and notarize](#sign-the-macos-version) it.

**Windows** may show "Windows protected your PC" for a program it doesn't know. The player chooses "More info" and then "Run anyway". Signing it with a code signing certificate shows your name as the publisher, but the warning can still appear until enough people have downloaded the game.

**Linux** has no such check. The game runs on distributions with glibc, such as Ubuntu, Debian, Fedora and Arch. It doesn't start on Alpine, which uses musl.

On all systems the game needs a terminal of at least 100x34. Many terminals open smaller than that, so a double click on the file often isn't enough: the game ends with "terminal is too small". That is why `PLAY.txt` asks the player to open a terminal first.

## Sign the macOS version

This is optional. You need a Mac with Xcode and a paid [Apple Developer](https://developer.apple.com/programs/) account with a "Developer ID Application" certificate.

Save your login once. The command asks for your Apple ID, an [app-specific password](https://support.apple.com/102654) and your team ID:

```sh
xcrun notarytool store-credentials notary
```

Then, for each of the two macOS archives, unpack it, sign the executable, send it to Apple and pack it again:

```sh
cd dist
name=yamdigger-1.0.0-macos-arm64
tar -xzf $name.tar.gz
codesign --force --options runtime --timestamp --sign "Developer ID Application" $name/yamdigger
ditto -c -k --keepParent $name notarize.zip
xcrun notarytool submit notarize.zip --keychain-profile notary --wait
COPYFILE_DISABLE=1 tar -czf $name.tar.gz $name
rm -r $name notarize.zip
```

The archive is ready if `notarytool` printed `status: Accepted`. In that case the `xattr` line in `PLAY.txt` isn't needed anymore.

## Use it for your own game

1. Copy this folder into the folder of your game.
2. In `package.sh`, change `game` and `package`. If your game isn't two folders below the root of the module, also change the number of `..` in the `cd` line.
3. Write your own `PLAY.txt`, and put a `LICENSE` file into the root of your module. The script stops if a module has none.
4. Add `/dist/` to `.gitignore`.
5. Load every file of the game with `go:embed`. A file that is opened by its path on disk is missing on the player's computer.
