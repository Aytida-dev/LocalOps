# LocalOps

A terminal-based Linux troubleshooting trainer with local learner profiles. The learner's machine provides all compute. No application server, account, or cloud API is needed.

Run `cat COMMANDS.txt` or `./localops commands` for the full command reference.

## Run the Go version

The executable is now `./localops`. Run it in this directory or use its absolute path. Keep the executable beside the labs, catalog, runtime and COMMANDS.txt files. The bundled executable targets Linux x86-64, including x86-64 WSL 2. If the ZIP extractor removed executable permissions, run `chmod +x localops`.

```sh
./localops --version
./localops list
./localops doctor
./localops db status
```


## Terminal interface

Run `./localops` from an interactive Linux or WSL 2 shell. The Bubble Tea interface runs entirely in the terminal and needs no display server or browser. On Windows, open a WSL distribution in Windows Terminal, use the Linux binary inside that distribution and check `docker version` there. See the Docker setup steps below for a new installation. Over SSH, allocate a terminal with `ssh -t`.

```sh
./localops tui
./localops tui noisy-telemetry
./localops --user sam tui backup
./localops tui --headless easy
```

Browsing reads the bundled catalog and local JSON labs, including generated labs. The profile data comes from SQLite. Both work offline. Starting a catalog lab and checking its result use the setup and grader in MongoDB. When the installed database is stopped, press `y` at the prompt to start it. It stays running until `./localops db stop`. Alpine labs such as `backup` only need Docker and the cached Alpine image.

| Keys | Action |
| --- | --- |
| `1` through `4`, `Tab`, `Shift+Tab` | Browse Labs, Bookmarks, History and Notes |
| `f`, `↑` `↓`, `Enter` | Choose a category or return to All categories |
| `/`, type, `Enter` | Filter the current tab by ID, name, topic or difficulty. In Notes you can search note text too |
| `↑` `↓`, `j` `k`, `PgUp` `PgDn` | Move through results or scroll the open question |
| `Enter`, `Esc` | Open details or go back. Esc in the list clears the filter |
| `s` | Start or resume the selected lab in the current terminal |
| `c` | Submit the active task and record the result |
| `b` | Add or remove a bookmark |
| `n`, `Enter` | Write and save a note |
| `e`, `x` | Edit or delete the selected note on the Notes tab |
| `h`, `v` | Toggle the hint or reveal the reference solution |
| `d`, `y` | Close the active task and discard its temporary files |
| `r`, `q` | Refresh activity or quit the interface |

**One active task per profile.** Select a question and press `s` to open the lab shell in the current terminal. Use `task`, `hint` and `check` for practice. Type `exit` to remove the container, clear the live status and start another lab. This discards temporary files without recording a submission.

- To keep your work for grading, type `pause` instead. The TUI shows **Task started** while the lab and timer keep running. Press `s` on that lab to resume it.
- Press `c` from any tab to submit. A failed check keeps the lab running. A pass saves your result and removes the lab. Press `3` to review your history.
- Press `d` then `y` to discard the active task without submitting. Quitting the TUI leaves the lab running until you close it or its two-hour lifetime expires. The standalone CLI commands `start` and `shell` still grade on exit.

At 78 columns or more you get a side-by-side preview. In smaller windows press `Enter` to read the selected question. The minimum size is 48 columns by 14 rows. For a plain-text result, use `./localops tui --headless 3`. With redirected input or output, `tui` automatically prints the filtered list and exits. A single match includes the task. The existing CLI commands remain available for automation.

## Browse by category

Press `f` to see your progress across the full library. Choose a category with the arrow keys and press `Enter`. The selection follows you across Labs, Bookmarks, History and Notes. Use `/` to search within that category. In the list, `Esc` clears the current search first, then clears the category. Press `Esc` while the menu is open to cancel a change.

```sh
./localops categories
./localops categories database
./localops tui --category "Linux Processes"
./localops tui --headless --category backend nginx
```

| Category | Examples |
| --- | --- |
| Linux Processes | Process management, file descriptors, namespaces |
| Databases | PostgreSQL, database connectivity |
| Backend | Nginx, HTTP, Gunicorn, Java |
| Networking | DNS, routing, listening ports |
| Containers & Kubernetes | Entrypoints, pod configuration, service selectors |
| Security | TLS certificates, SSH, HTTP hardening |
| Files & Storage | Permissions, links, archives, disk usage |
| Logs & Monitoring | Access logs, event ordering, error rates |
| Shell & Data | JSON, CSV, text encoding, shell arithmetic |

