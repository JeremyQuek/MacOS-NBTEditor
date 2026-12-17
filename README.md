# NBTEditor

A Mac app for browsing Minecraft Java saves and editing `.dat` files, similar to NBT Explorer for Windows. It's built with Go and [Wails](https://wails.io).

<p align="center"><img src="build/appicon.png" alt="NBTEditor icon" width="160"></p>

This README covers installing, building and releasing. It **only supports Apple Silicon Macs** (M1 or newer).

- [Installing a release](#installing-a-release)
- [Building from source](#building-from-source)
  - [1. Install the basics](#1-install-the-basics)
  - [2. Run the setup script](#2-run-the-setup-script)
  - [3. Run and build](#3-run-and-build)
- [Manual setup without the script](#manual-setup-without-the-script)
- [Testing](#testing)
- [Releasing](#releasing)
- [Project layout](#project-layout)
- [Troubleshooting](#troubleshooting)

---

## Installing a release

1. Download `NBTEditor-<version>-macos-arm64.zip` from the [Releases](../../releases) page.
2. Unzip it and drag `NBTEditor.app` into **Applications**.
3. Open it. The app isn't notarized by Apple, so macOS blocks it the first time. To allow it:

   1. Double-click the app. When macOS says it "could not verify" the app, click **Done**. Don't click **Move to Trash**.
   2. Open **System Settings → Privacy & Security**.
   3. Scroll down to the **Security** section. Next to *"NBTEditor" was blocked…*, click **Open Anyway**.
   4. Enter your password, then click **Open Anyway** again in the dialog.

   You only need to do this once. On macOS 14 and older, you can instead right-click the app and choose **Open**.

   If you'd rather use the terminal, this does the same thing:

   ```sh
   xattr -dr com.apple.quarantine /Applications/NBTEditor.app
   ```

NBTEditor keeps its settings and a backup of every file you save in `~/Library/Application Support/NBTEditor/`.

---

## Building from source

### Requirements

| | Requirement | Who installs it |
|---|---|---|
| Basic | macOS 11 or newer, Apple Silicon | — |
| Basic | Xcode Command Line Tools (**not** the full Xcode app) | You |
| Basic | [Homebrew](https://brew.sh) | You |
| Basic | Go 1.22 or newer | You |
| Project | Wails CLI v2.10.2 | Setup script (asks first) |
| Project | Go module packages | Setup script (asks first) |

You don't need Node.js or npm. The interface is plain HTML/JS in `frontend/src/` with no build step.

### 1. Install the basics

Skip any step you've already done. The setup script checks all of them.

**Xcode Command Line Tools.** These provide the C compiler Wails needs, plus `git`, `make` and `codesign`:

```sh
xcode-select --install
```

Click **Install** in the pop-up and wait for it to finish. It's about 1 GB.

**Homebrew:**

```sh
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
```

When it finishes, run the two **Next steps** commands it prints. They add `brew` to your PATH, usually like this:

```sh
echo 'eval "$(/opt/homebrew/bin/brew shellenv)"' >> ~/.zprofile
eval "$(/opt/homebrew/bin/brew shellenv)"
```

**Go:**

```sh
brew install go
go version   # should print go1.22 or newer
```

### 2. Run the setup script

```sh
git clone <this repo's URL> nbteditor
cd nbteditor
./scripts/setup.sh        # or: make setup
```

The script works in two parts:

1. **It checks the basics:** macOS version, Apple Silicon, Command Line Tools, Homebrew and Go. If one is missing, it stops, prints the command to install it, and asks you to re-run it.
2. **It asks before installing anything** (y/N, default **no**):
   - the Wails CLI (`v2.10.2`, installed into `~/go/bin`)
   - a line in `~/.zshrc` that adds `~/go/bin` to your PATH (asked only if it's missing)
   - the project's Go packages (`go mod download`)

Example run:

```
Checking basics…
  ✓ macOS 14.6 (Apple Silicon)
  ✓ Xcode Command Line Tools (/Library/Developer/CommandLineTools)
  ✓ Homebrew 4.4.0
  ✓ Go 1.25.3

Project dependencies…
  Wails CLI v2.10.2 not found. Install it? [y/N] y
  ✓ Wails v2.10.2
  /Users/you/go/bin is not on your PATH. Add it to /Users/you/.zshrc? [y/N] n
    → Add this to your shell profile yourself:  export PATH="/Users/you/go/bin:$PATH"
  Download the project's Go packages now? [y/N] y
  ✓ Go packages downloaded

All set. Next:  make dev
```

Use `./scripts/setup.sh -y` to answer yes to every question.

You can run it as often as you like. Anything already installed is skipped.

### 3. Run and build

| Command | What it does |
|---|---|
| `make` | Lists the commands |
| `make setup` | Runs `./scripts/setup.sh` |
| `make dev` | Runs the app in a window, reloading when you change the frontend or Go code |
| `make test` | Runs the Go tests |
| `make build` | Builds and signs `build/bin/NBTEditor.app` |
| `make dist` | Builds, then zips the app to `dist/NBTEditor-<version>-macos-arm64.zip` |
| `make icon` | Redraws the app icon from `tools/icongen` |
| `make clean` | Deletes `build/bin` and `dist` |

The Makefile calls Wails by its full path (`$(go env GOPATH)/bin/wails`), so `make` still works if `~/go/bin` isn't on your PATH.

To open the app you just built:

```sh
open build/bin/NBTEditor.app
```

**About signing.** `make build` signs the app *ad hoc* (`codesign --sign -`). This needs no Apple Developer account. It's what makes macOS show the **Open Anyway** option for a downloaded copy, instead of saying the app is "damaged". The build signs a clean copy in a temporary folder because `codesign` rejects the extended attributes macOS sometimes adds to files.

**About the version.** The version in the zip's file name comes from `git describe`, so tag a commit (for example `git tag v0.1.0`) to get a clean name. You can also set it yourself with `make dist VERSION=v0.1.0`. The version shown in the app's About window comes from `info.productVersion` in `wails.json`.

---

## Manual setup without the script

After installing the basics in [step 1](#1-install-the-basics):

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@v2.10.2
echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.zshrc && source ~/.zshrc
go mod download
wails doctor       # optional: Wails checks its own requirements
wails dev          # same as make dev
wails build -platform darwin/arm64   # same as make build, without signing
```

---

## Testing

```sh
make test
```

These tests use small generated files in `testdata/`. To also check that real saves read and write back **byte for byte**, point the round-trip test at any folder. It only reads the files:

```sh
NBT_ROUNDTRIP_DIR="$HOME/Library/Application Support/minecraft/saves" \
  go test ./internal/nbt -run TestRealFiles -v
```

To regenerate the files in `testdata/`, run `go test ./internal/nbt -run TestFixtures -update`.

---

## Releasing

Releases are built on GitHub's Apple Silicon machines (`macos-14`) by [`.github/workflows/release.yml`](.github/workflows/release.yml). To publish one:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The workflow then:

1. runs `./scripts/setup.sh -y`
2. runs `make test`
3. runs `make dist VERSION=v0.1.0`
4. creates a GitHub Release for the tag with the zip attached

Before tagging, bump `info.productVersion` in `wails.json` to match.

The app isn't signed with an Apple Developer ID or notarized. Users need the **Open Anyway** steps in [Installing a release](#installing-a-release).

---

## Project layout

```
├── main.go, app.go        # window, menu, and the functions the interface calls
├── wails.json             # app name, version, Wails settings
├── frontend/src/          # the interface: index.html, style.css, main.js
├── internal/
│   ├── nbt/               # read and write NBT tags (all 12 types, order kept)
│   ├── store/             # backup, safe save, changed-on-disk check
│   ├── saves/             # find worlds in vanilla/Prism/CurseForge/Modrinth folders
│   └── config/            # default and recent folders
├── build/
│   ├── appicon.png        # app icon (generated by tools/icongen)
│   └── darwin/Info.plist  # bundle ID, minimum macOS version
├── tools/icongen/         # draws the icon (separate Go module)
├── scripts/setup.sh       # first-time setup
├── testdata/              # generated NBT fixtures
└── .github/workflows/     # release build
```

---

## Troubleshooting

**`xcrun: error: invalid active developer path`.** The Command Line Tools are missing or broken after a macOS update. Run `xcode-select --install`.

**`wails: command not found`.** `~/go/bin` isn't on your PATH. Use `make dev` / `make build`, which don't need it, or add `export PATH="$HOME/go/bin:$PATH"` to `~/.zshrc`.

**`Wails CLI not found … Run: make setup`.** The Wails CLI isn't installed. Run `make setup` and answer **y** to the Wails question.

**`resource fork, Finder information, or similar detritus not allowed`.** You ran `codesign` on the app directly. Use `make build`, which signs a clean copy.

**`codesign --verify` on `build/bin/NBTEditor.app` says `Disallowed xattr com.apple.FinderInfo`.** The project is in a folder synced by iCloud Drive (for example Desktop or Documents), and iCloud added an attribute after the build. The app still runs on your Mac, and `make dist` leaves the attribute out of the zip. To avoid it entirely, keep the project in a folder iCloud doesn't sync.

**The setup script says Apple Silicon is required.** Intel Macs aren't supported.

**The app opens and then closes right away, or macOS says it's "damaged".** It's still quarantined. Run the `xattr` command in [Installing a release](#installing-a-release).
