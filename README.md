# Winterlight 2.0

An immersive procedural winter landscape for Linux terminals, written in Go using only the standard library. GPLv3.

## Build

Requires Go 1.21 or newer and a UTF-8 truecolor terminal.

```sh
go build -o winterlight main.go
./winterlight
```

The alternate screen fills the detected terminal and adapts to resizing. Ctrl+C restores the normal screen. Unicode upper half blocks encode two independently colored pixels per cell. No status bar is displayed.

## Presets

`polar`, `dawn`, `moon`, `whiteout`, `violet`.

```sh
./winterlight -preset violet -fps 10
./winterlight -preset dawn -fps 5 -speed 0.4 -snow 180
./winterlight -preset polar -seed 42
./winterlight -width 100 -height 30 -plain -frames 1 > winter.txt
```

## Options

Run `./winterlight -help` for all options. Width and height default to automatic detection (maximum 500 columns and 200 rows). Non-terminal output falls back to 100x30. Default frame rate is 8, snow count 350, speed 0.65, wind 0.6. Use `-frames` to limit execution. Plain mode defaults to one frame.

## Rendering

Four procedural mountain layers, layered aurora curtains, moonlight, twinkling stars, moving clouds, mist, forest silhouettes and depth-dependent snowfall. Seeded randomness controls the terrain and particle field. The renderer uses foreground and background RGB escape sequences with redundant color changes suppressed. Geometry is rebuilt on terminal resize. Frame rate is limited with a ticker; CPU and terminal throughput depend on canvas size.

Linux-specific terminal size detection uses TIOCGWINSZ. A truecolor terminal with a suitable monospace font is required for the intended appearance. No external dependencies.

## License

GNU General Public License version 3. See LICENSE.
