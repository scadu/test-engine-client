package runner

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/kballard/go-shellquote"
)

// pytestConfigFromToml extracts pytest addopts from pyproject.toml if it exists
func pytestConfigFromToml() []string {
	// Find pyproject.toml
	dir, _ := os.Getwd()
	for dir != "" {
		path := filepath.Join(dir, "pyproject.toml")
		if _, err := os.Stat(path); err == nil {
			return parseTomlAddopts(path)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return nil
}

func parseTomlAddopts(path string) []string {
	var config struct {
		Tool struct {
			Pytest struct {
				IniOptions struct {
					Addopts interface{} `toml:"addopts"`
				} `toml:"ini_options"`
			} `toml:"pytest"`
		} `toml:"tool"`
	}

	if _, err := toml.DecodeFile(path, &config); err != nil {
		return nil
	}

	switch v := config.Tool.Pytest.IniOptions.Addopts.(type) {
	case string:
		args, _ := shellquote.Split(v)
		return args
	case []interface{}:
		var result []string
		for _, item := range v {
			if str, ok := item.(string); ok {
				result = append(result, str)
			}
		}
		return result
	}
	return nil
}