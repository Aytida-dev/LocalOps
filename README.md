# LocalOps

Practice fixing broken Linux systems on your own computer.

Each lab is a small broken system in a Docker container. You fix it in a real terminal, submit it and see if you passed. There are 30 labs set in a company, like a payroll import that stopped working, and you can create random ones too.

You get a desktop app and a terminal app. Both share your progress.

**Website:** [localops-labs.vercel.app](https://localops-labs.vercel.app). You can try three practice labs there in your browser.

Inspired by [SadServers](https://sadservers.com). LocalOps is a separate project and has its own labs.

## Install

### 1. Docker

| System | What to install |
| --- | --- |
| Linux | [Docker Engine](https://docs.docker.com/engine/install/). Then run `sudo usermod -aG docker $USER`, log out and log in again. This gives your user full control of the computer through Docker |
| Windows | [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/). It normally uses Linux containers, which the labs need |
| Mac | [Docker Desktop](https://docs.docker.com/desktop/setup/install/mac-install/) |

### 2. LocalOps

**Ubuntu 22.04, Debian 12 or newer**

```sh
sudo install -d /etc/apt/keyrings
sudo wget -O /etc/apt/keyrings/localops.asc https://github.com/Aytida-dev/LocalOps/releases/latest/download/localops.asc
echo "deb [arch=amd64 signed-by=/etc/apt/keyrings/localops.asc] https://github.com/Aytida-dev/LocalOps/releases/latest/download ./" | sudo tee /etc/apt/sources.list.d/localops.list
sudo apt update
sudo apt install localops
```

**Arch:** download the `.pkg.tar.zst` file from the [latest release](https://github.com/Aytida-dev/LocalOps/releases/latest) and run:

```sh
sudo pacman -U ./localops-*-x86_64.pkg.tar.zst
```

**Windows 10 or 11:** download the `windows_amd64` zip from the [latest release](https://github.com/Aytida-dev/LocalOps/releases/latest), unpack it and open `localops-app.exe`. If Windows warns you, choose **More info**, then **Run anyway**.

**Mac, macOS 13 or newer:** download the `mac` zip from the [latest release](https://github.com/Aytida-dev/LocalOps/releases/latest), unpack it and move **LocalOps** to Applications. If your Mac blocks it, open **System Settings**, **Privacy & Security** and choose **Open Anyway**.

Windows and Mac show that warning because the apps are not signed with a paid certificate. LocalOps is tested on Linux. On Windows and Mac it opens and loads the labs, but nobody has played one there yet.

The app tells you when there is a new version and can install it for you.

## Play

1. Open **LocalOps** from your app menu, or run `localops` in a terminal.
2. Pick a lab and start it. The first time, it asks to download what it needs.
3. Fix the problem in the terminal. Type `task` to read the goal again, `hint` for a clue and `check` to test your fix.
4. Press **Submit**. If you fail, the lab stays open so you can try again.
5. When you pass, read the review. It explains the problem and shows your commands next to the reference fix.

In the terminal app, type `pause` to leave the lab, then press `c` to submit. **Don't type `exit` there, because it deletes the lab and your work.**

You can have one lab open at a time. It closes after two hours.

### Keys in the terminal app

| Key | What it does |
| --- | --- |
| `s` | Start or go back to a lab |
| `c` | Submit |
| `d` | Close the lab and delete its files |
| `h`, `v` | Show the hint or the solution. After a pass, `v` shows the review |
| `/`, `f` | Search, or choose a category |
| `g` | Create a random lab |
| `b`, `n` | Bookmark, or write a note |
| `o` | Go online or offline |
| `u` | Install the new version |
| `r`, `q` | Refresh, or quit |

### Play offline

Open the app online once and start one numbered lab and one local lab. After that, both kinds work without internet.

### Your progress

Your history, notes, bookmarks and the commands you ran stay on your computer, in `.local/state/localops/personal.sqlite3` in your home folder. Copy that file to back it up.

## If something goes wrong

| Problem | Fix |
| --- | --- |
| It says `Offline` and there are no numbered labs | Check your internet, then press `o` or click the connection button |
| It can't reach Docker | Open Docker Desktop, or run `sudo systemctl start docker` on Linux |
| Docker says `permission denied` on Linux | Run the `usermod` command from step 1, then log in again |
| Docker uses Windows containers | Choose **Switch to Linux containers** in the Docker Desktop menu |

## Build it yourself

You need Git and [Go 1.27.5 or newer](https://go.dev/dl/). This builds the terminal app:

```sh
git clone https://github.com/Aytida-dev/LocalOps.git
cd LocalOps
go build -o localops ./cmd/localops
./localops
```

The [developer guide](documentation/DEVELOPMENT.md) covers the desktop app, tests, the question server and releases. To add a lab, see [Add a question](documentation/ADD_QUESTIONS.md).

## Licence

Copyright 2026 LocalOps authors. LocalOps is open source under the [GNU AGPL, version 3](LICENSE).

You can use it for anything, including at work, and you can change it and share it. If you give it to others, or let people use your changed version over a network, you must give them its source code under the same licence. It comes with no warranty.
