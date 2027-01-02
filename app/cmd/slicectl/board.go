package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// boardSlice is one slice on the event model board.
type boardSlice struct {
	ID      string
	Chapter string
	Title   string
	Type    string
}

type node struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	ParentID string `json:"parentId"`
	Meta     struct {
		Title        string `json:"title"`
		ColID        string `json:"colId"`
		TimelineData struct {
			Cells []struct {
				ColID    string `json:"colId"`
				NodeType string `json:"nodeType"`
			} `json:"cells"`
		} `json:"timelineData"`
	} `json:"meta"`
}

// readBoard loads the slices from the board export committed under boards/.
func readBoard(app string) (map[string]boardSlice, error) {
	paths, err := filepath.Glob(filepath.Join(app, "..", "boards", "*", "nodes", "*.json"))
	if err != nil {
		return nil, err
	}
	nodes := map[string]node{}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var n node
		if err := json.Unmarshal(data, &n); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		nodes[n.ID] = n
	}

	slices := map[string]boardSlice{}
	for id, n := range nodes {
		if n.Type != "slice_border" {
			continue
		}
		chapter := nodes[n.ParentID]
		slices[id] = boardSlice{
			ID: id, Chapter: chapter.Meta.Title, Title: n.Meta.Title, Type: sliceType(chapter, n.Meta.ColID),
		}
	}
	if len(slices) == 0 {
		return nil, fmt.Errorf("no slices found in the board export under %s", filepath.Join(app, "..", "boards"))
	}
	return slices, nil
}

// sliceType reads the kind of slice from what sits in its column.
func sliceType(chapter node, column string) string {
	found := map[string]bool{}
	for _, c := range chapter.Meta.TimelineData.Cells {
		if c.ColID == column {
			found[c.NodeType] = true
		}
	}
	switch {
	case found["AUTOMATION"]:
		return "AUTOMATION"
	case found["COMMAND"]:
		return "STATE_CHANGE"
	case found["READMODEL"]:
		return "STATE_VIEW"
	case found["HTML_SCREEN"] || found["SCREEN"]:
		return "SCREEN"
	}
	return ""
}
