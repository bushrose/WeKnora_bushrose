package webdav

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
)

const (
	defaultMaxFileSizeMB = 25
	rootPathSettingKey   = "root_path"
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
	BaseURL       string `json:"base_url"`
	Username      string `json:"username"`
	Password      string `json:"password"`
	RootPath      string `json:"root_path,omitempty"`
	MaxFileSizeMB int    `json:"max_file_size_mb,omitempty"`
}

type webDAVCursor struct {
	LastSyncTime time.Time                    `json:"last_sync_time"`
	Files        map[string]webDAVCursorEntry `json:"files"`
}

type webDAVCursorEntry struct {
	ResourceRoot  string `json:"resource_root"`
	ETag          string `json:"etag,omitempty"`
	LastModified  string `json:"last_modified,omitempty"`
	ContentLength int64  `json:"content_length"`
}

func parseConfig(config *types.DataSourceConfig) (*Config, error) {
	if config == nil {
		return nil, fmt.Errorf("%w: config is nil", datasource.ErrInvalidConfig)
	}
	var cfg Config
	if credBytes, err := json.Marshal(config.Credentials); err == nil {
		if err := json.Unmarshal(credBytes, &cfg); err != nil {
			return nil, fmt.Errorf("parse webdav credentials: %w", err)
		}
	} else {
		return nil, fmt.Errorf("marshal webdav credentials: %w", err)
	}
	if settingsBytes, err := json.Marshal(config.Settings); err == nil {
		var settings struct {
			RootPath      string `json:"root_path"`
			MaxFileSizeMB int    `json:"max_file_size_mb"`
		}
		if err := json.Unmarshal(settingsBytes, &settings); err == nil {
			if strings.TrimSpace(settings.RootPath) != "" {
				cfg.RootPath = settings.RootPath
			}
			if settings.MaxFileSizeMB > 0 {
				cfg.MaxFileSizeMB = settings.MaxFileSizeMB
			}
		}
	}
	cfg.BaseURL = strings.TrimSpace(cfg.BaseURL)
	cfg.Username = strings.TrimSpace(cfg.Username)
	cfg.RootPath = normalizeRemotePath(cfg.RootPath)
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("%w: base_url is required", datasource.ErrInvalidCredentials)
	}
	if cfg.Username == "" || strings.TrimSpace(cfg.Password) == "" {
		return nil, fmt.Errorf("%w: username and password are required", datasource.ErrInvalidCredentials)
	}
	if cfg.MaxFileSizeMB <= 0 {
		cfg.MaxFileSizeMB = defaultMaxFileSizeMB
	}
	return &cfg, nil
}

func normalizeRemotePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return "/"
	}
	cleaned := path.Clean("/" + strings.TrimPrefix(p, "/"))
	if cleaned == "." {
		return "/"
	}
	return cleaned
}

func selectionRoots(config *types.DataSourceConfig, rootPath string) []string {
	if config == nil || len(config.ResourceIDs) == 0 {
		return []string{rootPath}
	}
	seen := make(map[string]struct{}, len(config.ResourceIDs))
	out := make([]string, 0, len(config.ResourceIDs))
	for _, id := range config.ResourceIDs {
		normalized := normalizeRemotePath(id)
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		out = append(out, normalized)
	}
	if len(out) == 0 {
		return []string{rootPath}
	}
	return out
}

func parseCursor(cursor *types.SyncCursor) *webDAVCursor {
	if cursor == nil || cursor.ConnectorCursor == nil {
		return &webDAVCursor{Files: make(map[string]webDAVCursorEntry)}
	}
	var parsed webDAVCursor
	b, err := json.Marshal(cursor.ConnectorCursor)
	if err != nil || json.Unmarshal(b, &parsed) != nil {
		return &webDAVCursor{Files: make(map[string]webDAVCursorEntry)}
	}
	if parsed.Files == nil {
		parsed.Files = make(map[string]webDAVCursorEntry)
	}
	return &parsed
}

func cursorToMap(cur *webDAVCursor) map[string]interface{} {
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
	rootPath = normalizeRemotePath(rootPath)
	target = normalizeRemotePath(target)
	return target == rootPath || strings.HasPrefix(target, strings.TrimRight(rootPath, "/")+"/")
}
