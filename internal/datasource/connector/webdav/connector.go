package webdav

import (
	"context"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
)

var _ datasource.Connector = (*Connector)(nil)

type Connector struct{}

func NewConnector() *Connector { return &Connector{} }

func (c *Connector) Type() string { return types.ConnectorTypeWebDAV }

func (c *Connector) Validate(ctx context.Context, config *types.DataSourceConfig) error {
	cfg, err := parseConfig(config)
	if err != nil {
		return err
	}
	cli, err := newClient(cfg)
	if err != nil {
		return err
	}
	items, err := cli.propfind(ctx, cfg.RootPath, 0)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return fmt.Errorf("%w: root path not found", datasource.ErrResourceNotFound)
	}
	logger.Infof(ctx, "[WebDAV] validated %s%s", cfg.BaseURL, cfg.RootPath)
	return nil
}

func (c *Connector) ListResources(
	ctx context.Context, config *types.DataSourceConfig, parentID string,
) ([]types.Resource, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, err
	}
	cli, err := newClient(cfg)
	if err != nil {
		return nil, err
	}
	if parentID == "" {
		rootRes, err := c.resourceForPath(ctx, cli, cfg.RootPath, "")
		if err != nil {
			return nil, err
		}
		return []types.Resource{rootRes}, nil
	}
	parent := normalizeRemotePath(parentID)
	if !withinRoot(cfg.RootPath, parent) {
		return nil, datasource.ErrResourceNotFound
	}
	items, err := cli.propfind(ctx, parent, 1)
	if err != nil {
		return nil, err
	}
	out := make([]types.Resource, 0, len(items))
	for _, item := range items {
		if item.Path == parent || !item.IsCollection {
			continue
		}
		out = append(out, c.resourceFromProp(item, parent))
	}
	return out, nil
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
	out := make([]string, 0, len(resourceIDs))
	for _, id := range resourceIDs {
		cur := normalizeRemotePath(id)
		if !withinRoot(cfg.RootPath, cur) || cur == cfg.RootPath {
			continue
		}
		for cur = path.Dir(cur); withinRoot(cfg.RootPath, cur); cur = path.Dir(cur) {
			if _, ok := seen[cur]; !ok {
				seen[cur] = struct{}{}
				out = append(out, cur)
			}
			if cur == cfg.RootPath {
				break
			}
		}
	}
	return out, nil
}

func (c *Connector) FetchAll(
	ctx context.Context, config *types.DataSourceConfig, resourceIDs []string,
) ([]types.FetchedItem, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, err
	}
	cli, err := newClient(cfg)
	if err != nil {
		return nil, err
	}
	roots := selectionRoots(&types.DataSourceConfig{ResourceIDs: resourceIDs}, cfg.RootPath)
	return c.fetch(ctx, cli, cfg, roots)
}

func (c *Connector) FetchIncremental(
	ctx context.Context, config *types.DataSourceConfig, cursor *types.SyncCursor,
) ([]types.FetchedItem, *types.SyncCursor, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, nil, err
	}
	cli, err := newClient(cfg)
	if err != nil {
		return nil, nil, err
	}
	roots := selectionRoots(config, cfg.RootPath)
	prev := parseCursor(cursor)
	items, next, err := c.fetchIncremental(ctx, cli, cfg, roots, prev)
	return items, &types.SyncCursor{
		LastSyncTime:    next.LastSyncTime,
		ConnectorCursor: cursorToMap(next),
	}, err
}

type remoteFile struct {
	path          string
	resourceRoot  string
	etag          string
	lastModified  string
	contentLength int64
	updatedAt     time.Time
}

