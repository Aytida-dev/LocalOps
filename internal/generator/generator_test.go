package generator

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"localops/internal/lab"
)

func TestLegacyFixtures(t *testing.T) {
	labs, err := lab.Load("../../labs")
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"resume-worker", "night-shift"} {
		old := labs[k]
		_, built, e := Build(old.Topic, k, old.Seed)
		if e != nil {
			t.Fatal(e)
		}
		if old.Setup != built.Setup || old.Task != built.Task || !reflect.DeepEqual(old.Solutions, built.Solutions) {
			t.Errorf("seed %d failed to reproduce %s", old.Seed, k)
		}
	}
}

func TestGenerator(t *testing.T) {
	for _, topic := range topics {
		t.Run(topic.name, func(t *testing.T) {
			key, l, e := Build(topic.name, "", 1)
			if e != nil || key != topic.name+"-1" || len(l.Solutions) != 1 {
				t.Fatal(key, e)
			}
			_, l2, _ := Build(topic.name, "", 42)
			if l2.Setup == l.Setup {
				t.Errorf("unchanged variant")
			}
		})
	}
	k, l, e := Build("permissions, HTTP logs and CSV", "", 20)
	if k != "mixed-20" || l.Topic != "permissions, logs, csv" || len(l.Solutions) != 3 || e != nil {
		t.Fatal(k, e)
	}
	_, again, _ := Build("csv logs chmod $(echo TEST)\nSCRIPT", "", 20)
	if !reflect.DeepEqual(l, again) {
		t.Fatal("prompt text entered scripts")
	}
	for _, v := range []string{"../test", "-x", "/tmp/file", "x;false", "A"} {
		if _, _, err := Build("logs", v, 1); err == nil {
			t.Error(v)
		}
	}
	for _, v := range []int{-1, 1000000000} {
		if _, _, err := Build("logs", "", v); err == nil {
			t.Error(v)
		}
	}
	if _, _, err := Build("unsupported", "", 1); err == nil {
		t.Fatal("unsupported topic")
	}
}

func TestAtomicSave(t *testing.T) {
	dir := t.TempDir()
	key, l, _ := Build("csv", "", 0)
	if e := Save(dir, key, l); e != nil {
		t.Fatal(e)
	}
	if e := Save(dir, key, lab.Exercise{}); !os.IsExist(e) {
		t.Error("replaced file", e)
	}
	var roundtrip lab.Exercise
	data, e := os.ReadFile(filepath.Join(dir, key+".json"))
	if e != nil || json.Unmarshal(data, &roundtrip) != nil || !reflect.DeepEqual(l, roundtrip) {
		t.Fatal("invalid exercise")
	}
}
