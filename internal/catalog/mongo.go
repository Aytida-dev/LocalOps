package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"localops/internal/docker"
	"localops/internal/lab"
)

var ErrStopped = errors.New("catalog stopped. Run ./localops db start")

const mongo = "localops-mongo"
const mongoLabel = "localops.database=1"

func stateOfDB(ctx context.Context) (string, error) {
	out, err := docker.Exec(ctx, 15, "", "ps", "-a", "--filter", "label="+mongoLabel, "--format", "{{.Names}} {{.State}}")
	for line := range strings.Lines(out) {
		f := strings.Fields(line)
		if len(f) == 2 && f[0] == mongo {
			return f[1], nil
		}
	}
	return "not installed", err
}

// Use the Mongo image's own shell over stdin. No DB port is exposed.
func query(ctx context.Context, code string, input, result any) error {
	state, err := stateOfDB(ctx)
	if err != nil {
		return err
	}
	if state == "exited" {
		return ErrStopped
	}
	if state != "running" {
		return errors.New("catalog offline. Run ./localops db start or ./localops db init")
	}
	b, err := json.Marshal(input)
	if err != nil {
		return err
	}
	preamble := `const c=db.getSiblingDB("localops").questions;
const input=JSON.parse(require("fs").readFileSync(0,"utf8"));
`
	out, err := docker.Exec(ctx, 35, string(b), "exec", "-i", mongo, "mongosh", "--quiet", "--norc", "--eval", preamble+code)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(out), result)
}

func Lookup(ctx context.Context, ref string) (Document, error) {
	var d Document
	filter := map[string]any{"slug": ref}
	if lab.NumericID.MatchString(ref) {
		n, err := strconv.Atoi(ref)
		if err != nil || n <= 0 {
			return d, errors.New("invalid ID")
		}
		filter = map[string]any{"_id": n}
	}
	if err := query(ctx, "print(JSON.stringify(c.findOne(input)));", filter, &d); err != nil {
		return d, err
	}
	if d.ID <= 0 || d.Check == "" || d.Setup == "" {
		return d, fmt.Errorf("missing or incomplete lab %q. See ./localops catalog", ref)
	}
	return d, nil
}

func seed(ctx context.Context, root string, replace bool) error {
	docs, err := Documents(root, true)
	if err != nil {
		return err
	}
	var stats struct{ Total, Added, Updated int }
	err = query(ctx, `c.createIndex({slug:1},{unique:true});
const ops=input.docs.map(d=>input.replace ?
 {replaceOne:{filter:{_id:d._id},replacement:d,upsert:true}} :
 {updateOne:{filter:{_id:d._id},update:{$setOnInsert:d},upsert:true}});
const r=c.bulkWrite(ops);
print(JSON.stringify({total:c.countDocuments(),added:r.upsertedCount,updated:r.modifiedCount}));`,
		map[string]any{"docs": docs, "replace": replace}, &stats)
	if err == nil {
		fmt.Printf("localops.questions: %d total, %d added, %d updated\n", stats.Total, stats.Added, stats.Updated)
	}
	return err
}

func Start(ctx context.Context, create bool) error {
	state, err := stateOfDB(ctx)
	if err != nil {
		return err
	}
	switch state {
	case "not installed":
		if !create {
			return errors.New("first run ./localops db init")
		}
		err = docker.Stream(ctx, "run", "-d", "--name", mongo, "--label", mongoLabel, "--network=none", "--memory=768m", "--cpus=1", "--pids-limit=256", "-v", "localops-catalog-v1:/data/db", "mongo:8.0", "--bind_ip", "127.0.0.1", "--wiredTigerCacheSizeGB", "0.25")
	case "running":
	default:
		_, err = docker.Exec(ctx, 30, "", "start", mongo)
	}
	if err != nil {
		return err
	}
	for range 20 {
		if _, err = docker.Exec(ctx, 8, "", "exec", mongo, "mongosh", "--quiet", "--norc", "--eval", "db.adminCommand({ping:1})"); err == nil {
			if create {
				fmt.Println("MongoDB running.")
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return fmt.Errorf("MongoDB startup failed: %w", err)
}

func Admin(ctx context.Context, root string, action string) error {
	switch action {
	case "init":
		if _, err := docker.Exec(ctx, 15, "", "image", "inspect", docker.RuntimeImage); err != nil {
			if err = docker.Stream(ctx, "build", "-t", docker.RuntimeImage, filepath.Join(root, "runtime")); err != nil {
				return err
			}
		}
		if err := Start(ctx, true); err != nil {
			return err
		}
		return seed(ctx, root, false)
	case "start":
		return Start(ctx, true)
	case "sync":
		return seed(ctx, root, true)
	case "stop", "status":
		state, err := stateOfDB(ctx)
		if err != nil {
			return err
		}
		if action == "stop" && state == "running" {
			return docker.Stream(ctx, "stop", mongo)
		}
		fmt.Println(mongo, state)
		if state == "running" {
			var n int
			if err = query(ctx, "print(JSON.stringify(c.countDocuments()));", nil, &n); err != nil {
				return err
			}
			fmt.Println("Questions:", n)
		}
	default:
		return errors.New("usage: ./localops db init|start|stop|status|sync|test")
	}
	return nil
}

func List(ctx context.Context) ([]Document, error) {
	var docs []Document
	if err := query(ctx, "print(JSON.stringify(c.find().sort({_id:1}).toArray()));", nil, &docs); err != nil {
		return nil, err
	}
	if len(docs) == 0 {
		return nil, errors.New("catalog empty. Use ./localops db init")
	}
	return docs, nil
}