func (c *Connector) fetch(
	ctx context.Context, cli *client, cfg *Config, roots []string,
) ([]types.FetchedItem, error) {
	items := make([]types.FetchedItem, 0)
	warnings := make([]string, 0)
	successRoots := 0
	for _, root := range roots {
		files, err := c.scanRoot(ctx, cli, root)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", root, err))
			continue
		}
		successRoots++
		for _, file := range files {
			item, readErr := c.readItem(ctx, cli, cfg, file)
			if readErr != nil {
				warnings = append(warnings, fmt.Sprintf("%s: %v", file.path, readErr))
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
	return items, nil
}

func (c *Connector) fetchIncremental(
	ctx context.Context, cli *client, cfg *Config, roots []string, prev *webDAVCursor,
) ([]types.FetchedItem, *webDAVCursor, error) {
	items := make([]types.FetchedItem, 0)
	warnings := make([]string, 0)
	next := &webDAVCursor{
		LastSyncTime: time.Now().UTC(),
		Files:        make(map[string]webDAVCursorEntry),
	}
	successRoots := 0
	for _, root := range roots {
		files, err := c.scanRoot(ctx, cli, root)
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
		current := make(map[string]struct{}, len(files))
		for _, file := range files {
			current[file.path] = struct{}{}
			state := webDAVCursorEntry{
				ResourceRoot:  file.resourceRoot,
				ETag:          file.etag,
				LastModified:  file.lastModified,
				ContentLength: file.contentLength,
			}
			prevState, existed := prev.Files[file.path]
			if existed && sameState(prevState, state) {
				next.Files[file.path] = state
				continue
			}
			item, readErr := c.readItem(ctx, cli, cfg, file)
			if readErr != nil {
				warnings = append(warnings, fmt.Sprintf("%s: %v", file.path, readErr))
				if existed {
					next.Files[file.path] = prevState
				}
				continue
			}
			items = append(items, item)
			next.Files[file.path] = state
		}
		for filePath, prevState := range prev.Files {
			if prevState.ResourceRoot != root {
				continue
			}
			if _, ok := current[filePath]; ok {
				continue
			}
			items = append(items, types.FetchedItem{
				ExternalID:       webDAVExternalID(filePath),
				Title:            path.Base(filePath),
				FileName:         path.Base(filePath),
				UpdatedAt:        time.Now().UTC(),
				IsDeleted:        true,
				SourceResourceID: root,
				Metadata: map[string]string{
					"channel":       types.ConnectorTypeWebDAV,
					"source_path":   filePath,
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
	return items, next, nil
}

func (c *Connector) scanRoot(ctx context.Context, cli *client, root string) ([]remoteFile, error) {
	queue := []string{root}
	files := make([]remoteFile, 0)
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		items, err := cli.propfind(ctx, current, 1)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			if item.Path == current {
				continue
			}
			if item.IsCollection {
				if shouldIgnoreDir(path.Base(item.Path)) {
					continue
				}
				queue = append(queue, item.Path)
				continue
			}
			if !shouldSyncFile(item.Path) {
				continue
			}
			files = append(files, remoteFile{
				path:          item.Path,
				resourceRoot:  root,
				etag:          item.ETag,
				lastModified:  item.LastModified,
				contentLength: item.ContentLength,
				updatedAt:     parseLastModified(item.LastModified),
			})
		}
	}
	return files, nil
}

func (c *Connector) readItem(
	ctx context.Context, cli *client, cfg *Config, file remoteFile,
) (types.FetchedItem, error) {
	maxBytes := int64(cfg.MaxFileSizeMB) * 1024 * 1024
	if file.contentLength > maxBytes && file.contentLength > 0 {
		return types.FetchedItem{}, fmt.Errorf("file exceeds size limit (%d MB)", cfg.MaxFileSizeMB)
	}
	content, err := cli.readFile(ctx, file.path, maxBytes)
	if err != nil {
		return types.FetchedItem{}, err
	}
	return types.FetchedItem{
		ExternalID:       webDAVExternalID(file.path),
		Title:            trimExtension(path.Base(file.path)),
		Content:          content,
		ContentType:      contentTypeByExt(file.path),
		FileName:         path.Base(file.path),
		UpdatedAt:        file.updatedAt,
		SourceResourceID: file.resourceRoot,
		Metadata: map[string]string{
			"channel":       types.ConnectorTypeWebDAV,
			"source_path":   file.path,
			"resource_root": file.resourceRoot,
			"etag":          file.etag,
		},
	}, nil
}

func (c *Connector) resourceForPath(
	ctx context.Context, cli *client, resourcePath string, parent string,
) (types.Resource, error) {
	items, err := cli.propfind(ctx, resourcePath, 0)
	if err != nil {
		return types.Resource{}, err
	}
	if len(items) == 0 {
		return types.Resource{}, datasource.ErrResourceNotFound
	}
	return c.resourceFromProp(items[0], parent), nil
}

func (c *Connector) resourceFromProp(item propfindResponse, parent string) types.Resource {
	name := item.DisplayName
	if strings.TrimSpace(name) == "" {
		name = path.Base(item.Path)
		if name == "." || name == "/" || name == "" {
			name = item.Path
		}
	}
	return types.Resource{
		ExternalID:  item.Path,
		Name:        name,
		Type:        "directory",
		ParentID:    parent,
		ModifiedAt:  parseLastModified(item.LastModified),
		HasChildren: item.IsCollection,
		Metadata: map[string]interface{}{
			"path": item.Path,
		},
	}
}

func sameState(prev, next webDAVCursorEntry) bool {
	if prev.ETag != "" && next.ETag != "" {
		return prev.ETag == next.ETag
	}
	return prev.LastModified == next.LastModified && prev.ContentLength == next.ContentLength
}

func parseLastModified(raw string) time.Time {
	if strings.TrimSpace(raw) == "" {
		return time.Now().UTC()
	}
	if t, err := time.Parse(time.RFC1123, raw); err == nil {
		return t.UTC()
	}
	if t, err := time.Parse(time.RFC1123Z, raw); err == nil {
		return t.UTC()
	}
	return time.Now().UTC()
}

func shouldIgnoreDir(name string) bool {
	_, ignored := ignoredDirNames[strings.ToLower(name)]
	return ignored
}

func shouldSyncFile(resourcePath string) bool {
	ext := strings.ToLower(path.Ext(resourcePath))
	_, ok := supportedExtensions[ext]
	return ok
}

func contentTypeByExt(resourcePath string) string {
	switch strings.ToLower(path.Ext(resourcePath)) {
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
	ext := path.Ext(name)
	return strings.TrimSuffix(name, ext)
}

func webDAVExternalID(resourcePath string) string {
	return "webdav:" + normalizeRemotePath(resourcePath)
}
