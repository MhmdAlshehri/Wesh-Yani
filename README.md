# Wesh Yani: Highlight and Translate (وش يعني؟)

Highlight text anywhere in Windows and its translation appears in a small box. Highlighted money is converted too. Translation runs on your own PC.

Build: Go 1.24+ and `./build.sh` (needs `windres` for the icon). Tests: `go test .`

The build also makes `Wesh-Yani-CPU-test.exe`, a test version: it never uses the graphics card and shows how long each translation took, to feel what an office laptop feels.

The app looks for new versions in this project's Releases (`updateRepo` in `engine.go`). For each release, raise `version` in `settings_windows.go` and use the same number as the release tag.

© 2026 Mohammad Saeed Alshehri


## Check build

`go build -tags diag ...` makes a build that writes what happens after each highlight to `Wesh-Yani-log.txt` beside the program, never the text itself.

`go build -tags support ...` makes a build that shows the optional support button in Settings.

## Build on Windows

Install Go from https://go.dev/dl/, open a Command Prompt in this folder and run:

    go build -trimpath -ldflags "-H windowsgui -s -w" -o Wesh-Yani.exe .

## Microsoft Store package

Run **Store package** from the Actions tab with the values on the "Product identity" page in Partner Center. Raise `Version` in `store/AppxManifest.xml` for each release (the last number stays 0).
