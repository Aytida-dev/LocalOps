# Add a question to MongoDB

Every numbered question is one document in the `questions` collection of the `localops` database. To add one, you write four small files, test them in a throwaway database, then add the question to Atlas.

You need Docker, Go and a file named `.env` in the LocalOps folder with the login of a database user who can write:

```sh
MONGODB_URI="mongodb+srv://USER:PASSWORD@CLUSTER.mongodb.net/"
```

Only this guide uses that file. The apps don't read it, because they get their questions from the question server. On Linux and Mac, run `chmod 600 .env` so that only you can read it. Git ignores it. Your IP address must be on the Atlas access list.

Run every command from the LocalOps folder, and use the same terminal from step 3 onwards.

## 1. Pick a number and a short name

- **Number (`_id`):** open the app online and add one to the highest number in the list. Never reuse an old number, because each learner's history is stored by number.
- **Short name (`slug`):** the title in lowercase with hyphens, such as `nightly-report`. Use letters, digits and hyphens only, not just digits. It must not match another question or a file name in `labs/`.

This guide uses `31` and `nightly-report`. Replace them with yours everywhere.

## 2. Write the four files

```sh
mkdir -p drafts/nightly-report
```

**`drafts/nightly-report/question.json`** is what the learner sees.

```json
{
  "_id": 31,
  "slug": "nightly-report",
  "title": "Nightly report",
  "topic": "Permissions",
  "difficulty": "Easy",
  "mode": "live",
  "question": "Everyone can read the nightly report. Set reports/nightly.txt so the owner can read and write, the group can only read, and everyone else has no access. Keep its contents.",
  "hint": "Look at the owner, group and other permissions with ls -l.",
  "review": "The report had mode 644, and the last 4 lets everyone on the computer read it. ls -l shows this as r-- at the end. Mode 640 removes that and keeps read access for the group."
}
```

**`drafts/nightly-report/setup.sh`** creates the problem.

```sh
#!/bin/sh
set -eu
cd /tmp
mkdir reports
echo 'invoices=27' > reports/nightly.txt
chmod 644 reports/nightly.txt
```

**`drafts/nightly-report/check.sh`** succeeds only when the problem is fixed.

```sh
#!/bin/sh
set -eu
cd /tmp
test -f reports/nightly.txt
test ! -L reports/nightly.txt
test "$(stat -c %a reports/nightly.txt)" = 640
test "$(cat reports/nightly.txt)" = 'invoices=27'
```

**`drafts/nightly-report/solution.sh`** is the reference fix.

```sh
#!/bin/sh
set -eu
cd /tmp
chmod 640 reports/nightly.txt
```

### Fields

| Field | What to write |
| --- | --- |
| `title` | Two or three words |
| `topic` | Decides the category. Use a name from [categories.go](../internal/lab/categories.go), such as `Processes`, `Nginx`, `PostgreSQL`, `DNS`, `Permissions` or `Access logs`. Any other name goes under Other |
| `difficulty` | `Easy`, `Medium` or `Hard` |
| `mode` | `live` for a real problem, `simulation` when files stand in for a real service |
| `question` | The goal, with exact paths and what must stay unchanged |
| `hint` | A clue that doesn't give away the fix |
| `review` | Shown after a pass and with the solution. Say what the cause was, how to see it and why the fix works, in about 60 words. Try each claim in the lab first |

### Rules for the scripts

- **The lab has limits.** It has no internet and no root access. Only `/tmp` is writable, with 160 MiB of space and 384 MiB of memory. The installed tools are listed in the [Dockerfile](../runtime/Dockerfile).
- **Setup** has 45 seconds. Start background programs with `</dev/null >/dev/null 2>&1 &`, then wait in a loop until they are ready. A fixed `sleep` fails on slow machines. Leave `/tmp/.tools` alone, apart from adding your own files.
- **Check** has 15 seconds. It can run many times, so it must not change anything. Test the result, not the commands the learner used. Also test that they didn't break or delete anything.
- **Solution** has 25 seconds. Never run these scripts on your own machine.
- Write your own story, files and text. Don't copy questions from other sites.

## 3. Test it in a throwaway database

Start an empty database and define a helper that adds a question.

```sh
docker run -d --rm --name localops-draft -p 127.0.0.1:27018:27018 -v "$PWD/drafts:/drafts:ro" mongo:8.0 --port 27018
export MONGODB_URI=mongodb://127.0.0.1:27018

add_question() {
  docker exec -e MONGODB_URI -e NAME="$1" localops-draft mongosh --nodb --quiet --eval '
    const fs = require("fs"), dir = "/drafts/" + process.env.NAME + "/", uri = process.env.MONGODB_URI;
    const q = JSON.parse(fs.readFileSync(dir + "question.json", "utf8"));
    for (const f of ["setup", "check", "solution"]) q[f] = fs.readFileSync(dir + f + ".sh", "utf8");
    connect(uri).getSiblingDB("localops").questions.insertOne(q);
    print("Added", q._id, q.slug, "to", uri.split("//")[1].split("@").pop().split("/")[0]);'
}
```

