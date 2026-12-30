# LocalOps

A terminal app and a desktop app for practicing Linux troubleshooting. Each lab is a broken system in a Docker container on your own machine. You fix it in a real shell, submit it and get a pass or fail.

## Install and run

These steps are for the terminal app. For the window with buttons, follow steps 1 and 2, then [Desktop app](#desktop-app).

LocalOps runs on Linux, Windows and Mac. It is tested on Linux. On Windows and Mac the desktop app opens and loads the questions, but nobody has played a lab there yet.

### 1. Install the tools

You need [Git](https://git-scm.com/downloads), [Go 1.27.5 or newer](https://go.dev/dl/) and Docker with Linux containers.

| System | Docker |
| --- | --- |
| Linux | [Docker Engine](https://docs.docker.com/engine/install/). To use it without `sudo`, run `sudo usermod -aG docker $USER`, then log out and back in. This gives your user root-level control of the machine through Docker |
| Windows | [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/), set to Linux containers |
| Mac | [Docker Desktop](https://docs.docker.com/desktop/setup/install/mac-install/) |

Start Docker, then check that this shows both a client and a server:

```sh
docker version
```

### 2. Get the code

```sh
git clone https://github.com/Aytida-dev/LocalOps.git
cd LocalOps
```

### 3. Build and open the TUI

Linux and Mac:

```sh
go build -o localops ./cmd/localops
./localops
```

Windows, in Windows Terminal with PowerShell:

```powershell
go build -o localops.exe ./cmd/localops
.\localops.exe
```

It needs no login or setup file. In this folder it uses `labs/` and `runtime/`. Anywhere else it uses the copies built into it.

### 4. Start your first lab

Select a lab and press `s`. The first time, the app offers to get the Docker image it needs. That step needs internet and happens once for local labs and once for numbered labs. See [Play a lab](#play-a-lab) for what to do next.

### Update

```sh
git pull
```

Then build again as in step 3. Your history, notes and bookmarks are stored outside this folder, so they stay.

### If something goes wrong

| What you see | What to do |
| --- | --- |
| The status says `Offline` and there are no numbered labs | Check your internet connection, then press `o` |
| Docker can't be reached | Start Docker Desktop, or run `sudo systemctl start docker` on Linux |
| `permission denied` from Docker on Linux | Add your user to the `docker` group as in step 1, then log in again |
| Docker is set to Windows containers | Choose "Switch to Linux containers" in the Docker Desktop menu |
| The image build has no network | Run `docker build --network=host -t localops-lab:1 runtime` |

## Desktop app

The desktop app has the same labs, history and profiles as the terminal app, with a terminal built in. You can keep both open: a lab started in one shows up in the other. On a Mac it needs macOS 13 or newer.

Finish steps 1 and 2 above, then build it.

Linux needs a C compiler and the GTK 3 and WebKitGTK 4.1 packages. On Ubuntu or Debian:

```sh
sudo apt install build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev
go build -tags desktop,production,webkit2_41 -o localops-app ./cmd/localops-app
./localops-app
```

To get the icon and open LocalOps from your app menu, run this once. `./packaging/linux.sh remove` undoes it.

```sh
./packaging/linux.sh
```

Windows 10 and 11 already have what it needs. In PowerShell:

```powershell
go build -tags desktop,production -ldflags "-H windowsgui" -o localops-app.exe ./cmd/localops-app
.\localops-app.exe
```

Mac needs Apple's command line tools:

```sh
xcode-select --install
./packaging/mac.sh
open LocalOps.app
```

You can move `LocalOps.app` to your Applications folder.

- **Top row:** search, a random lab, the connection, light or dark, and your profile. The connection is green when online, amber while connecting and red when offline. Click it to switch.
- **Moving around:** the round button at the top left goes back one page, and so does `Esc`. Swipe up from the line at the bottom, or click it, to go home. `/` opens search.
- **Finding labs:** a category with more than six labs has filters for labs you haven’t passed and for difficulty. Long lists load more as you scroll.
- **Progress flower:** one petal per numbered lab. Above 30 labs, each petal stands for a few of them and fills up as you pass them. Click a petal to open its next lab.
- **Terminal:** copy with `Ctrl+Shift+C` and paste with `Ctrl+Shift+V`. Typing `exit` ends only that terminal. Your lab keeps running until you pass it, close it or reach the two-hour limit.
- **Profiles:** switch or add one from the top right. Each has its own progress, notes and running lab. Both apps open with the last profile you chose here.

## Keys

These are for the terminal app.

| Keys | Action |
| --- | --- |
| `1` through `4`, `Tab`, `Shift+Tab` | Browse Labs, Bookmarks, History and Notes |
| `f`, `↑` `↓`, `Enter` | Choose a category or return to All categories |
| `/`, type, `Enter` | Filter the current tab by ID, name, topic or difficulty. In Notes you can search note text too |
| `↑` `↓`, `j` `k`, `PgUp` `PgDn` | Move through results or scroll the open question |
| `Enter`, `Esc` | Open details or go back. Esc in the list clears the search, then the category |
| `g` | Create a random lab in the current category |
| `s` | Start or resume the selected lab |
| `c` | Submit the active task and record the result |
| `d`, `y` | Close the active task and discard its files |
| `b` | Add or remove a bookmark |
| `n`, `Enter` | Write and save a note |
| `e`, `x` | Edit or delete the selected note on the Notes tab |
| `h`, `v` | Toggle the hint or reveal the reference solution |
| `o` | Switch between online and offline |
| `u` | Install the new version, when there is one |
| `r`, `q` | Refresh questions and activity, or quit |

At 78 columns or more you get a side-by-side preview. The minimum size is 48 columns by 14 rows. Over SSH, allocate a terminal with `ssh -t`.

## Play a lab

1. Select a lab and press `s`. A shell opens in `/tmp` inside the container.
2. Fix the problem. `task` repeats the goal, `hint` gives a clue and `check` tests your work without recording it.
3. Type `pause` to return to the app with the lab still running, then press `c` to submit.

**Typing `exit` or pressing Ctrl-D in the lab shell deletes the lab and your work without submitting it.** Use `pause` to keep it.

A pass saves the result and removes the lab. A fail keeps it running so you can press `s` and try again. Each profile can have one active lab. The clock starts when setup finishes and includes idle time. Labs expire after two hours, and quitting the app leaves a paused lab running until then.

## Profile and history

The app creates a profile from your system username. Attempts, passes, notes and bookmarks are stored in `$XDG_STATE_HOME/localops/personal.sqlite3`, or `.local/state/localops/personal.sqlite3` in your home folder by default. Back that file up while the app is closed. To open another existing profile, run `LOCALOPS_USER=sam ./localops`. In PowerShell, run `$env:LOCALOPS_USER="sam"` first.

## Questions

Numbered catalog questions live only in MongoDB, in `localops.questions`. The apps get them from the [question server](#question-server) and never connect to MongoDB themselves, so they contain no database login. Without a connection it uses its saved copy.

### Online and offline

The top right corner shows `Online`, `Offline` or that it is connecting, and `o` switches between them.

- **Online:** the app loads the questions when it opens and when you press `r`. It re-reads a question when you start or submit it. Each full load also saves a copy to `questions.json`, next to your history file.
- **Offline:** the app uses that saved copy and doesn't ask for new ones. The date of the copy appears next to the status in windows at least 90 columns wide.

The app opens from the saved copy and connects in the background. If the connection drops, it shows `Reconnecting` and tries up to three times while you keep working with the saved copy. If that fails it goes offline, and comes back by itself when it can. `r` or `o` tries right away. If you chose offline with `o`, it stays offline until you press `o` again or restart the app.

Before you rely on offline mode, open the app online once, then start one catalog lab and one local lab so that both Docker images are on your machine. Don't edit `questions.json`, because the next connection replaces it.

To add, change or remove a question, follow [Add a question to MongoDB](documentation/ADD_QUESTIONS.md). To fill a new database, restore a dump with `mongorestore`. Take regular dumps with `mongodump`, because the database holds the only current copy.

The questions are original cases set in a company, with teams such as payroll, HR, finance, legal and sales. Questions 8, 9, 26 and 29 use files that stand in for a container image, a cluster or a network. The others run the real programs.

### Question server

`server/` is one small function that reads `localops.questions` and returns the list as JSON. It runs at `https://localops-bk.vercel.app/api/questions` on Vercel's free plan, which is for non-commercial projects. Vercel keeps each answer for a minute, so MongoDB gets about one read a minute however many people use the app. An edit in MongoDB reaches the apps a few minutes later.

Anyone who has the address can read every question, including its check and solution. The app needs all of them, so don't put anything secret in a question.

After you change the code in `server/`, run `pnpm dlx vercel deploy --prod` in that folder. Editing questions needs no deploy. If you change the password of its database user, run `pnpm dlx vercel env rm MONGODB_URI production`, add the new one as below and deploy again. To set it up from scratch:

1. In Atlas, open **Database Access** and add a user for the server. Under **Specific Privileges** choose the role `read` on the database `localops`, and nothing else.
2. In Atlas, open **Network Access** and allow `0.0.0.0/0`, because Vercel has no fixed IP address. Every database user can then sign in from anywhere, so they all need long random passwords.
3. In a terminal, create the project, store the new user's connection string when it asks for a value, and publish:

```sh
cd server
pnpm dlx vercel login
pnpm dlx vercel link
pnpm dlx vercel env add MONGODB_URI production
pnpm dlx vercel deploy --prod
```

4. Open `https://YOUR-PROJECT.vercel.app/api/questions`. You should see the questions.
5. Put that address in `Server` in `internal/catalog/server.go` and build the app again.

Use only an address that you own. The app runs each question's setup script in a lab container, so whoever controls the address controls those scripts.

### Random labs

Press `g` for a new lab with random names, numbers and data. The topics are permissions, symlinks, ports, logs, CSV and processes. With a category selected, you get a topic from that category. It works offline.

Each random lab is saved in `labs/` as `TOPIC-NUMBER.json`, so your history and notes keep working. To remove one, close the app and delete its file. Git shows these files as new, so check `git status` before you commit.

### Local labs

Each JSON file in `labs/` is a lab that works offline. Its lowercase filename is the lab ID. Provide title, topic, task, hint, setup, check and a solutions array with one shell script per stage. Use POSIX shell and Alpine tools. Setup runs once in `/tmp` with `set -eu`. Check must return zero only when the lab is solved and must be safe to repeat.

## What runs in Docker

Every lab runs as an unprivileged user with no network, a read-only root, no added capabilities, half a CPU and 64 processes. No host folder or Docker socket is mounted. Local labs use Alpine with 128 MiB of memory and a 32 MiB workspace. Catalog labs use the image in `runtime/Dockerfile` with 384 MiB and 160 MiB. Only run questions you trust.

For a machine without internet, copy `alpine:3.22` and `localops-lab:1` over with `docker image save` and `docker image load`.

## Test

```sh
go test ./...
go vet ./...
LOCALOPS_TEST_DOCKER=1 go test -count=1 ./...
LOCALOPS_TEST_QUESTIONS=1 LOCALOPS_TEST_DOCKER=1 go test -count=1 ./internal/catalog
go -C server test ./...
```

The first command needs neither Docker nor the internet. The third checks every lab in `labs/` before and after its reference fix. The fourth does the same for every question on the question server and changes nothing. The last tests the server itself. Tests never touch your saved progress. `bash test-install.sh` builds the app and checks the local labs in one step.

## Packages

GitHub Actions builds the packages, with both apps in each:

| System | File |
| --- | --- |
| Debian, Ubuntu | `localops_VERSION_amd64.deb`, install with `sudo apt install ./FILE` |
| Arch | `localops-VERSION-1-x86_64.pkg.tar.zst`, install with `sudo pacman -U FILE` |
| Windows | `localops_VERSION_windows_amd64.zip`, or `arm64` for ARM |
| Mac | `localops_VERSION_mac.zip`. Move `LocalOps.app` to Applications. The terminal app is inside it: run `/Applications/LocalOps.app/Contents/MacOS/localops` |

### Updates

An installed copy asks the question server for the newest version when it goes online, and again every 24 hours. When there is one, the desktop app shows an **Update** button next to the greeting and the terminal app shows it in the top row. One click, or `u`, downloads it, installs it and opens LocalOps again. A lab that is running keeps running. Linux asks for your password. Copies built from source and copies in offline mode don't ask for updates.

If it can't install, for example because your user can't change the folder, the same button gives you the download, or an install command on Debian, Ubuntu and Arch.

Every release has a list of checksums, `SHA256SUMS`, signed with a private key. The app has the public key in `internal/update/release.pub` and installs only a file that is on a signed list, has the right checksum and is newer than itself. The private key is the `RELEASE_KEY` secret of the `release` environment on GitHub, so a run can only use it after an approval. **Keep a second copy of it somewhere safe.** Without it, installed copies refuse every later update, and people have to download the new version by hand.

The server's answer, `/api/latest`, comes from the newest published release on GitHub, so a draft is never offered. It can take five minutes to show up. If you rename a package, change `packages` in `server/api/latest.go` too.

An installed copy keeps its labs and history in `~/.local/state/localops` and gets the numbered labs from the [question server](#question-server).

The Windows and Mac files are not signed, so the first launch shows a warning. On Windows choose **More info**, then **Run anyway**. On Mac open **System Settings**, **Privacy & Security**, then **Open Anyway**.

Every push to `main` and every pull request runs the tests on Linux. To build all the packages without releasing them, open **Actions**, **Build**, **Run workflow**. You can pick one system there.

### Release a version

1. Raise the number in `VERSION` and push it to `main` with your other changes.
2. Send `main` to the `release` branch:

```sh
git push origin main:release
```

3. GitHub runs the tests, builds every package and then waits. Open the run under **Actions**. You can download the packages at the bottom of the page and try them first.
4. Press **Review deployments**, choose `release` and approve it. One approval is enough, from `Aytida-dev` or `somewhereMaDan`.

After the approval it signs the files, creates the tag and publishes the release. Installed copies offer it within about five minutes. Reject the run, or leave it, and nothing is published. A newer push to `release` replaces a run that is still waiting. Don't replace a file in a published release, because the app would refuse it.

`packaging/aur/PKGBUILD` is the recipe for the AUR. It downloads the `.deb` from the release, so it needs a public repository. For each release, change `pkgver`, run `updpkgsums` and `makepkg --printsrcinfo > .SRCINFO`, then push both files to the AUR.

## App icon

The pictures are in `packaging/icon`, and `internal/desktop/icon.png` is the one Linux windows use. The Windows icon is built into the two `.syso` files in `cmd/localops-app`, which Go adds to the `.exe` by itself. After changing the pictures, make them again:

```sh
cd packaging/windows
go run github.com/tc-hib/go-winres@v0.3.3 make --in winres.json --arch amd64,arm64 --out ../../cmd/localops-app/rsrc
```

## Project layout

`cmd/localops` opens the terminal interface in `internal/tui`, and `cmd/localops-app` opens the desktop app in `internal/desktop`. Both are front ends over `internal/core`, and both can be open at once: they share one history file, notice each other's changes and can't start, submit or close the same lab at the same time.

| Package | Responsibility |
| --- | --- |
| `internal/tui` | Bubble Tea terminal interface |
| `internal/desktop` | Desktop app window, the calls its page makes to `core`, and its terminal |
| `internal/core` | Lab list, online and offline mode, search, random labs, progress, the one-task rule and graded submissions |
| `internal/catalog` | Questions from the question server, and their saved copy |
| `internal/docker` | Local engine access, lab containers and checkers |
| `internal/lab` | Shared exercise data, script preparation, categories and local files |
| `internal/personal` | SQLite schema, profiles, timed submissions, notes and bookmarks |
| `internal/generator` | Templates for random labs |
| `internal/update` | Newest version, and how to install it on this system |
| `server` | Questions and the newest version, a separate Go module |

`core` and the packages it uses never print, read the terminal or open a shell. They return data and errors, and `core.Task.Shell` returns the command that a front end runs in its own terminal. A test in `internal/core` enforces this.

## Licence

LocalOps is free for personal use, study, schools, charities and government under the [PolyForm Noncommercial License 1.0.0](LICENSE). You can change it and share it on the same terms. You can't sell it or use it for business. For that, ask the authors first.

The same terms cover the questions that the question server sends. The fonts and the terminal library in `internal/desktop/assets/vendor` keep their own licences, which are in that folder.
