package localfolder

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
)

var _ datasource.Connector = (*Connector)(nil)

type Connector struct{}

func NewConnector() *Connector { return &Connector{} }

func (c *Connector) Type() string { return types.ConnectorTypeLocalFolder }

func (c *Connector) Validate(ctx context.Context, config *types.DataSourceConfig) error {
	cfg, err := parseConfig(config)
	if err != nil {
		return err
	}
	info, err := os.Stat(cfg.LocalPath)
	if err != nil {
		return fmt.Errorf("stat local path: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: local_path must be a directory", datasource.ErrInvalidConfig)
	}
	if !isPathAllowed(cfg.LocalPath, allowedRoots()) {
		return fmt.Errorf("%w: local_path is outside allowed roots", datasource.ErrInvalidConfig)
	}
	entries, err := os.ReadDir(cfg.LocalPath)
	if err != nil {
		return fmt.Errorf("read local path: %w", err)
	}
	logger.Infof(ctx, "[LocalFolder] validated %s (%d entries)", cfg.LocalPath, len(entries))
	return nil
}

func (c *Connector) ListResources(
	ctx context.Context, config *types.DataSourceConfig, parentID string,
) ([]types.Resource, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, err
	}
	if parentID == "" {
		root, err := c.resourceForPath(cfg.LocalPath, "")
		if err != nil {
			return nil, err
		}
		return []types.Resource{root}, nil
	}
	parentPath, err := normalizeLocalPath(parentID)
	if err != nil {
		return nil, err
	}
	if !withinRoot(cfg.LocalPath, parentPath) {
		return nil, datasource.ErrResourceNotFound
	}
	children, err := os.ReadDir(parentPath)
	if err != nil {
		return nil, err
	}
	resources := make([]types.Resource, 0, len(children))
	for _, entry := range children {
		if !entry.IsDir() || shouldIgnoreDir(entry.Name()) {
			continue
		}
		childPath := filepath.Join(parentPath, entry.Name())
		resource, err := c.resourceForPath(childPath, parentPath)
		if err != nil {
			return nil, err
		}
		resources = append(resources, resource)
	}
	return resources, nil
}

func (c *Connector) ResolveResourceAncestors(
	ctx context.Context, config *types.DataSourceConfig, resourceIDs []string,
) ([]string, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, err
	}
	_ = ctx
	seen := make(map[string]struct{})
	ancestors := make([]string, 0, len(resourceIDs))
	for _, rawID := range resourceIDs {
		id, err := normalizeLocalPath(rawID)
		if err != nil || !withinRoot(cfg.LocalPath, id) || id == cfg.LocalPath {
			continue
		}
		for cur := filepath.Dir(id); withinRoot(cfg.LocalPath, cur); cur = filepath.Dir(cur) {
			if _, ok := seen[cur]; !ok {
				seen[cur] = struct{}{}
				ancestors = append(ancestors, cur)
			}
			if cur == cfg.LocalPath {
				break
			}
		}
	}
	return ancestors, nil
}

func (c *Connector) FetchAll(
	ctx context.Context, config *types.DataSourceConfig, resourceIDs []string,
) ([]types.FetchedItem, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, err
	}
	roots := selectionRoots(&types.DataSourceConfig{ResourceIDs: resourceIDs}, cfg.LocalPath)
	return c.fetch(ctx, cfg, roots, nil)
}

func (c *Connector) FetchIncremental(
	ctx context.Context, config *types.DataSourceConfig, cursor *types.SyncCursor,
) ([]types.FetchedItem, *types.SyncCursor, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, nil, err
	}
	roots := selectionRoots(config, cfg.LocalPath)
	prev := parseCursor(cursor)
	items, next, err := c.fetchIncremental(ctx, cfg, roots, prev)
	return items, &types.SyncCursor{
		LastSyncTime:    next.LastSyncTime,
		ConnectorCursor: cursorToMap(next),
	}, err
}

type fileEntry struct {
	absPath      string
	resourceRoot string
	modUnixNano  int64
	size         int64
	updatedAt    time.Time
}

func (c *Connector) fetch(ctx context.Context, cfg *Config, roots []string, prev *localCursor) ([]types.FetchedItem, error) {
	items := make([]types.FetchedItem, 0)
	warnings := make([]string, 0)
	successRoots := 0
	for _, root := range roots {
		entries, err := c.scanRoot(root)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", root, err))
			continue
		}
		successRoots++
		for _, entry := range entries {
			item, readErr := c.readItem(entry, cfg)
			if readErr != nil {
				warnings = append(warnings, fmt.Sprintf("%s: %v", entry.absPath, readErr))
				continue
			}
			items = append(items, item)
		}
	}
	if len(warnings) > 0 {
		if successRoots == 0 {
			return nil, fmt.Errorf("all selected folders failed: %s", strings.Join(warnings, "; "))
		}
		return items, &datasource.PartialFetchError{Details: warnings}
	}
	_ = prev
	return items, nil
}

