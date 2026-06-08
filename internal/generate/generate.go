package generate

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"gopkg.in/yaml.v3"

	"github.com/dcrespo1/dac/internal/inventory"
)

//go:embed templates
var embeddedTemplates embed.FS

// Options controls the behavior of a generate run.
type Options struct {
	// TemplatePath overrides the embedded template when non-empty.
	TemplatePath string
}

// File generates a runbook for a single inventory YAML file.
// Output is written adjacent to the input file as <basename>-runbook.md
// unless outputPath is non-empty.
func File(yamlPath string, outputPath string, opts Options) error {
	inv, err := parseAndValidate(yamlPath)
	if err != nil {
		return err
	}

	tmpl, err := loadTemplate(opts.TemplatePath)
	if err != nil {
		return fmt.Errorf("loading template: %w", err)
	}

	out, err := resolveOutputPath(yamlPath, outputPath)
	if err != nil {
		return fmt.Errorf("resolving output path: %w", err)
	}

	return render(tmpl, inv, out)
}

// Dir generates runbooks for all *.yaml files found under dirPath.
// Errors are collected and returned together rather than failing on the first.
func Dir(dirPath string, opts Options) error {
	tmpl, err := loadTemplate(opts.TemplatePath)
	if err != nil {
		return fmt.Errorf("loading template: %w", err)
	}

	var errs []string

	err = filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", path, err))
			return nil
		}
		if d.IsDir() || filepath.Ext(path) != ".yaml" {
			return nil
		}

		inv, err := parseAndValidate(path)
		if err != nil {
			errs = append(errs, err.Error())
			return nil
		}

		out, err := resolveOutputPath(path, "")
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", path, err))
			return nil
		}

		if err := render(tmpl, inv, out); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", path, err))
			return nil
		}

		fmt.Printf("generated: %s\n", out)
		return nil
	})

	if err != nil {
		return err
	}

	if len(errs) > 0 {
		return fmt.Errorf("generate dir completed with errors:\n  %s", strings.Join(errs, "\n  "))
	}

	return nil
}

// parseAndValidate reads a YAML file, unmarshals it, and validates it.
func parseAndValidate(yamlPath string) (*inventory.Inventory, error) {
	data, err := os.ReadFile(yamlPath)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", yamlPath, err)
	}

	var inv inventory.Inventory
	if err := yaml.Unmarshal(data, &inv); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", yamlPath, err)
	}

	if err := inventory.Validate(&inv); err != nil {
		return nil, err
	}

	return &inv, nil
}

// loadTemplate returns a parsed template, either from the embedded FS
// or from an override path on disk.
func loadTemplate(overridePath string) (*template.Template, error) {
	funcMap := template.FuncMap{
		"titlecase": func(v any) string {
			words := strings.Split(fmt.Sprintf("%s", v), "-")
			for i, w := range words {
				if len(w) > 0 {
					words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
				}
			}
			return strings.Join(words, "-")
		},
		"upper": func(v any) string {
			return strings.ToUpper(fmt.Sprintf("%s", v))
		},
	}

	if overridePath != "" {
		data, err := os.ReadFile(overridePath)
		if err != nil {
			return nil, fmt.Errorf("reading template override %s: %w", overridePath, err)
		}
		return template.New("runbook").Funcs(funcMap).Parse(string(data))
	}

	return template.New("runbook.md.tmpl").Funcs(funcMap).ParseFS(embeddedTemplates, "templates/runbook.md.tmpl")
}

// resolveOutputPath determines the output file path.
// If outputPath is non-empty it is used as-is.
// Otherwise the output is written adjacent to the input as <basename>-runbook.md.
func resolveOutputPath(yamlPath string, outputPath string) (string, error) {
	if outputPath != "" {
		return outputPath, nil
	}

	base := strings.TrimSuffix(filepath.Base(yamlPath), ".yaml")
	dir := filepath.Dir(yamlPath)
	return filepath.Join(dir, base+"-runbook.md"), nil
}

// render executes the template against inv and writes the result to outPath.
func render(tmpl *template.Template, inv *inventory.Inventory, outPath string) error {
	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("creating output file %s: %w", outPath, err)
	}
	defer f.Close()

	if err := tmpl.Execute(f, inv); err != nil {
		return fmt.Errorf("rendering template to %s: %w", outPath, err)
	}

	return nil
}