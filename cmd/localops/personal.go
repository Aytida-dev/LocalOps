package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"localops/internal/catalog"
	"localops/internal/lab"
	"localops/internal/personal"
)

func userCommand(ctx context.Context, s *personal.Store, args []string) error {
	var err error

	if len(args) == 2 {
		if err = s.SelectUser(ctx, args[0], args[1]); err != nil {
			return err
		}
		if args[0] == "add" {
			fmt.Println("Created profile", args[1])
		} else {
			fmt.Println("Default profile set to", args[1])
		}
		return nil
	}
	if len(args) == 0 || len(args) == 1 && args[0] == "current" {
		fmt.Printf("Profile %s\nSQLite  %s\n", s.Name, s.Path)
		return nil
	}
	if len(args) != 1 || args[0] != "list" {
		return errors.New("usage: ./localops user current | list | add NAME | use NAME")
	}
	profiles, err := s.Profiles(ctx)
	if err != nil {
		return err
	}
	for _, profile := range profiles {
		label := ""
		if profile.Name == s.Name {
			label += "  (current)"
		}
		if profile.Default {
			label += "  (default)"
		}
		fmt.Println(profile.Name + label)
	}
	return nil
}

func personalCommand(ctx context.Context, s *personal.Store, root string, labs map[string]lab.Exercise, cmd string, args []string) error {
	const stamp = "2006-01-02 15:04:05 -0700"
	resolve := func(key string) (string, error) {
		if _, ok := labs[key]; ok {
			return key, nil
		}
		docs, err := catalog.Documents(root, false)
		if err != nil {
			return "", err
		}
		for _, d := range docs {
			if d.Slug == key || strconv.Itoa(d.ID) == key {
				return strconv.Itoa(d.ID), nil
			}
		}
		return "", fmt.Errorf("unknown lab %q", key)
	}
	var key string
	var err error
	if cmd == "notes" || cmd == "history" {
		if len(args) > 1 {
			return fmt.Errorf("usage: ./localops %s [LAB]", cmd)
		}
		if len(args) == 1 {
			key, err = resolve(args[0])
			if err != nil {
				return err
			}
		}
	}
	switch cmd {
	case "history":
		attempts, err := s.History(ctx, key)
		if err != nil {
			return err
		}
		fmt.Println("Profile", s.Name)
		if len(attempts) == 0 {
			fmt.Println("No submissions yet.")
			return nil
		}
		fmt.Printf("%-25s  %-13s %-6s %-8s %s\n", "Submitted", "Elapsed", "Result", "Session", "Lab")
		for _, a := range attempts {
			result := "FAIL"
			if a.Passed {
				result = "PASS"
			}
			fmt.Printf("%-25s  %-13s %-6s %-8d %s\n", a.Submitted.Format(stamp), a.Elapsed, result, a.Session, a.Lab)
		}
		return nil
	case "bookmark":
		if len(args) != 2 || (args[0] != "add" && args[0] != "remove") {
			return errors.New("usage: ./localops bookmark add|remove LAB")
		}
		key, err = resolve(args[1])
		if err != nil {
			return err
		}
		if err = s.Bookmark(ctx, key, args[0] == "add"); err != nil {
			return err
		}
		fmt.Printf("Updated bookmarks for %s  /  lab %s\n", s.Name, key)
		return nil
	case "note":
		var id int64
		switch {
		case len(args) >= 3 && args[0] == "add":
			key, err = resolve(args[1])
			if err != nil {
				return err
			}
		case len(args) == 2 && args[0] == "remove", len(args) >= 3 && args[0] == "edit":
			id, err = strconv.ParseInt(args[1], 10, 64)
			if err != nil || id < 1 {
				return errors.New("expected a positive note ID")
			}
			if args[0] == "remove" {
				if err = s.RemoveNote(ctx, id); err != nil {
					return err
				}
				fmt.Println("Removed note", id)
				return nil
			}
		default:
			return errors.New("usage: ./localops note add LAB TEXT | edit ID TEXT | remove ID")
		}
		id, err = s.SaveNote(ctx, key, id, strings.Join(args[2:], " "))
		if err != nil {
			return err
		}
		fmt.Printf("Saved note %d for %s\n", id, s.Name)
		return nil
	case "bookmarks", "notes":
		if cmd == "bookmarks" && len(args) != 0 {
			return errors.New("usage: ./localops bookmarks")
		}
		entries, err := s.Entries(ctx, cmd, key)
		if err != nil {
			return err
		}
		fmt.Println("Profile", s.Name)
		for _, entry := range entries {
			fmt.Printf("%s  %s", entry.Updated.Format(stamp), entry.Lab)
			if entry.ID != 0 {
				fmt.Printf("  #%d  %s", entry.ID, entry.Body)
			}
			fmt.Println()
		}
		if len(entries) == 0 {
			fmt.Printf("No %s yet.\n", cmd)
		}
		return nil
	}
	return fmt.Errorf("unknown personal command %s", cmd)
}
