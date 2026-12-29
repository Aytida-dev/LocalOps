package generator

import (
	"fmt"
	"strconv"
	"strings"
)

type stage struct{ task, hint, setup, check, fix string }
type topic struct {
	name, title, pattern string
	make                 func(*variantRNG) stage
}

var topics = []topic{
	{"permissions", "Exposed config", `permissions?|chmod|file modes?|access rights?`, permissions},
	{"symlinks", "Wrong schema", `symlinks?|symbolic links?|broken links?|readlink`, symlinks},
	{"ports", "Lost route", `ports?|configuration|config|routes?|gateway|upstream`, ports},
	{"logs", "Error hotspot", `logs?|logfiles?|http errors?|5xx`, logs},
	{"csv", "Regional sales", `csv|spreadsheets?|comma separated`, csvReport},
	{"processes", "Frozen worker", `process(es)?|workers?|signals?|pid|suspended|stopped jobs?`, worker},
}

func permissions(r *variantRNG) stage {
	name := []string{"billing", "shipping", "payroll", "inventory"}[r.below(4)] + ".conf"
	mode := []string{"600", "640"}[r.below(2)]
	access := "Only the owner may read or write."
	if mode == "640" {
		access = "The owner needs read and write access, the group needs read access only, and others need no access."
	}
	token := "batch=" + strconv.Itoa(10000+r.below(89999))
	return stage{"Repair access to " + name + ". " + access + " Nobody may execute it. Preserve its contents.",
		"Inspect ls -l " + name + ". Set all three permission groups with chmod.",
		"echo " + token + " > " + name + "\nchmod 777 " + name,
		fmt.Sprintf(`test -f %[1]s && test ! -L %[1]s && test "$(stat -c %%a %[1]s)" = %[2]s && test "$(cat %[1]s)" = %[3]s`, name, mode, token),
		"chmod " + mode + " " + name}
}

func symlinks(r *variantRNG) stage {
	v := r.sample(101, 999, 3)
	setup := fmt.Sprintf(`mkdir schemas
for n in %d %d %d; do echo "schema-$n" > "schemas/v$n"; done
echo schemas/v%d > manifest
ln -s schemas/v%d active`, v[0], v[1], v[2], v[1], v[0])
	check := fmt.Sprintf(`test -L active && test "$(readlink -f active)" = "$PWD/schemas/v%d" && test "$(cat manifest)" = schemas/v%d`, v[1], v[1])
	for _, n := range v {
		check += fmt.Sprintf(" &&\n"+`test "$(cat schemas/v%d)" = schema-%d`, n, n)
	}
	return stage{"The active schema points to the wrong revision. Make active a symbolic link to the file named in manifest. Preserve the manifest and all three schemas.",
		"Compare cat manifest and readlink active. The link should point to a file.", setup, check, `ln -sfn "$(cat manifest)" active`}
}

func ports(r *variantRNG) stage {
	names := []string{"orders", "search", "checkout", "returns"}
	ix := r.sample(0, 4, 2)
	name, other := names[ix[0]], names[ix[1]]
	p := r.sample(8100, 9999, 3)
	registry := fmt.Sprintf(`printf '%s %d\n%s %d\n'`, other, p[2], name, p[0])
	routes := func(n int) string { return fmt.Sprintf(`printf '%s=%d\n%s=%d\n'`, name, n, other, p[2]) }
	return stage{fmt.Sprintf("The %s route is down. In routes.conf, correct its port using services.txt as the source of truth. Keep the %s route and service registry intact.", name, other),
		"Compare the service names in both files. This is a configuration exercise.",
		registry + " > services.txt\n" + routes(p[1]) + " > routes.conf",
		fmt.Sprintf(`test "$(sort routes.conf)" = "$(%s | sort)" &&
test "$(cat services.txt)" = "$(%s)"`, routes(p[0]), registry),
		fmt.Sprintf("sed -i 's/^%s=.*/%s=%d/' routes.conf", name, name, p[0])}
}

func regions(r *variantRNG) []string {
	all := []string{"north", "west", "south", "east", "central"}
	var names []string
	for _, i := range r.sample(0, 5, 4) {
		names = append(names, all[i])
	}
	return names
}

