# Mycomachia

**Chess of the Fungal Realms.** 3D chess with mushroom pieces, on a board in a fairy tale forest, by day or by night.

![Main menu](docs/screenshots/menu.jpg)

<p><img src="docs/screenshots/day.jpg" width="49%" alt="A game in the forest by day"> <img src="docs/screenshots/night.jpg" width="49%" alt="The same game at night"></p>

## It began as a test

Mycomachia started as a test for the [Blood](https://blood-lang.org/) programming language ([anomalyco/blood on GitHub](https://github.com/anomalyco/blood)). Blood is new, and we wanted to see how it handles real work: first a few small simulations, then 3D shapes, then a set of mushroom chess pieces. The pieces came out well enough that they got a board, rules, an opponent and a forest, and the test became a game.

This is an independent project. It is not made or endorsed by the makers of Blood.

## Play

Get it from the [Releases](https://github.com/kappa-yashi/mycomachia/releases) page. It is free and works without internet.

- **`Mycomachia.exe`** for Windows 10 and 11. The file is not signed, so Windows may warn the first time: **More info**, then **Run anyway**. It uses the WebView2 runtime, which Windows 11 and up to date Windows 10 already have.
- **`mycomachia_0.2.1_all.deb`** for Linux Mint 22, Ubuntu 24.04, Debian 12 and later. Open it with a double click, or `sudo apt install ./mycomachia_0.2.1_all.deb`.
- **`mycomachia-0.2.1-linux.tar.gz`** for Arch, Omarchy, Fedora and the rest. Unpack it and run `./install.sh`, which adds the game to your menu without root. It needs Python with GTK 3, WebKitGTK 4.1 and the GStreamer "good" plugins; if something is missing, `./mycomachia` prints the install command.
- **`Mycomachia.html`** for macOS and everything else. Open it with a double click in a browser with WebGL2.

What is in it:

- Play a friend on the same screen, or the computer. You choose how many moves it looks ahead: 2, 4, 6, 8 or 12
- The full rules: castling, en passant, promotion, stalemate, the fifty move rule, threefold repetition and too little material
- Undo, a move list, board turning, day and night
- Mouse, touch or keyboard: arrow keys choose a square, Enter moves. `F11` is full screen in the Windows and Linux versions, and Quit is in the main menu
- Your game is kept when you close it

## How it was made

**No model files.** Every piece is a formula. A cap, a stem, a gill or a crown is a signed distance field: a function that tells how far any point in space is from the surface. Blood code joins them, and a surface nets mesher, also in Blood, turns each one into a closed mesh while the game loads.

**Rules and opponent in Blood.** The move generator is checked against published position counts for five test positions, up to 674,624 positions each. The opponent is an alpha-beta search. A move counts for one side, so 2 is its move and your answer. In test games each step from 2 to 8 beat the one below it without a loss. At 12 it usually thinks for a few seconds, and it stops at 40 million positions, so on a crowded board it may not reach all 12.

**Blood runs in the browser.** All of it compiles to one WebAssembly file of 76 KB. Web workers grow the pieces and think about the next move, so the picture never waits.

**The picture is plain WebGL2**, with no engine and no libraries. The forest is a 360° panorama that also lights the scene: it gives the sun its direction, the pieces their reflections and the board its ground.

**The Windows version** is a small Go program that shows the same page in a window of its own. **The Linux version** does the same with a short Python script and WebKitGTK.

| Folder | What is in it |
|---|---|
| `blood/` | Shapes, pieces, mesher, chess rules, opponent and tests, in Blood |
| `web/` | The game page, pictures, music, fonts and the build script |
| `windows/` | The Windows window around it |
| `linux/` | The Linux window around it, and its packages |

## Build it yourself

The compiled `blood/kinoko.wasm` is included, so you need only Python 3 for the page:

```
python web/build.py
```

That writes `dist/Mycomachia.html`.

To compile and test the Blood code, install Blood (built with 0.0.27):

```
cd blood
blood test
blood build kinoko.root -o kinoko.wasm --emit cdylib --target wasm32-unknown-unknown
```

For the Windows program, install Go 1.26 or later, copy `dist/Mycomachia.html` into `windows/`, then:

```
cd windows
go mod tidy
go run ./res
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o Mycomachia.exe .
```

`go run ./res` writes the icon and version details, so run it before setting `GOOS`. On Windows, leave `GOOS` and `GOARCH` out.

For the Linux packages, on Debian, Ubuntu or Mint: `./linux/build.sh`

## Tested on

- The Windows program: played by hand
- The page in Chromium, opened from the disk with no internet, at desktop and phone sizes
- Both Linux packages on Ubuntu 24.04 with a virtual screen: a game, sound, full screen and the saved game
- Not tested yet: Linux on a real desktop, Wayland, Arch, Fedora, Firefox, Safari, real phones and macOS

## Privacy

The game sends nothing anywhere. Your game and settings stay on your computer: in the browser, or for the Windows version in `%LocalAppData%\kappa.yashi\Mycomachia`, for the Linux version in `~/.local/share/mycomachia`.

## Credits and licences

- **Design, artwork, logo and name:** kappa.yashi, all rights reserved. See [ARTWORK.md](ARTWORK.md)
- **Code:** [PolyForm Noncommercial 1.0.0](LICENSE.md). Free to use, change and share for anything that is not commercial
- **Music:** [Sirens in Darkness](https://opengameart.org/node/73985) by The Cynic Project (cynicmusic.com, pixelsphere.org) and [Forest Ambience](https://opengameart.org/content/forest-ambience) from OpenGameArt, both CC0. Volume adjusted
- **Fonts:** Alegreya and Alegreya SC by the Alegreya Project Authors, SIL Open Font License 1.1
- Everything else used in the game is listed in [THIRD-PARTY.md](THIRD-PARTY.md)

The software comes as is, without any warranty. More from kappa.yashi: [kappayashi.page](https://www.kappayashi.page/)
