package ansible

// This file gives a job what its custom credentials inject besides extra vars, as the controller's
// own Runner does (server/src/rte/injectors.js): files, written in the job's own private folder and
// removed with it, the environment of its playbook, and the extra vars naming a file. The controller
// sends them with every value filled in but the files' paths, only known here.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Inject is what a job's custom credentials give it, as the controller sends it sealed. A value or a
// content that names a file comes as its parts: { "$parts": [text | { "file": name }] }.
type Inject struct {
	// Vars are the extra vars naming a file ; the others come with the job's credentials.
	Vars map[string]any `json:"vars"`
	// Env is the environment of its playbook.
	Env map[string]any `json:"env"`
	// Files are its files.
	Files []InjectFile `json:"files"`
}

// InjectFile is a file of a custom credential.
type InjectFile struct {
	// Name is the one the parts name it by ; never a path.
	Name string `json:"name"`
	// Content is its text, or its parts.
	Content any `json:"content"`
}

// makeInjections writes a job's credential files and fills their paths in what names them.
//
// Args:
//
//	in: what the controller sent, nil for none.
//	jobDir: the job's own private folder.
//
// Returns:
//
//	The extra vars and the environment, ready for the playbook ; both empty for none.
//
// Errors:
//
//	When a file cannot be written.
func makeInjections(in *Inject, jobDir string) (map[string]any, map[string]string, error) {
	vars, env := map[string]any{}, map[string]string{}
	if in == nil {
		return vars, env, nil
	}

	// step 1 : the files' paths, all of them first as a file may name another ; named here, never
	// by what was sent
	dir := filepath.Join(jobDir, "credentials")
	paths := map[string]string{}
	for i, f := range in.Files {
		paths[f.Name] = filepath.Join(dir, fmt.Sprintf("file_%d", i))
	}

	// step 2 : the files, readable by this user only
	if len(in.Files) > 0 {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, nil, err
		}
	}
	for _, f := range in.Files {
		if err := writePrivate(paths[f.Name], []byte(text(fillPaths(f.Content, paths)))); err != nil {
			return nil, nil, err
		}
	}

	// step 3 : the extra vars and the environment, the paths in them
	for k, v := range in.Vars {
		vars[k] = fillPaths(v, paths)
	}
	for k, v := range in.Env {
		env[k] = text(fillPaths(v, paths))
	}
	return vars, env, nil
}

// fillPaths puts the files' paths where a value names one, however deep.
//
// Args:
//
//	value: the value, as JSON decoded it.
//	paths: the files' paths, by name.
//
// Returns:
//
//	A copy, each { "$parts": ... } as its text.
func fillPaths(value any, paths map[string]string) any {
	switch v := value.(type) {
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = fillPaths(e, paths)
		}
		return out
	case map[string]any:
		if parts, ok := v["$parts"].([]any); ok {
			var b strings.Builder
			for _, p := range parts {
				if file, ok := p.(map[string]any); ok {
					b.WriteString(paths[text(file["file"])])
				} else {
					b.WriteString(text(p))
				}
			}
			return b.String()
		}
		out := make(map[string]any, len(v))
		for k, e := range v {
			out[k] = fillPaths(e, paths)
		}
		return out
	}
	return value
}
