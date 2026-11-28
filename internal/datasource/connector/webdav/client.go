package webdav

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	secutils "github.com/Tencent/WeKnora/internal/utils"
)

const requestTimeout = 20 * time.Second

type client struct {
	baseURL    *url.URL
	httpClient *http.Client
	username   string
	password   string
}

type propfindResponse struct {
	Path          string
	DisplayName   string
	IsCollection  bool
	LastModified  string
	ContentLength int64
	ETag          string
}

type multistatus struct {
	Responses []response `xml:"response"`
}

type response struct {
	Href     string        `xml:"href"`
	Propstat []propstatXML `xml:"propstat"`
}

type propstatXML struct {
	Prop propXML `xml:"prop"`
}

type propXML struct {
	DisplayName    string          `xml:"displayname"`
	GetETag        string          `xml:"getetag"`
	GetLastModifed string          `xml:"getlastmodified"`
	GetContentLen  string          `xml:"getcontentlength"`
	ResourceType   resourceTypeXML `xml:"resourcetype"`
}

type resourceTypeXML struct {
	Collection *struct{} `xml:"collection"`
}

func newClient(cfg *Config) (*client, error) {
	if err := secutils.ValidateURLForSSRF(cfg.BaseURL); err != nil {
		return nil, fmt.Errorf("base_url rejected: %w", err)
	}
	parsed, err := url.Parse(cfg.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base_url: %w", err)
	}
	httpCfg := secutils.DefaultSSRFSafeHTTPClientConfig()
	httpCfg.Timeout = requestTimeout
	return &client{
		baseURL:    parsed,
		httpClient: secutils.NewSSRFSafeHTTPClient(httpCfg),
		username:   cfg.Username,
		password:   cfg.Password,
	}, nil
}

func (c *client) propfind(ctx context.Context, resourcePath string, depth int) ([]propfindResponse, error) {
	reqURL := c.buildURL(resourcePath)
	items, statusCode, body, err := c.propfindOnce(ctx, reqURL, resourcePath, depth)
	if err == nil {
		return items, nil
	}
	normalizedPath := normalizeRemotePath(resourcePath)
	rawPath := strings.TrimSpace(resourcePath)
	if statusCode == http.StatusNotFound && normalizedPath != "/" && !strings.HasSuffix(rawPath, "/") {
		retryURL := c.buildURL(strings.TrimRight(rawPath, "/") + "/")
		items, _, _, retryErr := c.propfindOnce(ctx, retryURL, strings.TrimRight(rawPath, "/")+"/", depth)
		if retryErr == nil {
			return items, nil
		}
	}
	return nil, fmt.Errorf("PROPFIND %s: HTTP %d %s", resourcePath, statusCode, body)
}

func (c *client) propfindOnce(
	ctx context.Context, reqURL string, resourcePath string, depth int,
) ([]propfindResponse, int, string, error) {
	req, err := http.NewRequestWithContext(ctx, "PROPFIND", reqURL, strings.NewReader(`<?xml version="1.0" encoding="utf-8"?>
<d:propfind xmlns:d="DAV:">
  <d:prop>
    <d:displayname />
    <d:getlastmodified />
    <d:getcontentlength />
    <d:getetag />
    <d:resourcetype />
  </d:prop>
</d:propfind>`))
	if err != nil {
		return nil, 0, "", err
	}
	c.applyCommonHeaders(req)
	req.Header.Set("Depth", strconv.Itoa(depth))
	req.Header.Set("Content-Type", "application/xml; charset=utf-8")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusMultiStatus && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, resp.StatusCode, strings.TrimSpace(string(body)), fmt.Errorf("status=%d", resp.StatusCode)
	}

	var payload multistatus
	if err := xml.NewDecoder(io.LimitReader(resp.Body, 10*1024*1024)).Decode(&payload); err != nil {
		return nil, resp.StatusCode, "", fmt.Errorf("decode PROPFIND response: %w", err)
	}

	items := make([]propfindResponse, 0, len(payload.Responses))
	for _, res := range payload.Responses {
		item, ok := c.parseResponse(res)
		if ok {
			items = append(items, item)
		}
	}
	return items, resp.StatusCode, "", nil
}

func (c *client) readFile(ctx context.Context, resourcePath string, maxBytes int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.buildURL(resourcePath), nil)
	if err != nil {
		return nil, err
	}
	c.applyCommonHeaders(req)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("GET %s: HTTP %d", resourcePath, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxBytes))
}

func (c *client) applyCommonHeaders(req *http.Request) {
	req.SetBasicAuth(c.username, c.password)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("User-Agent", "WeKnora-WebDAV/1.0")
}

func (c *client) buildURL(resourcePath string) string {
	rawPath := strings.TrimSpace(resourcePath)
	normalizedPath := normalizeRemotePath(resourcePath)
	out := *c.baseURL
	trimmedPath := strings.TrimPrefix(strings.TrimSuffix(normalizedPath, "/"), "/")
	out.Path = path.Join(c.baseURL.Path, trimmedPath)
	if (normalizedPath == "/" || strings.HasSuffix(rawPath, "/")) && !strings.HasSuffix(out.Path, "/") {
		out.Path += "/"
	}
	return out.String()
}

func (c *client) parseResponse(res response) (propfindResponse, bool) {
	if len(res.Propstat) == 0 {
		return propfindResponse{}, false
	}
	prop := res.Propstat[0].Prop
	href, err := url.Parse(strings.TrimSpace(res.Href))
	if err != nil {
		return propfindResponse{}, false
	}
	decodedPath, err := url.PathUnescape(href.Path)
	if err != nil {
		decodedPath = href.Path
	}
	relPath := strings.TrimPrefix(decodedPath, c.baseURL.Path)
	relPath = normalizeRemotePath(relPath)
	size := int64(0)
	if prop.GetContentLen != "" {
		if parsed, err := strconv.ParseInt(strings.TrimSpace(prop.GetContentLen), 10, 64); err == nil {
			size = parsed
		}
	}
	return propfindResponse{
		Path:          relPath,
		DisplayName:   strings.TrimSpace(prop.DisplayName),
		IsCollection:  prop.ResourceType.Collection != nil,
		LastModified:  strings.TrimSpace(prop.GetLastModifed),
		ContentLength: size,
		ETag:          strings.Trim(strings.TrimSpace(prop.GetETag), `"`),
	}, true
}
