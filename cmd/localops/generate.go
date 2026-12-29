package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/pflag"

	"localops/internal/catalog"
	"localops/internal/docker"
	"localops/internal/generator"
	"localops/internal/lab"
)

func generate(ctx context.Context, root, user string, labs map[string]lab.Exercise, args []string) error {
	flags := pflag.NewFlagSet("generate", pflag.ContinueOnError)
	seed := flags.Int("seed", 0, "replay a variant (0 to 999999999)")
	name := flags.String("id", "", "unique local ID")
	preview := flags.Bool("preview", false, "preview without starting a container")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() == 0 {
		return errors.New("usage: ./localops generate TOPICS [--seed N] [--id NAME] [--preview]")
	}
	prompt := strings.Join(flags.Args(), " ")
	docs, err := catalog.Documents(root, false)
	if err != nil {
		return err
	}
	for _, d := range docs {
		if *name == d.Slug {
			return errors.New("ID reserved by catalog")
		}
		if *name == "" && !flags.Changed("seed") && (prompt == d.Slug || prompt == strconv.Itoa(d.ID)) {
			cmd := "up"
			if *preview {
				cmd = "show"
			}
			next := []string{cmd, prompt}
			if user != "" {
				next = append([]string{"--user", user}, next...)
			}
			return run(ctx, root, next)
		}
	}
	if !flags.Changed("seed") {
		*seed = rand.IntN(1_000_000_000)
	}
	key, l, err := generator.Build(prompt, *name, *seed)
	if err != nil {
		return err
	}
	fmt.Printf("%s  /  %s  /  %s\n%s\n", key, l.Title, l.Topic, l.Task)
	if *preview {
		fmt.Println("Preview only. To reproduce, use --seed", *seed)
		return nil
	}
	if _, exists := labs[key]; exists {
		return fmt.Errorf("lab %s already exists. Choose another --id", key)
	}
	if err = docker.CheckEngine(ctx); err != nil {
		return err
	}
	fmt.Println("Validating in Docker...")
	if err = docker.Validate(ctx, key, l); err != nil {
		return err
	}
	if err = generator.Save(filepath.Join(root, "labs"), key, l); err != nil {
		return err
	}
	fmt.Printf("PASS   Saved labs/%s.json\nStart: ./localops start %s\nDetached: ./localops up %s\n", key, key, key)
	return nil
}
