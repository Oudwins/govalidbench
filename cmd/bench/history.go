package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Oudwins/govalidbench/site"
)

func history(dir, out string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read experiment session: %w", err)
	}
	var reports []report
	for _, file := range entries {
		if filepath.Ext(file.Name()) != ".json" {
			continue
		}
		var r report
		if err := load(filepath.Join(dir, file.Name()), &r); err != nil {
			return err
		}
		reports = append(reports, r)
	}
	if len(reports) == 0 {
		return fmt.Errorf("no comparisons in this session")
	}
	// encoding/json escapes HTML-sensitive characters in labels and compiler errors.
	data, err := json.Marshal(reports)
	if err != nil {
		return err
	}
	html := strings.NewReplacer("/* styles */", site.Style, "/* experiments */", string(data)).Replace(site.History)
	return os.WriteFile(out, []byte(html), 0600)
}