func (c *Connector) fetchIncremental(
	ctx context.Context, cfg *Config, roots []string, prev *localCursor,
) ([]types.FetchedItem, *localCursor, error) {
	items := make([]types.FetchedItem, 0)
	warnings := make([]string, 0)
	next := &localCursor{
		LastSyncTime: time.Now().UTC(),
		Files:        make(map[string]localCursorEntry),
	}
	successRoots := 0

	for _, root := range roots {
		entries, err := c.scanRoot(root)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", root, err))
			for path, state := range prev.Files {
				if state.ResourceRoot == root {
					next.Files[path] = state
				}
			}
			continue
		}
		successRoots++
		current := make(map[string]struct{}, len(entries))
		for _, entry := range entries {
			current[entry.absPath] = struct{}{}
			state := localCursorEntry{
				ResourceRoot: entry.resourceRoot,
				ModUnixNano:  entry.modUnixNano,
				Size:         entry.size,
			}
			prevState, existed := prev.Files[entry.absPath]
			if existed && prevState.ModUnixNano == state.ModUnixNano && prevState.Size == state.Size {
				next.Files[entry.absPath] = state
				continue
			}
			item, readErr := c.readItem(entry, cfg)
			if readErr != nil {
				warnings = append(warnings, fmt.Sprintf("%s: %v", entry.absPath, readErr))
				if existed {
					next.Files[entry.absPath] = prevState
				}
				continue
			}
			items = append(items, item)
			next.Files[entry.absPath] = state
		}
		for path, prevState := range prev.Files {
			if prevState.ResourceRoot != root {
				continue
			}
			if _, ok := current[path]; ok {
				continue
			}
			items = append(items, types.FetchedItem{
				ExternalID:       localExternalID(path),
				Title:            filepath.Base(path),
				FileName:         filepath.Base(path),
				UpdatedAt:        time.Now().UTC(),
				IsDeleted:        true,
				SourceResourceID: root,
				Metadata: map[string]string{
					"channel":       types.ConnectorTypeLocalFolder,
					"source_path":   path,
					"resource_root": root,
				},
			})
		}
	}

	if len(warnings) > 0 {
		if successRoots == 0 {
			return nil, next, fmt.Errorf("all selected folders failed: %s", strings.Join(warnings, "; "))
		}
		return items, next, &datasource.PartialFetchError{Details: warnings}
	}
	_ = ctx
	return items, next, nil
}

func (c *Connector) scanRoot(root string) ([]fileEntry, error) {
	entries := make([]fileEntry, 0)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && shouldIgnoreDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !shouldSyncFile(d.Name()) {
			return nil
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			return infoErr
		}
		entries = append(entries, fileEntry{
			absPath:      path,
			resourceRoot: root,
			modUnixNano:  info.ModTime().UTC().UnixNano(),
			size:         info.Size(),
			updatedAt:    info.ModTime().UTC(),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entries, nil
}

func (c *Connector) readItem(entry fileEntry, cfg *Config) (types.FetchedItem, error) {
	maxBytes := int64(cfg.MaxFileSizeMB) * 1024 * 1024
	if entry.size > maxBytes {
		return types.FetchedItem{}, fmt.Errorf("file exceeds size limit (%d MB)", cfg.MaxFileSizeMB)
	}
	content, err := os.ReadFile(entry.absPath)
	if err != nil {
		return types.FetchedItem{}, err
	}
	return types.FetchedItem{
		ExternalID:       localExternalID(entry.absPath),
		Title:            trimExtension(filepath.Base(entry.absPath)),
		Content:          content,
		ContentType:      contentTypeByExt(entry.absPath),
		FileName:         filepath.Base(entry.absPath),
		UpdatedAt:        entry.updatedAt,
		SourceResourceID: entry.resourceRoot,
		Metadata: map[string]string{
			"channel":       types.ConnectorTypeLocalFolder,
			"source_path":   entry.absPath,
			"resource_root": entry.resourceRoot,
		},
	}, nil
}

func (c *Connector) resourceForPath(path string, parent string) (types.Resource, error) {
	info, err := os.Stat(path)
	if err != nil {
		return types.Resource{}, err
	}
	name := filepath.Base(path)
	if name == "." || name == string(filepath.Separator) || name == "" {
		name = path
	}
	return types.Resource{
		ExternalID:  path,
		Name:        name,
		Type:        "directory",
		ModifiedAt:  info.ModTime().UTC(),
		ParentID:    parent,
		HasChildren: hasChildDirectory(path),
		Metadata: map[string]interface{}{
			"path": path,
		},
	}, nil
}

func hasChildDirectory(path string) bool {
	entries, err := os.ReadDir(path)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if entry.IsDir() && !shouldIgnoreDir(entry.Name()) {
			return true
		}
	}
	return false
}

func shouldIgnoreDir(name string) bool {
	_, ignored := ignoredDirNames[strings.ToLower(name)]
	return ignored
}

func shouldSyncFile(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	_, ok := supportedExtensions[ext]
	return ok
}

func contentTypeByExt(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md":
		return "text/markdown"
	case ".txt":
		return "text/plain"
	case ".pdf":
		return "application/pdf"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".pptx":
		return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".mp3":
		return "audio/mpeg"
	case ".wav":
		return "audio/wav"
	default:
		return "application/octet-stream"
	}
}

func trimExtension(name string) string {
	ext := filepath.Ext(name)
	return strings.TrimSuffix(name, ext)
}

func localExternalID(path string) string {
	return "local-folder:" + filepath.ToSlash(path)
}
