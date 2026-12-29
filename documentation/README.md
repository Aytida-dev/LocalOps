# LocalOps developer documentation

Choose a guide based on what you want to build.

| Goal | Start here | What you get |
| --- | --- | --- |
| Ask an LLM to add a question | [MongoDB question authoring](ADD_QUESTIONS.md) | A reusable prompt, four example files, validation, import and recovery steps |
| Build a desktop or web GUI | [GUI integration](GUI_INTEGRATION.md) | A working Go example, UI actions, session handling and data boundaries |
| Run the current application | [Project README](../README.md) · [Command reference](../COMMANDS.txt) | Linux and WSL setup, TUI controls and CLI commands |

Run commands from the LocalOps root, the directory containing `go.mod`. The examples use Linux or a WSL 2 shell.

## Where the data lives

| Source | Purpose | Code |
| --- | --- | --- |
| [catalog/](../catalog/) | Versioned question folders and offline browsing | [Document loader](../internal/catalog/documents.go) |
| MongoDB `localops.questions` | Shared catalog used to start and grade database labs | [Importer and queries](../internal/catalog/mongo.go) |
| [labs/](../labs/) | Standalone and generated JSON exercises | [Exercise loader](../internal/lab/lab.go) |
| SQLite `personal.sqlite3` | Profiles, sessions, attempts, completions, bookmarks and notes | [Schema](../internal/personal/schema.sql) |
| Docker | Temporary student workspaces and disposable validation runs | [Runner](../internal/docker/runner.go) |

**Keep identity stable.** A catalog question has an integer MongoDB `_id`, a readable slug and a decimal string key in SQLite. Noisy Telemetry is `3` in MongoDB, `noisy-telemetry` in search and `"3"` in learner records. Local JSON exercises use the filename stem, such as `backup`.

Browsing bundled questions works with MongoDB stopped. A new folder can appear in the TUI before its document exists in MongoDB. Verify both views after importing.
