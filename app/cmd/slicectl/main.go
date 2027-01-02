// Command slicectl manages the slice modules.
//
//	slicectl new <board-slice-id> [name]  create a slice, or add a repeat of a view to it
//	slicectl generate                     rewrite the files that list every slice
//	slicectl check                        verify slices against the rules and the board
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "slicectl:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	app, err := findApp()
	if err != nil {
		return err
	}
	switch {
	case len(args) == 2 && args[0] == "new":
		return create(app, args[1], "")
	case len(args) == 3 && args[0] == "new":
		return create(app, args[1], args[2])
	case len(args) == 1 && args[0] == "generate":
		return generate(app)
	case len(args) == 1 && args[0] == "check":
		return check(app)
	}
	return errors.New("usage: slicectl new <board-slice-id> [name] | generate | check")
}

// findApp returns the app directory, from anywhere inside the repository.
func findApp() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		for _, app := range []string{dir, filepath.Join(dir, "app")} {
			if _, err := os.Stat(filepath.Join(app, "cmd", "slicectl")); err == nil {
				return app, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("cannot find the app directory")
		}
		dir = parent
	}
}