Categories come from each lab's topic. The same mapping works offline for bundled and generated labs. A mixed lab can appear in multiple categories. The full library counts each lab once. Pass totals count completed labs for your profile, regardless of how many attempts you made. Topics outside the mapping appear under Other. To extend the mapping, edit `internal/lab/categories.go` and rebuild.

## Profiles and personal data

Run `./localops user current` to see the selected profile and database path. LocalOps creates one profile using the current Linux username (`whoami`). In WSL this is the user in your Linux distribution. The first upgrade renames the original profile in place and preserves its data and container ownership. If a profile with that username already exists, both are kept separate and the username becomes the default if the original profile was selected. A different previously selected profile stays selected. No registration or separate SQLite installation is required.

```sh
./localops user list
./localops user add sam
./localops --user sam up backup
./localops --user sam shell backup
./localops --user sam history backup
./localops --user sam down backup
```

`user add` leaves the default unchanged. To set a new default for future commands, run `./localops user use sam`. To keep one terminal on a particular profile, run `export LOCALOPS_USER=sam` there. Use `unset LOCALOPS_USER` to follow the saved default again. A leading `--user NAME` takes precedence over both. A running interactive session stays with the profile that opened it.


### Submissions and timing

The clock starts when setup finishes. Each host `check` and each graded exit from `start` or `shell` saves a separate pass or fail, the submission time, and elapsed wall time since that session started. Idle and disconnected time count. Repeating `up` on an existing lab preserves its timer. A fresh lab starts a new session. The in-container `check` is for practice. Direct `docker exec` exits, `down`, timeouts and automated tests do not submit a grade.

```sh
./localops history
./localops history noisy-telemetry
./localops bookmark add 3
./localops bookmarks
./localops note add noisy-telemetry "Compare the two log files before stopping a process"
./localops notes 3
```

For bundled catalog labs, the slug and number refer to the same record. Use `./localops note edit ID "new text"` or `./localops note remove ID` with the number displayed after `#` in `notes`. Use `./localops bookmark remove 3` to clear the star. The `list` and `catalog` commands display `[x]` for a pass and `*` for a bookmark.

SQLite stores profiles, sessions, submissions, completions, notes and bookmarks in `$XDG_STATE_HOME/localops/personal.sqlite3`, falling back to `~/.local/state/localops/personal.sqlite3`. Profile and personal record commands work offline with Docker and MongoDB stopped. The CLI displays local time with its UTC offset. The database stores Unix timestamps and elapsed durations in milliseconds. It imports old empty completion files once, leaves the originals in place and skips creating historical submissions because the files contain no timing data. Back up the SQLite file after closing LocalOps sessions. Keep it separate from shared project archives.

## Go project layout

The CLI entry point and command dispatch live in `cmd/localops/`. The implementation is grouped by responsibility under `internal/`, with tests alongside the packages they exercise.

| Package | Responsibility |
| --- | --- |
| `internal/catalog` | Question files and MongoDB storage |
| `internal/docker` | Local engine access, lab sessions and grading |
| `internal/generator` | Exercise templates and reproducible variants |
| `internal/lab` | Shared exercise data, script preparation and local files |
| `internal/tui` | Bubble Tea terminal interface, search and interactive Docker sessions |
| `internal/personal` | SQLite schema, profiles, timed submissions, notes and bookmarks |

The directories `catalog/`, `labs/` and `runtime/` contain the exercise data and image definition. Keep them at the module root. Run `go run ./cmd/localops list` from that directory to try a source change without replacing your executable.

## Build and test

To rebuild, install Go 1.27.5 or a compatible newer Go toolchain. The first build downloads dependencies listed in go.mod and verified by go.sum. Use these commands inside the project folder.

```sh
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o localops ./cmd/localops
go test ./...
go vet ./...
LOCALOPS_TEST_DOCKER=1 go test -count=1 ./...
```

The optional Docker integration test uses cached Alpine and temporary progress storage. Use `./localops test` and `./localops db test` for the two complete lab suites. The CLI, generator, MongoDB client orchestration, Docker runner, online viewer and application tests are written in Go. Shell scripts remain the portable lab format. Server software like Python, Gunicorn and Java runs only inside the relevant Docker environments.


## MongoDB practice catalog


The existing installation has MongoDB and the lab image. After a Docker restart use `./localops db start`. On a fresh installation run `./localops db init` once while connected. It builds the Debian lab image from runtime/Dockerfile, creates the isolated database and inserts missing records. If Docker bridge networking is unavailable during the build, build the trusted runtime separately with `docker build --network=host -t localops-lab:1 runtime` and repeat init. Only the image build needs package network access. For offline transfer, export and load both localops-lab:1 and mongo:8.0, then initialize from the packaged files.

```sh
./localops db status
./localops catalog
./localops show 3
./localops up noisy-telemetry
docker exec -it localops-3 sh
```

