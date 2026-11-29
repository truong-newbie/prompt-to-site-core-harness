package renderer

import (
	"embed"
	"io/fs"
	"path"
	"strings"
)

//go:embed all:templates
var embeddedTemplates embed.FS

func loadShellTemplate() string {
	b, err := embeddedTemplates.ReadFile("templates/layout/shell.html")
	if err != nil {
		return ""
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

func loadBlockTemplates() map[string]map[string]string {
	res := map[string]map[string]string{}
	_ = fs.WalkDir(embeddedTemplates, "templates/blocks", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".html") {
			return nil
		}
		rel := strings.TrimPrefix(p, "templates/blocks/")
		parts := strings.Split(rel, "/")
		if len(parts) != 2 {
			return nil
		}
		blockType := parts[0]
		variant := strings.TrimSuffix(path.Base(parts[1]), ".html")
		b, readErr := embeddedTemplates.ReadFile(p)
		if readErr != nil {
			return nil
		}
		if res[blockType] == nil {
			res[blockType] = map[string]string{}
		}
		res[blockType][variant] = strings.ReplaceAll(string(b), "\r\n", "\n")
		return nil
	})
	return res
}
