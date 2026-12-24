# Wesh Yani: Highlight and Translate (وش يعني؟)

Highlight text anywhere in Windows and its translation appears in a small box. Highlighted money is converted too. Translation runs on your own PC.

Build: Go 1.24+ and `./build.sh` (needs `windres` for the icon). Tests: `go test .`

The build also makes `Wesh-Yani-CPU-test.exe`, for you only: it never uses the graphics card and shows how long each translation took, to feel what an office laptop feels. Do not publish it.

Before publishing, set `updateRepo` in `engine.go` to the GitHub `name/project`, so the app can find new versions. For each release, raise `version` in `settings_windows.go` and use the same number as the release tag.

© 2026 Mohammad Saeed Alshehri


## Build on Windows

Install Go from https://go.dev/dl/, open a Command Prompt in this folder and run:

    go build -ldflags "-H windowsgui -s -w" -o Wesh-Yani.exe .
