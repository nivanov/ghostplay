#!/bin/sh
# Builds GoDash for macOS, Linux and Windows, and puts one archive per platform into dist/.
#
#   ./games/godash/packaging/package.sh 1.0.0
#
# README.md in this folder has the details.
set -eu

game=godash
package=./games/godash
version=${1:-dev}
targets="darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64 windows/arm64"

cd "$(dirname "$0")/../../.." # The root of the repository.
play=$package/packaging/PLAY.txt

export CGO_ENABLED=0      # No C compiler is needed.
export COPYFILE_DISABLE=1 # Keeps the "._" files of macOS out of the archives.

mkdir -p dist
for target in $targets; do
	export GOOS="${target%/*}" GOARCH="${target#*/}"
	case $GOOS in
	darwin) platform=macos-$GOARCH exe=$game ;;
	windows) platform=windows-$GOARCH exe=$game.exe ;;
	*) platform=$GOOS-$GOARCH exe=$game ;;
	esac
	name=$game-$version-$platform
	rm -rf "dist/$name" "dist/$name.zip" "dist/$name.tar.gz"
	mkdir -p "dist/$name/licenses"

	# -s and -w leave out the debug information, -trimpath the folder names of this computer.
	go build -trimpath -ldflags="-s -w" -o "dist/$name/$exe" "$package"

	cp "$play" "dist/$name/"

	# The licenses of the Go standard library and of all modules in the program.
	cp "$(go env GOROOT)/LICENSE" "dist/$name/licenses/go.txt"
	go list -deps -f '{{with .Module}}{{.Path}} {{.Dir}}{{end}}' "$package" | sort -u |
		while read -r module dir; do
			cat "$dir"/*LICENSE* >"dist/$name/licenses/$(echo "$module" | tr / -).txt"
		done

	# The caves in the program are from GDash. Its license is the text block in CREDITS.md.
	sed -n '/^```text$/,/^```$/{/^```/!p;}' "$package/caves/CREDITS.md" >"dist/$name/licenses/gdash.txt"
	grep -q '^Copyright' "dist/$name/licenses/gdash.txt"

	case $GOOS in
	windows) (cd dist && zip -qr "$name.zip" "$name") && archive=$name.zip ;;
	*) tar -czf "dist/$name.tar.gz" -C dist "$name" && archive=$name.tar.gz ;;
	esac
	rm -rf "dist/$name"
	echo "dist/$archive"
done
