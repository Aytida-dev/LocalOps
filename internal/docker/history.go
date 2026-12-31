package docker

import (
	"context"
	"slices"
	"strings"
)

const history = "/tmp/.tools/history"

const profile = `HISTFILE=` + history + `
PSQL_HISTORY=$HISTFILE
SQLITE_HISTORY=$HISTFILE
export HISTFILE PSQL_HISTORY SQLITE_HISTORY
if [ -n "${BASH_VERSION-}" ]; then
    PS1='\s-\v\$ '
    trap 'history -a' DEBUG
fi
`

var ours = []string{"", "task", "hint", "check", "pause", "exit", "clear", `\q`, ".quit", ".exit"}

func Interactive(before, extra string) string {
	return before + "\ncat > /tmp/.tools/profile <<'PROFILE'\n" + profile + extra + `
PROFILE
command -v bash > /dev/null && exec bash --rcfile /tmp/.tools/profile -i
ENV=/tmp/.tools/profile exec sh -i`
}

func Commands(ctx context.Context, container string) string {
	raw, err := Exec(ctx, 5, "", "exec", container, "tail", "-n", "300", history)
	if err != nil {
		return ""
	}
	return typed(raw)
}

func typed(raw string) string {
	const limit = 16 << 10
	raw = strings.ToValidUTF8(strings.ReplaceAll(raw, "\x01", "\n"), "")
	lines := slices.DeleteFunc(strings.Split(raw, "\n"), func(line string) bool {
		return slices.Contains(ours, strings.TrimSpace(line))
	})
	lines = slices.Compact(lines)
	size := 0
	for i := len(lines) - 1; i >= 0; i-- {
		if size += len(lines[i]) + 1; size > limit {
			lines = lines[i+1:]
			break
		}
	}
	return strings.Join(lines, "\n")
}
