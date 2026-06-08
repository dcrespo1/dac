package init

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dcrespo1/dac/internal/schema"
)

const (
	defaultSchemaPath = "inventory/schemas/inventory-schema.json"
)

const vscodeSnippet = `
Add this to your .vscode/settings.json:

  "yaml.schemas": {
    "./inventory/schemas/inventory-schema.json": "inventory/**/*.yaml"
  }
`

// Options controls the behavior of an init run.
type Options struct {
	Force bool
}

// Run writes the embedded inventory schema to the target path,
// prompting before overwriting unless Force is set.
func Run(opts Options) error {
	target := defaultSchemaPath

	// Create parent directories if they don't exist
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return fmt.Errorf("creating directories: %w", err)
	}

	// Check if file already exists
	if _, err := os.Stat(target); err == nil {
		if !opts.Force {
			if !promptOverwrite(target) {
				fmt.Println("aborted.")
				return nil
			}
		}
	}

	if err := os.WriteFile(target, schema.InventorySchema, 0644); err != nil {
		return fmt.Errorf("writing schema: %w", err)
	}

	fmt.Printf("schema written to: %s\n", target)
	fmt.Println(vscodeSnippet)

	return nil
}

// promptOverwrite asks the user to confirm before overwriting an existing file.
func promptOverwrite(path string) bool {
	fmt.Printf("%s already exists, overwrite? [y/N] ", path)

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	answer := strings.TrimSpace(strings.ToLower(scanner.Text()))

	return answer == "y" || answer == "yes"
}