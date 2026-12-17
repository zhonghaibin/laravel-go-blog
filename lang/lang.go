package lang

import (
	"embed"
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

const DefaultLocale = "zh_CN"

//go:embed */*.json
var files embed.FS

var catalogs = loadCatalogs()

func Text(key string, args ...any) string {
	return Get(DefaultLocale, key, args...)
}

func Get(locale, key string, args ...any) string {
	message, found := catalogs[normalizeLocale(locale)][key]
	if !found {
		message, found = catalogs[normalizeLocale(DefaultLocale)][key]
	}
	if !found {
		return key
	}
	if len(args) > 0 {
		return fmt.Sprintf(message, args...)
	}
	return message
}

func normalizeLocale(locale string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(locale), "-", "_"))
}

func loadCatalogs() map[string]map[string]string {
	paths, err := fs.Glob(files, "*/*.json")
	if err != nil {
		panic(err)
	}
	result := map[string]map[string]string{}
	for _, name := range paths {
		data, err := files.ReadFile(name)
		if err != nil {
			panic(err)
		}
		var messages map[string]string
		if err := json.Unmarshal(data, &messages); err != nil {
			panic(fmt.Errorf("lang: %s: %w", name, err))
		}
		locale := normalizeLocale(path.Dir(name))
		if result[locale] == nil {
			result[locale] = map[string]string{}
		}
		domain := strings.TrimSuffix(path.Base(name), ".json")
		for key, message := range messages {
			if strings.TrimSpace(key) == "" || strings.TrimSpace(message) == "" {
				panic(fmt.Errorf("lang: %s contains an empty key or message", name))
			}
			key = domain + "." + key
			if _, duplicate := result[locale][key]; duplicate {
				panic(fmt.Errorf("lang: duplicate key %s in %s", key, name))
			}
			result[locale][key] = message
		}
	}
	if len(result[normalizeLocale(DefaultLocale)]) == 0 {
		panic("lang: default locale is missing")
	}
	return result
}