Wait a few seconds for the database to start, then add your question. The output must say `127.0.0.1:27018`.

```sh
add_question nightly-report
```

In a second terminal, start your own copy of the question server and leave it running.

```sh
MONGODB_URI=mongodb://127.0.0.1:27018 go -C server run ./local
```

Back in the first terminal, run the automatic test against it. The test confirms that the check fails on the broken lab and passes after your solution.

```sh
LOCAL="-X localops/internal/catalog.Server=http://127.0.0.1:8090/api/questions"
LOCALOPS_TEST_QUESTIONS=1 LOCALOPS_TEST_DOCKER=1 go test -count=1 -v -ldflags "$LOCAL" -run TestStoredQuestions/nightly-report ./internal/catalog
```

Look for `--- PASS: TestStoredQuestions/nightly-report`. If that line is missing, the test didn't find your question.

Then play it yourself. The temporary folder keeps this out of your real history and saved questions.

```sh
XDG_STATE_HOME=$(mktemp -d) go run -ldflags "$LOCAL" ./cmd/localops
```

Try a wrong or partial fix too, and make sure it fails. To change something, edit the files, remove the draft with this command and add it again. Then restart the server in the second terminal, because it keeps its last answer for a minute.

```sh
docker exec localops-draft mongosh --port 27018 --quiet localops --eval 'db.questions.deleteOne({_id: 31})'
```

## 4. Add it to Atlas

Point the terminal at the database in your `.env`.

```sh
set -a; . ./.env; set +a
```

Take a backup, then add the question. The output must show your Atlas address this time.

```sh
docker exec -e MONGODB_URI localops-draft bash -c 'mongodump --quiet --config=<(echo "uri: $MONGODB_URI") --db localops --gzip --archive' > ~/localops-backup.gz
add_question nightly-report
```

This never overwrites anything. If the number or short name is taken, you get a duplicate key error and nothing is added.

Wait a few minutes for the question server to pick it up, then test the live question.

```sh
LOCALOPS_TEST_QUESTIONS=1 LOCALOPS_TEST_DOCKER=1 go test -count=1 -v -run TestStoredQuestions/nightly-report ./internal/catalog
```

Stop the server in the second terminal with `Ctrl+C`, then clean up.

```sh
unset MONGODB_URI LOCAL
docker stop localops-draft
```

The question is live. In an open app, press `r` to load it. Each laptop also saves it for offline use the next time it connects.

## 5. Change or remove a question

Test the change in the throwaway database first, as in step 3. Then follow step 4, but run one of these in place of `add_question`.

To replace one script, here `check`:

```sh
docker exec -e MONGODB_URI localops-draft mongosh --nodb --quiet --eval '
  const check = require("fs").readFileSync("/drafts/nightly-report/check.sh", "utf8");
  print("Changed", connect(process.env.MONGODB_URI).getSiblingDB("localops").questions.updateOne({_id: 31}, {$set: {check}}).modifiedCount);'
```

To remove the question:

```sh
docker exec -e MONGODB_URI localops-draft mongosh --nodb --quiet --eval '
  print("Removed", connect(process.env.MONGODB_URI).getSiblingDB("localops").questions.deleteOne({_id: 31}).deletedCount);'
```

You can also edit the title, question, hint or review in MongoDB Compass. Keep the number and short name the same.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| `skipped _id [31]` | The question, a script or the short name is empty or invalid, or `_id` is not a whole number |
| `duplicate key error` | The number or short name is taken. Pick another |
| `initial state: expected pass=false, got true` | Setup didn't create the problem, or the check is too weak |
| `step 1: expected pass=true, got false` | The solution doesn't satisfy the check. Play the lab, apply your fix by hand and run each line of `check.sh` to find the one that fails |
| `not allowed to do action` or `not authorized` | The user in `.env` can only read. Use one that can write |
| The question isn't in the app | Wait a few minutes, check that the top right corner says Online, then press `r` |

## Ask an LLM to write one

```text
Read documentation/ADD_QUESTIONS.md and write one original LocalOps question.

What the learner should practice: <goal>
Topic: <a topic from internal/lab/categories.go>
Difficulty: <Easy, Medium or Hard>
Number and short name: <31, nightly-report>

Write question.json, setup.sh, check.sh and solution.sh in drafts/<short name>/.
Follow step 3 and show me the test output. Also try one partial fix and confirm it fails.
Do not run step 4. I will add it to Atlas myself.
```
