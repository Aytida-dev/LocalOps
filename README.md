# LocalOps

A terminal app for practicing Linux troubleshooting. Each lab is a broken system in a Docker container on your own machine. You fix it in a real shell, submit it and get a pass or fail.

## Get started

You need Linux or WSL 2, and Docker with Linux containers. Check that `docker version` shows both a client and a server.

- Linux: install [Docker Engine](https://docs.docker.com/engine/install/).
- Windows: install [WSL 2](https://learn.microsoft.com/windows/wsl/install) with Ubuntu and [Docker Desktop with WSL integration](https://docs.docker.com/desktop/features/wsl/). Run everything below inside Ubuntu.

Create a `.env` file in this folder with the MongoDB connection string, then run `chmod 600 .env`. Git ignores it.

```sh
MONGODB_URI="mongodb+srv://USER:PASSWORD@CLUSTER.mongodb.net/"
```

Build with Go 1.27.5 or newer, then open the app.

```sh
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o localops ./cmd/localops
./localops
```

Keep the executable beside `labs/`, `runtime/` and `.env`. The first time you start a lab, the app offers to get the Docker image it needs. That step needs internet and happens once for local labs and once for catalog labs.

## Keys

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
| `r`, `q` | Refresh questions and activity, or quit |

At 78 columns or more you get a side-by-side preview. The minimum size is 48 columns by 14 rows. Over SSH, allocate a terminal with `ssh -t`.

## Play a lab

1. Select a lab and press `s`. A shell opens in `/tmp` inside the container.
2. Fix the problem. `task` repeats the goal, `hint` gives a clue and `check` tests your work without recording it.
3. Type `pause` to return to the app with the lab still running, then press `c` to submit.

**Typing `exit` or pressing Ctrl-D in the lab shell deletes the lab and your work without submitting it.** Use `pause` to keep it.

A pass saves the result and removes the lab. A fail keeps it running so you can press `s` and try again. Each profile can have one active lab. The clock starts when setup finishes and includes idle time. Labs expire after two hours, and quitting the app leaves a paused lab running until then.

## Profile and history

The app creates a profile from your Linux username. Attempts, passes, notes and bookmarks are stored in `$XDG_STATE_HOME/localops/personal.sqlite3`, or `~/.local/state/localops/personal.sqlite3` by default. Back that file up while the app is closed. To open another existing profile, run `LOCALOPS_USER=sam ./localops`.

## Questions

Numbered catalog questions live only in MongoDB, in `localops.questions`. The app reads them and never writes, so give learners a read-only database user. For MongoDB Atlas, add each machine's IP address to the project's access list. Without a connection the app uses its saved copy.

### Online and offline

The top right corner shows `Online` or `Offline`, and `o` switches between them.

- **Online:** the app loads the questions from MongoDB when it opens and when you press `r`. It re-reads a question when you start or submit it. Each full load also saves a copy to `questions.json`, next to your history file.
- **Offline:** the app uses that saved copy and doesn't contact MongoDB. The date of the copy appears next to the status in windows at least 90 columns wide.

The app opens from the saved copy and connects in the background. If the connection fails, it goes offline by itself, and `r` or `o` tries again. If you chose offline with `o`, it stays offline until you press `o` again or restart the app.

Before you rely on offline mode, open the app online once, then start one catalog lab and one local lab so that both Docker images are on your machine. Don't edit `questions.json`, because the next connection replaces it.

To add, change or remove a question, follow [Add a question to MongoDB](documentation/ADD_QUESTIONS.md). To fill a new database, restore a dump with `mongorestore`. Take regular dumps with `mongodump`, because the database holds the only current copy.

The questions are original cases set in a company, with teams such as payroll, HR, finance, legal and sales. Questions 8, 9, 26 and 29 use files that stand in for a container image, a cluster or a network. The others run the real programs.

### Random labs

Press `g` for a new lab with random names, numbers and data. The topics are permissions, symlinks, ports, logs, CSV and processes. With a category selected, you get a topic from that category. It works without MongoDB.

Each random lab is saved in `labs/` as `TOPIC-NUMBER.json`, so your history and notes keep working. To remove one, close the app and delete its file. Git shows these files as new, so check `git status` before you commit.

### Local labs

Each JSON file in `labs/` is a lab that works without MongoDB. Its lowercase filename is the lab ID. Provide title, topic, task, hint, setup, check and a solutions array with one shell script per stage. Use POSIX shell and Alpine tools. Setup runs once in `/tmp` with `set -eu`. Check must return zero only when the lab is solved and must be safe to repeat.

## What runs in Docker

Every lab runs as an unprivileged user with no network, a read-only root, no added capabilities, half a CPU and 64 processes. No host folder or Docker socket is mounted. Local labs use Alpine with 128 MiB of memory and a 32 MiB workspace. Catalog labs use the image in `runtime/Dockerfile` with 384 MiB and 160 MiB. Only run questions you trust.

If the image build has no network, run `docker build --network=host -t localops-lab:1 runtime` yourself. For a machine without internet, copy `alpine:3.22` and `localops-lab:1` over with `docker image save` and `docker image load`.

## Test

```sh
go test ./...
go vet ./...
LOCALOPS_TEST_DOCKER=1 go test -count=1 ./...
LOCALOPS_TEST_MONGO=1 LOCALOPS_TEST_DOCKER=1 go test -count=1 ./internal/catalog
```

The first command needs neither Docker nor MongoDB. The third checks every lab in `labs/` before and after its reference fix. The last does the same for every question in MongoDB and changes nothing. Tests never touch your saved progress. `bash test-install.sh` builds the app and checks the local labs in one step.

## Project layout

`cmd/localops` opens the interface in `internal/tui`, which is a front end over `internal/core`. A new front end, such as a desktop app, should call `core` too.

| Package | Responsibility |
| --- | --- |
| `internal/tui` | Bubble Tea terminal interface |
| `internal/core` | Lab list, online and offline mode, search, random labs, progress, the one-task rule and graded submissions |
| `internal/catalog` | Questions stored in MongoDB and their saved copy |
| `internal/docker` | Local engine access, lab containers and checkers |
| `internal/lab` | Shared exercise data, script preparation, categories and local files |
| `internal/personal` | SQLite schema, profiles, timed submissions, notes and bookmarks |
| `internal/generator` | Templates for random labs |

`core` and the packages it uses never print, read the terminal or open a shell. They return data and errors, and `core.Task.Shell` returns the command that a front end runs in its own terminal. A test in `internal/core` enforces this.
