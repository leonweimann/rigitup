package detect

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/leonweimann/rigitup/internal/config"
)

type Evidence struct {
	Profile config.Profile
	Reasons []string
}

func Detect(directory string) (Evidence, error) {
	evidence := Evidence{Profile: "unknown"}

	pyproject, err := hasFile(directory, "pyproject.toml")
	if err != nil {
		return Evidence{}, err
	}

	uvLock, err := hasFile(directory, "uv.lock")
	if err != nil {
		return Evidence{}, err
	}

	packageJSON, err := hasFile(directory, "package.json")
	if err != nil {
		return Evidence{}, err
	}

	switch {
	case pyproject && uvLock && !packageJSON:
		evidence.Profile = config.ProfileUV
		evidence.Reasons = []string{
			"pyproject.toml found",
			"uv.lock found",
			"package.json not found",
		}
	case packageJSON && (pyproject || uvLock):
		evidence.Reasons = []string{
			"mixed Python and Node.js project markers found",
		}
	case pyproject:
		evidence.Reasons = []string{
			"pyproject.toml found, but uv.lock not found",
		}
	case uvLock:
		evidence.Reasons = []string{
			"uv.lock found, but pyproject.toml not found",
		}
	case packageJSON:
		evidence.Reasons = []string{
			"package.json found",
		}
	default:
		evidence.Reasons = []string{
			"no supported project markers found",
		}
	}

	return evidence, nil
}

func hasFile(directory, filename string) (bool, error) {
	path := filepath.Join(directory, filename)

	info, err := os.Stat(path)
	if err == nil {
		return info.Mode().IsRegular(), nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	return false, fmt.Errorf("check %s: %w", path, err)
}
