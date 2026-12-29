package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/term"

	"localops/internal/catalog"
	"localops/internal/docker"
	"localops/internal/lab"
	"localops/internal/personal"
	"localops/internal/viewer"
	"localops/internal/tui"
)

func run(ctx context.Context, root string, args []string) error {
	user := os.Getenv("LOCALOPS_USER")
	if len(args) > 0 && (args[0] == "--user" || strings.HasPrefix(args[0], "--user=")) {
		if args[0] == "--user" {
			if len(args) < 2 {
				return errors.New("--user needs a profile name")
			}
			user, args = args[1], args[2:]
		} else {
			user, args = strings.TrimPrefix(args[0], "--user="), args[1:]
		}
		if user == "" {
			return errors.New("--user needs a profile name")
		}
	}
	if len(args) == 0 {
		args = []string{"list"}
		if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
			args[0] = "tui"
		}
	}
	cmd, rest := args[0], args[1:]
	if len(rest) == 1 && (rest[0] == "--help" || rest[0] == "-h") && cmd != "generate" && cmd != "viewer" {
		cmd = "help"
	}
	if cmd == "categories" {
		cmd = "tui"
		if len(rest) == 0 {
			rest = []string{"--categories"}
		} else {
			rest = []string{"--headless", "--category", strings.Join(rest, " ")}
		}
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("LocalOps", runtime.Version())
		return nil
	case "help", "--help", "-h", "commands":
		data, err := os.ReadFile(filepath.Join(root, "COMMANDS.txt"))
		if err == nil {
			fmt.Print(string(data))
		}
		return err
	case "db", "show", "solution", "up", "down", "shell", "check", "start":
		if len(rest) != 1 {
			return fmt.Errorf("expected one argument for %s. See ./localops commands", cmd)
		}
	case "list", "topics", "doctor", "prepare", "test", "catalog", "status":
		if len(rest) != 0 {
			return fmt.Errorf("%s takes no arguments", cmd)
		}
	case "user":
		profile, err := personal.Open(ctx, user)
		if err != nil {
			return err
		}
		defer profile.Close()
		return userCommand(ctx, profile, rest)
	case "tui", "generate", "viewer", "history", "bookmark", "bookmarks", "note", "notes":
	default:
		return fmt.Errorf("unknown command %q. See ./localops commands", cmd)
	}
	labs, err := lab.Load(filepath.Join(root, "labs"))
	if err != nil {
		return err
	}
	var profile *personal.Store
	var marks map[string]string
	switch cmd {
	case "tui", "list", "catalog", "up", "down", "check", "start", "shell", "status", "history", "bookmark", "bookmarks", "note", "notes":
		profile, err = personal.Open(ctx, user)
		if err != nil {
			return err
		}
		defer profile.Close()
		switch cmd {
		case "tui":
			return tui.Run(ctx, root, profile, labs, rest)
		case "list", "catalog":
			marks, err = profile.Marks(ctx)
			if err != nil {
				return err
			}
			fmt.Printf("Profile %s    [x] passed    * bookmarked\n", profile.Name)
		case "history", "bookmark", "bookmarks", "note", "notes":
			return personalCommand(ctx, profile, root, labs, cmd, rest)
		}
	}
	mark := func(key string) string {
		if m := marks[key]; m != "" {
			return m
		}
		return "[ ]"
	}
	switch cmd {
	case "generate":
		return generate(ctx, root, user, labs, rest)
	case "viewer":
		client := viewer.Client{Root: root, Labs: labs}
		return client.Run(ctx, rest)
	case "topics":
		fmt.Println("permissions, symlinks, ports, logs, csv, processes")
		return nil
	case "list":
		fmt.Println("LOCALOPS  /  Linux troubleshooting")
		for _, key := range slices.Sorted(maps.Keys(labs)) {
			l := labs[key]
			fmt.Printf("%-5s %-20s %-25s %s\n", mark(key), key, l.Title, lab.TopicLabel(l.Topic))
		}
		fmt.Println("\n./localops start backup   |   ./localops catalog for MongoDB labs")
		return nil
	}

	if len(rest) == 1 && cmd != "db" {
		key := rest[0]
		if !lab.ValidID.MatchString(key) {
			return errors.New("expected a lab ID or slug")
		}
		exercise, local := labs[key]
		if !local || (cmd != "show" && cmd != "solution") {
			if err := docker.CheckEngine(ctx); err != nil {
				return err
			}
		}
		if !local && !(cmd == "down" && lab.NumericID.MatchString(key)) {
			doc, err := catalog.Lookup(ctx, key)
			if err != nil {
				return err
			}
			key, exercise = strconv.Itoa(doc.ID), doc.Exercise()
		}
		switch cmd {
		case "show":
			fmt.Printf("%s  /  %s  /  %s\n%s\n", key, exercise.Title, lab.TopicLabel(exercise.Topic), exercise.Task)
			return nil
		case "solution":
			if len(exercise.Solutions) == 0 {
				return errors.New("no reference solution")
			}
			fmt.Println("Reference commands inside the lab, in /tmp:")
			fmt.Println(strings.Join(exercise.Solutions, "\n"))
			return nil
		default:
			return docker.Manage(ctx, profile, cmd, key, exercise)
		}
	}
	if err := docker.CheckEngine(ctx); err != nil {
		return err
	}
	switch cmd {
	case "status":
		return docker.Manage(ctx, profile, cmd, "", lab.Exercise{})
	case "doctor":
		if _, err := docker.Exec(ctx, 15, "", "image", "inspect", docker.Alpine); err != nil {
			return fmt.Errorf("run ./localops prepare: %w", err)
		}
		fmt.Println("Docker connected. Image available:", docker.Alpine)
	case "prepare":
		return docker.Stream(ctx, "pull", docker.Alpine)
	case "test":
		for _, key := range slices.Sorted(maps.Keys(labs)) {
			if err := docker.Validate(ctx, key, labs[key]); err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			fmt.Println(key, "OK")
		}
	case "db", "catalog":
		if cmd == "db" && rest[0] != "test" {
			return catalog.Admin(ctx, root, rest[0])
		}
		docs, err := catalog.List(ctx)
		if err != nil {
			return err
		}
		for _, d := range docs {
			key := strconv.Itoa(d.ID)
			if cmd == "catalog" {
				fmt.Printf("%-5s %2d  %-22s %-21s %s  (%s)\n", mark(key), d.ID, d.Slug, lab.TopicLabel(d.Topic), d.Title, d.Mode)
				continue
			}
			if err := docker.Validate(ctx, key, d.Exercise()); err != nil {
				return fmt.Errorf("question %d: %w", d.ID, err)
			}
			fmt.Println(d.ID, d.Slug, "OK")
		}
	}
	return nil
}