Inside the shell use `task`, `hint`, `check` and `exit`. Back on the host run `./localops check 3` to record a pass, then `./localops down 3` to discard the temporary workspace. The first profile uses localops-ID even when launched by slug. For a one-shot exercise use `./localops start 3`. Bare `generate 3` and `generate noisy-telemetry` now open the stored exercise. For randomized practice use a topic such as `generate processes`.

### What runs

Each learner container runs as the unprivileged learner account with network mode none, loopback available, 384 MiB RAM, a 160 MiB temporary workspace, a read-only root and a two-hour timer. No Docker socket or host folder is mounted. Real services include PostgreSQL, DNS, Nginx, Gunicorn and Java. The following exercises have a narrower scope.

- 5 runs the service connection and PostgreSQL in one container.
- 10 tests a real entrypoint in the lab. 11 and 28 use Kubernetes manifest simulations without a cluster.
- 16 checks a real TLS certificate and key pair without an etcd daemon.
- 17 tests client configuration offline. 18 is a defensive Nginx hardening exercise.
- 22 and 31 analyze recorded events and routes. 29 is a single-session shell exercise.

### Editing the question bank

Each catalog directory contains question.json plus setup.sh, check.sh and solution.sh. These are lab scripts. Do not run them on the host. The shared Docker launcher in `internal/docker/runner.go` creates the container and feeds setup.sh into its shell. The in-lab checker receives a copy of check.sh at launch. The host check fetches check.sh again from MongoDB and runs it inside the active container. A zero exit code passes. Only host grading saves completion. Reference solutions are sent to disposable validation containers, never automatically applied to learner sessions.

Each MongoDB document contains the integer _id, unique slug, reference_title, reference_difficulty, local title, topic, question, mode, hint and the three complete script strings in setup, check and solution. Use `./localops db sync` after editing trusted source files. This overwrites matching documents, including direct database edits. Recreate affected labs after syncing to ensure the setup and check versions agree. `db init` only adds missing records. Run `./localops db test` to exercise both checkers before and after each reference fix. Results do not affect progress.

MongoDB 8 runs in localops-mongo bound to container loopback with no published ports. It uses localops-catalog-v1 at /data/db. Access is via docker exec. Anyone with access to this Docker engine can read and edit the library. Keep this configuration on a trusted single-user system. Use `./localops db stop` to stop the database while retaining the data. To inspect a question without spoilers run

```sh
docker exec localops-mongo mongosh --quiet --eval 'db.getSiblingDB("localops").questions.findOne({_id:3},{setup:0,check:0,solution:0})'
```

## Install once

Use Docker with Linux containers. The compiled LocalOps CLI has no host Python dependency.

