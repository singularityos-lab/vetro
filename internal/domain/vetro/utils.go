package vetro

import (
	"os"
	"strings"

	"vetro/internal/domain/vetro/metadata"
)

const gtkClassPrefix = "Gtk"
const sitClassPrefix = "Sit"

// isCamelSuffix reports whether fullName ends with name at a CamelCase word
// boundary, i.e. name begins a new capitalised component of fullName (so
// "SingularityWidgetsChip" matches "Chip" but "...somethingchip" would not).
func isCamelSuffix(fullName, name string) bool {
	if !strings.HasSuffix(fullName, name) {
		return false
	}
	idx := len(fullName) - len(name)
	if idx == 0 {
		return true
	}
	prev := fullName[idx-1]
	return (prev >= 'a' && prev <= 'z') || (prev >= '0' && prev <= '9')
}

// ReadFile reads the entire file content.
func ReadFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteFile writes the content to a file.
func WriteFile(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}

func classMetadata() map[string]*metadata.ClassMetadata {
	if MetadataManager == nil || MetadataManager.Metadata == nil {
		return nil
	}
	return MetadataManager.Metadata.Classes
}

func toolkitPrefix(classes map[string]*metadata.ClassMetadata) string {
	if _, ok := classes[sitClassPrefix+"Widget"]; ok {
		return sitClassPrefix
	}
	return gtkClassPrefix
}

func qualifyClassName(name string, fallback bool) string {
	if namespace, short, ok := strings.Cut(name, "."); ok {
		return namespace + short
	}
	classes := classMetadata()
	if _, ok := classes[name]; ok {
		return name
	}
	if strings.HasPrefix(name, gtkClassPrefix) || strings.HasPrefix(name, sitClassPrefix) {
		return name
	}
	toolkit := toolkitPrefix(classes)
	if _, ok := classes[toolkit+name]; ok {
		return toolkit + name
	}

	best, bestRank := "", 4
	for fullName, class := range classes {
		exact := strings.TrimPrefix(fullName, class.Namespace) == name
		if !exact && (class.Namespace == toolkit || !isCamelSuffix(fullName, name)) {
			continue
		}
		rank := 0
		if class.Namespace != "Singularity" {
			rank += 2
		}
		if !exact {
			rank++
		}
		if rank < bestRank || (rank == bestRank &&
			(len(fullName) < len(best) || (len(fullName) == len(best) && fullName < best))) {
			best, bestRank = fullName, rank
		}
	}
	if best != "" {
		return best
	}
	if _, loaded := classes[toolkit+"Widget"]; loaded || !fallback {
		return name
	}
	return toolkit + name
}

func qualifyGtkClassName(name string) string {
	return qualifyClassName(name, true)
}

func qualifyTemplateParent(name string) string {
	return qualifyClassName(name, false)
}
