package flags

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/configs"
)

type LangDesc struct {
	Name       string   `json:"name"`
	Kind       string   `json:"type"`
	Extensions []string `json:"extensions"`
}

type Options struct {
	Files        []string
	Extensions   []string
	Languages    []string
	ExcludeGlobs []string
	StrictGlobs  []string
}

func FiltFiles(opts Options) ([]string, error) {
	filtLanguages, err := filtLanguages(opts.Languages)
	if err != nil {
		return nil, err
	}

	allowed := combinefilts(opts.Extensions, filtLanguages)

	var filtExtension []string
	if len(allowed) == 0 {
		filtExtension = append([]string(nil), opts.Files...)
	} else {
		allowedset := make(map[string]struct{}, len(allowed))
		for _, a := range allowed {
			allowedset[a] = struct{}{}
		}

		for _, f := range opts.Files {
			_, ok := allowedset[filepath.Ext(f)]
			if ok {
				filtExtension = append(filtExtension, f)
			}
		}
	}

	filtGlobs, err := filtGlobs(filtExtension, opts.ExcludeGlobs, opts.StrictGlobs)
	if err != nil {
		return nil, err
	}

	return filtGlobs, nil
}

func filtLanguages(languages []string) (map[string]struct{}, error) {
	if len(languages) == 0 {
		return map[string]struct{}{}, nil
	}

	var lD []LangDesc

	err := json.Unmarshal(configs.Languages, &lD)
	if err != nil {
		return nil, err
	}

	names := make(map[string]LangDesc)
	for _, desk := range lD {
		names[strings.ToLower(desk.Name)] = desk
	}

	out := make(map[string]struct{})

	for _, want := range languages {
		ext, ok := names[strings.ToLower(want)]
		if ok {
			for _, e := range ext.Extensions {
				out[e] = struct{}{}
			}
		} else {
			fmt.Fprint(os.Stderr, "unknown language:")
		}
	}

	return out, nil
}

func combinefilts(extensions []string, filtLanguages map[string]struct{}) []string {
	if len(extensions) == 0 {
		res := make([]string, 0)
		for l := range filtLanguages {
			res = append(res, l)
		}

		return res
	}

	var ext []string

	for _, e := range extensions {
		e = strings.TrimSpace(e)
		ext = append(ext, e)
	}

	if len(filtLanguages) == 0 {
		return ext
	}

	var out []string

	for _, e := range ext {
		_, ok := filtLanguages[e]
		if ok {
			out = append(out, e)
		}
	}

	return out
}

func filtGlobs(files []string, excludeGlobs, strictGlobs []string) ([]string, error) {
	if len(excludeGlobs) == 0 && len(strictGlobs) == 0 {
		return files, nil
	}

	filtered := make([]string, 0)

	for _, f := range files {
		flag1 := false

		for _, pat := range excludeGlobs {
			ok, err := filepath.Match(pat, f)
			if err != nil {
				return nil, err
			}

			if ok {
				flag1 = true
				break
			}
		}

		if flag1 {
			continue
		}

		if len(strictGlobs) == 0 {
			filtered = append(filtered, f)
			continue
		}

		flag2 := false

		for _, pat := range strictGlobs {
			ok, err := filepath.Match(pat, f)
			if err != nil {
				return nil, err
			}

			if ok {
				flag2 = true
				break
			}
		}

		if flag2 {
			filtered = append(filtered, f)
		}
	}

	return filtered, nil
}