- Linux users can install [Docker Engine](https://docs.docker.com/engine/install/). Confirm that your user can run `docker version` and see both client and server.
- Windows users can install [WSL 2](https://learn.microsoft.com/windows/wsl/install) with Ubuntu and [Docker Desktop with WSL integration](https://docs.docker.com/desktop/features/wsl/). Enable integration for Ubuntu under Settings → Resources → WSL Integration. Start Docker Desktop. Run the commands below inside Ubuntu, from the extracted LocalOps folder. Use the Linux binary and Linux Docker CLI. If you already run Docker Engine directly inside WSL, use that engine alone.

For a one-command test install, run `bash test-install.sh` in this folder. The Go launcher runs on the host and uses Docker for each lab. It downloads Alpine only if missing, checks each lab before and after a reference fix, and removes the test containers. The Alpine image stays cached for offline practice. No progress is awarded.

To download the base image separately, run the following command on a connected machine.

```sh
./localops prepare
```

For a disconnected installation, provision Docker and copy the built LocalOps directory. On a connected machine matching the destination CPU architecture, run prepare and then export the image.

```sh
docker image save -o alpine-3.22.tar alpine:3.22
```

Transfer the tar file and the LocalOps folder to the destination. In Linux or WSL import the file with `docker image load -i alpine-3.22.tar`. Skip prepare on that machine. The source archive does not include the image. Keep it in Docker's local cache or retain the tar file for restores.

## Practice offline

```sh
./localops doctor
./localops test
./localops list
./localops start backup
```

The test command creates disposable containers and checks both failing and passing states. It does not award progress. Use a real interactive terminal for start.

Inside the lab, work in /tmp. Use `task` to reread the goal, `hint` for a clue, and `check` to test your work. Type `exit` to submit the final state and destroy the container. Run start again for a fresh attempt. The other lab IDs are release, gateway, outage and workers.

Completed lab IDs appear with an x in the list. Progress is stored in the selected SQLite profile. There is no telemetry in the application. Files created inside a lab disappear when its container is removed. Each container expires after two hours even if the terminal disconnects.

## Generate original labs offline

The generator matches skill keywords in a short description and combines templates into one exercise. It needs no model, external API, sign-in or internet connection once the Docker image is cached. Arbitrary software installations, specific filenames and custom constraints in a prompt are outside the template system. Preview the actual objectives before saving.

```sh
./localops topics
./localops generate "permissions and logs" --seed 7 --preview
./localops generate "permissions and logs" --seed 7 --id on-call
./localops show on-call
./localops start on-call
```

Choose one or more topics from permissions, symlinks, ports, logs, CSV and processes. The port exercise uses configuration files. The process exercise runs a real suspended worker. Use a seed between 0 and 999999999 to repeat a variant. LocalOps picks a random seed by default and prints the new lab ID. Without --id it uses the topic or mixed followed by the seed. Existing IDs are preserved.

The generator creates a task, hint, setup, grader and reference fix for each stage. A disposable Docker session must fail before repair, reject incomplete stages and pass the complete solution. Only then does LocalOps save the JSON file under labs/. Raw prompt text is never executed. To see the reference commands later, run `./localops solution on-call`. The solution command only prints commands. Use them inside the lab if needed.

The generator shortcut `./localops generate report-totals` chooses CSV. For a suspended worker use `./localops generate processes`. Packaged IDs and slugs select the database lab by default. No remote questions, VM configurations or solutions are imported. To try generated labs immediately, use `./localops start resume-worker` or `./localops start night-shift`.

## Detached labs and solution checks

| Lab ID | Exercise | What the grader verifies |
| --- | --- | --- |
| resume-worker | Frozen worker | Original process is running and its counter advances |
| night-shift | Mixed incident | Configuration permissions and a log analysis result |
| workers | Double dispatch | Replay worker gone, replay count stable, original primary worker alive and advancing |
| backup | The stalled backup | Required permissions and the input and output data |
| gateway | The silent gateway | Correct upstream, preserved route, timeout and backend |
| outage | The worst minute | Correct minute and count in the answer file |
| release | Yesterday’s release | Correct link target and intact page contents |

Run these commands on your host to create a detached lab and enter it.

```sh
./localops up workers
docker exec -it localops-workers sh
```

In the container, use `task`, `hint` and `check`. The check is repeatable. It prints PASS on success and returns exit code 0. A failed check returns 1. The workers check takes about two seconds to observe a live counter. Type `exit` to disconnect at any time.

Back on the host, check the active lab and record completion.

```sh
./localops status
./localops check workers
./localops list
```

The host sends its own copy of the grader into the container. An in-container check only provides feedback. To save progress automatically on exit, connect with `./localops shell workers` instead of raw docker exec. Repeat `up` to see connection instructions without losing work. The one-task limit applies across TUI and CLI launches for the same profile. For a manually detached CLI lab, use `down` when you are done. The original two-hour deadline still applies.

When finished, run `./localops down workers` to delete that session and its files. Run `up` again for a fresh attempt. Saved completion marks survive resets. Replace workers with any other lab ID throughout.



```sh
```

Search ignores case and treats spaces and hyphens alike. Quote names containing spaces. A unique match displays the question in your terminal. Multiple matches show a list with IDs. For example, search for `saint` and then select one by ID. The default viewer checks the public catalog for alternate slugs when there is no exact name match. The --api option searches names and slugs on the first API page. Viewing questions requires a connection and does not launch a VM or create a Docker lab.




## Design and limits

The Go CLI talks to the local Docker CLI via a Unix socket. For the original file-based labs it starts a fresh Alpine container using --pull=never and --network=none, sends the exercise over stdin, then opens an interactive BusyBox shell. The final grader runs inside the same container. The launcher requests 128 MiB, half a CPU and 64 processes per lab, drops capabilities and runs as UID 1000. It mounts no host directories or Docker socket. The root filesystem is read-only. The writable /tmp workspace is a 32 MiB tmpfs. Use a trusted local Docker installation and trusted labs only.

This is self-study. Solutions and checks are readable. The gateway exercise uses configuration and logs to simulate a service failure. The other labs use actual filesystem and shell operations. Containers share a kernel with their Docker environment. For kernel, boot or full systemd exercises, plan a separate VM backend.

## Add a lab

Copy a JSON file under labs/ and give it a unique lowercase filename. Its stem becomes the command-line ID. Provide title, topic, task, hint, setup and check. Use POSIX shell and Alpine tools. Setup runs once in /tmp with set -eu. Check must return zero only when solved and must be safe to repeat. Provide reference commands in a solutions array, one shell script per stage, then run the test command. Keep scripts LF-terminated when editing on Windows.
