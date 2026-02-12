package configloader

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// SecretProvider resolves secret references.
type SecretProvider interface {
	GetSecret(ctx context.Context, key string) (string, error)
}

// EnvSecretProvider reads secrets from environment variables.
type EnvSecretProvider struct{}

func (EnvSecretProvider) GetSecret(ctx context.Context, key string) (string, error) {
	if val, ok := os.LookupEnv(key); ok {
		return val, nil
	}
	return "", fmt.Errorf("secret %s not found", key)
}

// Loader loads YAML configs and resolves ${SECRET:KEY} placeholders.
type Loader struct {
	Secrets SecretProvider
}

func (l Loader) Load(ctx context.Context, data []byte, out any) error {
	if l.Secrets == nil {
		l.Secrets = EnvSecretProvider{}
	}

	var raw any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("parse yaml: %w", err)
	}

	resolved, err := l.resolveNode(ctx, raw, "")
	if err != nil {
		return err
	}

	buf := &bytes.Buffer{}
	enc := yaml.NewEncoder(buf)
	enc.SetIndent(2)
	if err := enc.Encode(resolved); err != nil {
		return err
	}

	return yaml.Unmarshal(buf.Bytes(), out)
}

// LoadFiles merges multiple YAML files (later wins) and resolves secret/file placeholders.
// It performs a deep merge for map structures.
func (l Loader) LoadFiles(ctx context.Context, paths []string, out any) error {
	merged := map[string]any{}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return fmt.Errorf("read %s: %w", p, err)
		}
		var raw any
		if err := yaml.Unmarshal(data, &raw); err != nil {
			return fmt.Errorf("parse %s: %w", p, err)
		}
		resolved, err := l.resolveNode(ctx, raw, filepath.Dir(p))
		if err != nil {
			return err
		}

		// Merge into merged
		asMap, ok := resolved.(map[string]any)
		if !ok {
			// If a file resolves to a non-map (e.g. list or scalar),
			// and it's not the first file, it's ambiguous how to merge.
			// Currently, we'll wrap it in "_" if merged is empty, or error/overwrite?
			// The original behavior was:
			// merged = map[string]any{"_": v}
			// But for proper config loading, usually files are maps.
			// If we want to support overriding the whole config object, we need `merged` to be `any`.
			// But sticking to the map-based merger for now as typical for config files.
			// Let's assume top-level is always a map for now, or fallback to the previous behavior if not.
			merged = map[string]any{"_": resolved}
			continue
		}

		merged = deepMerge(merged, asMap)
	}
	buf := &bytes.Buffer{}
	enc := yaml.NewEncoder(buf)
	enc.SetIndent(2)
	if err := enc.Encode(merged); err != nil {
		return err
	}
	return yaml.Unmarshal(buf.Bytes(), out)
}

func deepMerge(dst, src map[string]any) map[string]any {
	for k, v := range src {
		if srcMap, ok := v.(map[string]any); ok {
			if dstMap, ok := dst[k].(map[string]any); ok {
				dst[k] = deepMerge(dstMap, srcMap)
				continue
			}
		}
		dst[k] = v
	}
	return dst
}

func (l Loader) resolveNode(ctx context.Context, node any, baseDir string) (any, error) {
	switch v := node.(type) {
	case map[string]any:
		out := make(map[string]any)
		for k, val := range v {
			resolved, err := l.resolveNode(ctx, val, baseDir)
			if err != nil {
				return nil, err
			}
			out[k] = resolved
		}
		return out, nil
	case []any:
		out := make([]any, len(v))
		for i, val := range v {
			resolved, err := l.resolveNode(ctx, val, baseDir)
			if err != nil {
				return nil, err
			}
			out[i] = resolved
		}
		return out, nil
	case string:
		return l.resolveString(ctx, v, baseDir)
	default:
		return v, nil
	}
}

func (l Loader) resolveString(ctx context.Context, v, baseDir string) (any, error) {
	if strings.HasPrefix(v, "${SECRET:") && strings.HasSuffix(v, "}") {
		key := strings.TrimSuffix(strings.TrimPrefix(v, "${SECRET:"), "}")
		if key == "" {
			return nil, errors.New("empty secret key")
		}
		return l.Secrets.GetSecret(ctx, key)
	}
	if strings.HasPrefix(v, "${ENV:") && strings.HasSuffix(v, "}") {
		keyDefault := strings.TrimSuffix(strings.TrimPrefix(v, "${ENV:"), "}")
		parts := strings.SplitN(keyDefault, "|", 2)
		key := parts[0]
		fallback := ""
		if len(parts) == 2 {
			fallback = parts[1]
		}
		if key == "" {
			return nil, errors.New("empty env key")
		}
		if val, ok := os.LookupEnv(key); ok {
			return val, nil
		}
		return fallback, nil
	}
	if strings.HasPrefix(v, "${FILE:") && strings.HasSuffix(v, "}") {
		rel := strings.TrimSuffix(strings.TrimPrefix(v, "${FILE:"), "}")
		if rel == "" {
			return nil, errors.New("empty file path")
		}
		path := rel
		if !filepath.IsAbs(rel) && baseDir != "" {
			path = filepath.Join(baseDir, rel)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read file secret: %w", err)
		}
		return strings.TrimSpace(string(data)), nil
	}
	return v, nil
}
