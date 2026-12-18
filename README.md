# NBTEditor

A Mac app for browsing Minecraft Java saves and editing `.dat` files, similar to NBT Explorer for Windows. It's built with Go and [Wails](https://wails.io).

<p align="center"><img src="build/appicon.png" alt="NBTEditor icon" width="160"></p>

<h3 align="center">Preview of App</h3>
<p align="center"><img src="assets/main_menu1.png" alt="NBTEditor main menu" width="600"></p>

This README covers installing, building and releasing. It **only supports Apple Silicon Macs** (M1 or newer).

- [Installing a release](#installing-a-release)
- [Building from source](#building-from-source)
  - [1. Check the system requirements (`precheck.sh`)](#1-check-the-system-requirements-prechecksh)
  - [2. Install the project dependencies (`setup.sh`)](#2-install-the-project-dependencies-setupsh)
  - [3. Run and build](#3-run-and-build)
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

<summary><h3>Option 1: Single Command</h3></summary>
<details>

Running this will clone the repo and build the entire app into your current directory

```sh
git clone https://github.com/JeremyQuek/MacOS-NBTEditor nbteditor && cd nbteditor && ./scripts/build-app.sh
```
If any dependency is marked ✗, the script stops before building anything. Install the missing items using the **suggested install command or the Install Guide** below, then run only the script again from the `nbteditor` folder (don't clone again):

```sh
./scripts/build-app.sh
```

</details>

<summary><h3>Option 2: Step by Step Guide</h3></summary>
<details>

Start by running the precheck:

```sh
git clone https://github.com/JeremyQuek/MacOS-NBTEditor nbteditor
cd nbteditor
./scripts/precheck.sh     # or: make precheck
```

`precheck.sh` checks the system-wide tools the build needs. It **doesn't install anything**. For each check it prints ✓, or ✗ with the command to install the missing item:

### 1. System requirements

- macOS 11 or newer, on Apple Silicon
- Xcode Command Line Tools (**not** the full Xcode app)
- [Homebrew](https://brew.sh)
- Go 1.22 or newer

**Example Output**
```
Checking system requirements…
  ✓ macOS 14.6 (Apple Silicon)
  ✓ Xcode Command Line Tools (/Library/Developer/CommandLineTools)
  ✗ Homebrew not found
    → Install it:  /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
  ✓ Go 1.25.3
```

Install the items marked ✗ using the guide below, then run ./scripts/precheck.sh again.

<summary><h3>System Installation Guide</h3></summary>
<details>
<br>

Install anything marked ✗ separately, using the steps below, then run the precheck again until everything passes. Skip any step you've already done.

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

**Go** (needs Homebrew first):

```sh
brew install go
go version   # should print go1.22 or newer
```

**macOS.** If your macOS is older than 11, update it from **System Settings → General → Software Update**. Intel Macs aren't supported.

</details>

### 2. Install the project dependencies (`setup.sh`)

Once the precheck passes, install what's specific to this project:

```sh
./scripts/setup.sh        # or: make setup
```

`setup.sh` runs the precheck again first, and stops if anything is missing. Then it asks before installing each item (y/N, default **no**):

| Item | What **y** does |
|---|---|
| Wails CLI v2.10.2 | `go install …/wails@v2.10.2`, into `~/go/bin` |
| `~/go/bin` on your PATH (asked only if it's missing) | Adds one line to `~/.zshrc` |
| Go module packages | `go mod download` |

You don't need Node.js or npm. The interface is plain HTML/JS in `frontend/src/` with no build step.

Example run:

```
✓ System requirements met (./scripts/precheck.sh)

Project dependencies…
  Wails CLI v2.10.2 not found. Install it? [y/N] y
  ✓ Wails v2.10.2
  /Users/you/go/bin is not on your PATH. Add it to /Users/you/.zshrc? [y/N] n
    → Add this to your shell profile yourself:  export PATH="/Users/you/go/bin:$PATH"
  Download the project's Go packages now? [y/N] y
  ✓ Go packages downloaded

All set. Next:  make dev
```

Use `./scripts/setup.sh -y` to answer yes to every question. You can run either script as often as you like; anything already installed is skipped.

### 3. Run and build

| Command | What it does |
|---|---|
| `make` | Lists the commands |
| `make precheck` | Runs `./scripts/precheck.sh` |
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

</details>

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

Releases are built on GitHub's Apple Silicon machines (`macos-latest`) by [`.github/workflows/release.yml`](.github/workflows/release.yml). To publish one:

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

**The precheck says Apple Silicon is required.** Intel Macs aren't supported.

**The app opens and then closes right away, or macOS says it's "damaged".** It's still quarantined. Run the `xattr` command in [Installing a release](#installing-a-release).
