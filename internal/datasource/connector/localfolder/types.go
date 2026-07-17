package localfolder

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
)

const (
	defaultMaxFileSizeMB = 25
	localPathSettingKey  = "local_path"
)

var supportedExtensions = map[string]struct{}{
	".md":   {},
	".txt":  {},
	".pdf":  {},
	".png":  {},
	".jpg":  {},
	".jpeg": {},
	".gif":  {},
	".webp": {},
	".docx": {},
	".pptx": {},
	".xlsx": {},
	".mp3":  {},
	".wav":  {},
}

var ignoredDirNames = map[string]struct{}{
	".obsidian": {},
	".trash":    {},
	".git":      {},
}

type Config struct {
	LocalPath     string `json:"local_path"`
	MaxFileSizeMB int    `json:"max_file_size_mb,omitempty"`
}

type localCursor struct {
	LastSyncTime time.Time                   `json:"last_sync_time"`
	Files        map[string]localCursorEntry `json:"files"`
}

type localCursorEntry struct {
	ResourceRoot string `json:"resource_root"`
	ModUnixNano  int64  `json:"mod_unix_nano"`
	Size         int64  `json:"size"`
}

func parseConfig(config *types.DataSourceConfig) (*Config, error) {
	if config == nil {
		return nil, fmt.Errorf("%w: config is nil", datasource.ErrInvalidConfig)
	}
	raw, err := json.Marshal(config.Settings)
	if err != nil {
		return nil, fmt.Errorf("marshal settings: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("parse local-folder settings: %w", err)
	}
	cfg.LocalPath = strings.TrimSpace(cfg.LocalPath)
	if cfg.LocalPath == "" {
		return nil, fmt.Errorf("%w: %s is required", datasource.ErrInvalidConfig, localPathSettingKey)
	}
	normalized, err := normalizeLocalPath(cfg.LocalPath)
	if err != nil {
		return nil, fmt.Errorf("normalize local path: %w", err)
	}
	cfg.LocalPath = normalized
	if cfg.MaxFileSizeMB <= 0 {
		cfg.MaxFileSizeMB = defaultMaxFileSizeMB
	}
	return &cfg, nil
}

func normalizeLocalPath(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("path is empty")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	cleaned := filepath.Clean(abs)
	if resolved, err := filepath.EvalSymlinks(cleaned); err == nil {
		return filepath.Clean(resolved), nil
	}
	return cleaned, nil
}

func splitAllowedRoots(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r'
	})
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if normalized, err := normalizeLocalPath(part); err == nil {
			out = append(out, normalized)
		}
	}
	return out
}

func allowedRoots() []string {
	return splitAllowedRoots(os.Getenv("DATASOURCE_LOCAL_ALLOWED_ROOTS"))
}

func isPathAllowed(target string, roots []string) bool {
	if len(roots) == 0 {
		return true
	}
	for _, root := range roots {
		if target == root {
			return true
		}
		rel, err := filepath.Rel(root, target)
		if err != nil {
			continue
		}
		if rel == "." {
			return true
		}
		if !strings.HasPrefix(rel, "..") && rel != ".." {
			return true
		}
	}
	return false
}

func selectionRoots(config *types.DataSourceConfig, rootPath string) []string {
	if config == nil || len(config.ResourceIDs) == 0 {
		return []string{rootPath}
	}
	dedup := make(map[string]struct{}, len(config.ResourceIDs))
	out := make([]string, 0, len(config.ResourceIDs))
	for _, id := range config.ResourceIDs {
		if normalized, err := normalizeLocalPath(id); err == nil {
			if _, ok := dedup[normalized]; ok {
				continue
			}
			dedup[normalized] = struct{}{}
			out = append(out, normalized)
		}
	}
	if len(out) == 0 {
		return []string{rootPath}
	}
	return out
}

func parseCursor(cursor *types.SyncCursor) *localCursor {
	if cursor == nil || cursor.ConnectorCursor == nil {
		return &localCursor{Files: make(map[string]localCursorEntry)}
	}
	var parsed localCursor
	b, err := json.Marshal(cursor.ConnectorCursor)
	if err != nil || json.Unmarshal(b, &parsed) != nil {
		return &localCursor{Files: make(map[string]localCursorEntry)}
	}
	if parsed.Files == nil {
		parsed.Files = make(map[string]localCursorEntry)
	}
	return &parsed
}

func cursorToMap(cur *localCursor) map[string]interface{} {
	if cur == nil {
		return nil
	}
	b, err := json.Marshal(cur)
	if err != nil {
		return nil
	}
	out := make(map[string]interface{})
	if err := json.Unmarshal(b, &out); err != nil {
		return nil
	}
	return out
}

func withinRoot(rootPath, target string) bool {
	if rootPath == target {
		return true
	}
	rel, err := filepath.Rel(rootPath, target)
	if err != nil {
		return false
	}
	return rel == "." || (!strings.HasPrefix(rel, "..") && rel != "..")
}
