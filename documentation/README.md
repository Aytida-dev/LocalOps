# LocalOps developer documentation

Choose a guide based on what you want to build.

| Goal | Start here | What you get |
| --- | --- | --- |
| Add a question | [Add a question to MongoDB](ADD_QUESTIONS.md) | Four example files, how to test them and how to add them to Atlas |
| Build a desktop or web GUI | [GUI integration](GUI_INTEGRATION.md) | A working Go example, UI actions, session handling and data boundaries |
| Run the current application | [Project README](../README.md) | Linux and WSL setup and TUI controls |

Run commands from the LocalOps root, the directory containing `go.mod`. The examples use Linux or a WSL 2 shell.

## Where the data lives

| Source | Purpose | Code |
| --- | --- | --- |
| MongoDB `localops.questions` | The only source of catalog questions, used to browse, start and grade | [Queries](../internal/catalog/mongo.go) |
| `questions.json` beside `personal.sqlite3` | A copy of the catalog for offline use, replaced on every connection | [Saved copy](../internal/catalog/copy.go) |
| [labs/](../labs/) | Standalone and generated JSON exercises | [Exercise loader](../internal/lab/lab.go) |
| SQLite `personal.sqlite3` | Profiles, sessions, attempts, completions, bookmarks and notes | [Schema](../internal/personal/schema.sql) |
| Docker | Temporary student workspaces and disposable validation runs | [Runner](../internal/docker/runner.go) |

**Keep identity stable.** A catalog question has an integer MongoDB `_id`, a readable slug and a decimal string key in SQLite. "Month-end close stuck" is `3` in MongoDB, `month-end-close-stuck` in search and `"3"` in learner records. Local JSON exercises use the filename stem, such as `backup`.

The app only reads from MongoDB. Edit questions with mongosh or MongoDB Compass. Press `r` in an open TUI to load the changes.
