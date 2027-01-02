package main

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// allowed reports whether a slice may import a package. Slices are coupled by
// the bus alone, so another slice is never allowed, nor is NATS.
func allowed(slice, pkg string) bool {
	within := func(root string) bool { return pkg == root || strings.HasPrefix(pkg, root+"/") }
	if strings.HasPrefix(pkg, "notify/") {
		return within(modulePrefix+"kit") || within(modulePrefix+"events") || within(modulePrefix+"slices/"+slice)
	}
	first, _, _ := strings.Cut(pkg, "/")
	standard := !strings.Contains(first, ".") && pkg != "C"
	return standard || within("github.com/starfederation/datastar-go")
}

func checkImports(app, slice string) error {
	out, err := command(filepath.Join(app, "slices", slice), "list", "-f",
		`{{range .Imports}}{{println .}}{{end}}{{range .TestImports}}{{println .}}{{end}}{{range .XTestImports}}{{println .}}{{end}}`, "./...")
	if err != nil {
		return err
	}
	var errs []error
	for _, pkg := range strings.Fields(string(out)) {
		if !allowed(slice, pkg) {
			errs = append(errs, fmt.Errorf("slices/%s must not import %s", slice, pkg))
		}
	}
	return errors.Join(errs...)
}

func checkGenerated(app string, all []manifest) error {
	dirs, err := moduleDirs(app)
	if err != nil {
		return err
	}
	source, err := registry(all)
	if err != nil {
		return err
	}
	var errs []error
	for file, want := range map[string][]byte{"go.work": workFile(dirs), "cmd/notify/slices_gen.go": source} {
		got, err := os.ReadFile(filepath.Join(app, file))
		if err != nil || !bytes.Equal(got, want) {
			errs = append(errs, fmt.Errorf("%s is out of date: run slicectl generate", file))
		}
	}
	required, err := requiredSlices(app)
	if err != nil {
		return err
	}
	var names []string
	for _, m := range all {
		names = append(names, m.Name)
	}
	if !slices.Equal(required, names) {
		errs = append(errs, errors.New("cmd/notify/go.mod is out of date: run slicectl generate"))
	}
	return errors.Join(errs...)
}

func check(app string) error {
	board, err := readBoard(app)
	if err != nil {
		return err
	}
	all, err := manifests(app)
	if err != nil {
		return err
	}
	errs := []error{checkGenerated(app, all)}
	covered := map[string]string{}
	for _, m := range all {
		errs = append(errs, checkImports(app, m.Name))
		for _, id := range m.BoardSliceIDs {
			if _, ok := board[id]; !ok {
				errs = append(errs, fmt.Errorf("slices/%s covers %s, which is not on the board", m.Name, id))
			}
			if other, ok := covered[id]; ok {
				errs = append(errs, fmt.Errorf("board slice %s is covered by both %s and %s", id, other, m.Name))
			}
			covered[id] = m.Name
		}
	}

	var unbuilt []string
	for _, id := range slices.Collect(maps.Keys(board)) {
		if _, ok := covered[id]; !ok {
			unbuilt = append(unbuilt, fmt.Sprintf("  %s  %-12s %s", id, board[id].Type, board[id].Title))
		}
	}
	slices.SortFunc(unbuilt, func(a, b string) int { return strings.Compare(a[38:], b[38:]) })
	fmt.Printf("%d of %d board slices built. Not built:\n%s\n",
		len(board)-len(unbuilt), len(board), strings.Join(unbuilt, "\n"))
	return errors.Join(errs...)
}