func rows(file string, lines []string) string {
	return "cat > " + file + " <<'ROWS'\n" + strings.Join(lines, "\n") + "\nROWS"
}

func csvReport(r *variantRNG) stage {
	names := regions(r)
	data := [2][]string{{"region,units,status"}, {"region,units,status"}}
	total := 0
	for range 60 {
		name := names[r.below(4)]
		count := 1 + r.below(50)
		status := []string{"paid", "void", "paid"}[r.below(3)]
		i := r.below(2)
		data[i] = append(data[i], fmt.Sprintf("%s,%d,%s", name, count, status))
		if name == names[0] && status == "paid" {
			total += count
		}
	}
	return stage{"Across morning.csv and evening.csv, total units for paid rows in the " + names[0] + " region only. Write just the integer to units.txt.",
		"Use awk with a comma separator and test the first and third columns.",
		rows("morning.csv", data[0]) + "\n" + rows("evening.csv", data[1]),
		fmt.Sprintf(`test -f units.txt && test "$(cat units.txt)" = '%d'`, total),
		fmt.Sprintf(`awk -F, '$1=="%s" && $3=="paid" {s+=$2} END {print s+0}' morning.csv evening.csv > units.txt`, names[0])}
}

func logs(r *variantRNG) stage {
	names := regions(r)
	codes := []int{429, 500, 502, 503, 504}
	idx := r.sample(0, 5, 2)
	code := codes[idx[0]]
	counts := r.sample(3, 25, len(names))
	var data []string
	best := 0
	for i, name := range names {
		if counts[i] > counts[best] {
			best = i
		}
		for _, pair := range [][2]int{{code, counts[i]}, {codes[idx[1]], 4 + r.below(37)}, {200, 10 + r.below(16)}} {
			for range pair[1] {
				data = append(data, fmt.Sprintf("/%s %d", name, pair[0]))
			}
		}
	}
	for i := len(data) - 1; i > 0; i-- {
		j := r.below(i + 1)
		data[i], data[j] = data[j], data[i]
	}
	return stage{fmt.Sprintf("Find the path with the most HTTP %d responses in requests.log (path status). Save the path and count separated by one space in peak.txt.", code),
		"Filter by the second column, count by path, then sort counts numerically.", rows("requests.log", data),
		fmt.Sprintf(`test -f peak.txt && test "$(cat peak.txt)" = '/%s %d'`, names[best], counts[best]),
		fmt.Sprintf(`awk '$2==%d {n[$1]++} END {for (p in n) print p,n[p]}' requests.log | sort -k2,2nr | head -1 > peak.txt`, code)}
}

func worker(r *variantRNG) stage {
	role := []string{"receipt", "export", "sync", "audit"}[r.below(4)]
	replace := func(text string) string { return strings.ReplaceAll(text, "@role", role) }
	return stage{replace("The @role worker has stopped advancing. Resume the original process without restarting it. Its counter in @role/count must keep increasing."),
		replace("Inspect ps -o pid,stat,args and @role/pid. Which signal continues a stopped process?"),
		replace(`mkdir @role
cat > @role/worker.sh <<'JOB'
n=0
kill -STOP "$$"
while :; do
    n=$((n + 1))
    echo "$n" > @role/next
    mv @role/next @role/count
    sleep 1
done
JOB
echo 0 > @role/count
sh @role/worker.sh </dev/null >/dev/null 2>&1 &
pid=$!
echo "$pid" > @role/pid
tries=0
until grep -q '^State:.*T' "/proc/$pid/status"; do
    tries=$((tries + 1))
    test "$tries" -lt 50
    sleep 0.05
done`),
		replace(`pid=$(cat @role/pid) &&
test -d "/proc/$pid" &&
! grep -q '^State:.*T' "/proc/$pid/status" &&
before=$(cat @role/count) &&
sleep 2 &&
test -d "/proc/$pid" &&
test "$(cat @role/count)" -gt "$before"`),
		replace(`kill -CONT "$(cat @role/pid)"`)}
}
