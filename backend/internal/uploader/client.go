package uploader

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path"
	"strings"
	"time"
)

// Client communicates with the external uploader-service API using an X-API-Key.
type Client struct {
	BaseURL      string
	APIKey       string
	FolderPrefix string
	HTTP         *http.Client
}

// FileRecord mirrors the file metadata returned by uploader-service.
type FileRecord struct {
	ID               string `json:"id"`
	Filename         string `json:"filename"`
	OriginalFilename string `json:"original_filename"`
	MimeType         string `json:"mime_type"`
	SizeBytes        int64  `json:"size_bytes"`
	StorageProvider  string `json:"storage_provider"`
	StoragePath      string `json:"storage_path"`
	Status           string `json:"status"`
}

// ChunkedInitResponse mirrors the response from /api/v1/files/chunked/init.
type ChunkedInitResponse struct {
	UploadID              string `json:"upload_id"`
	ChunkSizeBytes        int64  `json:"chunk_size_bytes"`
	ChunkedThresholdBytes int64  `json:"chunked_threshold_bytes"`
	TotalChunks           int    `json:"total_chunks"`
}

// ErrNotFound is returned when uploader-service responds with 404.
var ErrNotFound = errors.New("file not found in uploader-service")

// ErrOutsidePrefix is returned when an operation targets a path outside UPLOADER_FOLDER_PREFIX.
var ErrOutsidePrefix = errors.New("file is outside configured UPLOADER_FOLDER_PREFIX")

type apiEnvelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// NewClient creates an uploader-service client. Returns nil if baseURL or apiKey is empty.
func NewClient(baseURL, apiKey, folderPrefix string) *Client {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	apiKey = strings.TrimSpace(apiKey)
	if baseURL == "" || apiKey == "" {
		return nil
	}
	transport := &http.Transport{
		MaxIdleConns:        32,
		MaxIdleConnsPerHost: 16,
		IdleConnTimeout:     90 * time.Second,
	}
	return &Client{
		BaseURL:      baseURL,
		APIKey:       apiKey,
		FolderPrefix: strings.Trim(folderPrefix, "/"),
		HTTP:         &http.Client{Timeout: 5 * time.Minute, Transport: transport},
	}
}

var defaultHTTPClient = &http.Client{
	Timeout: 5 * time.Minute,
	Transport: &http.Transport{
		MaxIdleConns:        32,
		MaxIdleConnsPerHost: 16,
		IdleConnTimeout:     90 * time.Second,
	},
}

func (c *Client) httpClient() *http.Client {
	if c != nil && c.HTTP != nil {
		return c.HTTP
	}
	return defaultHTTPClient
}

// Ping checks uploader-service health via GET /health.
func (c *Client) Ping(ctx context.Context) error {
	if c == nil || c.BaseURL == "" {
		return errors.New("uploader-service is not configured")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/health", nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("uploader-service health check returned HTTP %d", resp.StatusCode)
	}
	return nil
}

// FolderPath joins the configured FolderPrefix with the relative sub-folder.
func (c *Client) FolderPath(parts ...string) string {
	clean := make([]string, 0, len(parts)+1)
	if c != nil && c.FolderPrefix != "" {
		clean = append(clean, c.FolderPrefix)
	}
	for _, p := range parts {
		p = strings.Trim(p, "/")
		if p != "" {
			clean = append(clean, p)
		}
	}
	return path.Join(clean...)
}

func (c *Client) newRequest(ctx context.Context, method, endpoint string, body io.Reader) (*http.Request, error) {
	if c == nil || c.BaseURL == "" || c.APIKey == "" {
		return nil, errors.New("uploader-service is not configured")
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+endpoint, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", c.APIKey)
	return req, nil
}

func decodeEnvelope(resp *http.Response, out any) error {
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("read uploader-service response: %w", err)
	}
	var env apiEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		if resp.StatusCode >= 400 {
			return fmt.Errorf("uploader-service HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
		}
		return fmt.Errorf("decode uploader-service response: %w", err)
	}
	if !env.Success || resp.StatusCode >= 400 {
		msg := fmt.Sprintf("uploader-service HTTP %d", resp.StatusCode)
		if env.Error != nil && env.Error.Message != "" {
			msg = fmt.Sprintf("uploader-service (%s): %s", env.Error.Code, env.Error.Message)
		}
		if resp.StatusCode == http.StatusNotFound {
			return fmt.Errorf("%w: %s", ErrNotFound, msg)
		}
		return errors.New(msg)
	}
	if out != nil && len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, out); err != nil {
			return fmt.Errorf("decode uploader-service data: %w", err)
		}
	}
	return nil
}

func cleanFolderPath(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", nil
	}
	if strings.HasPrefix(p, "/") || strings.Contains(p, "\\") {
		return "", errors.New("folder path must be relative and use forward slashes")
	}
	for seg := range strings.SplitSeq(p, "/") {
		if seg == "." || seg == ".." {
			return "", errors.New("folder path cannot contain '.' or '..' segments")
		}
	}
	return strings.Trim(path.Clean(p), "/"), nil
}

func (c *Client) resolveFolderPath(folderPath string) (string, error) {
	if c == nil || c.FolderPrefix == "" {
		return "", errors.New("UPLOADER_FOLDER_PREFIX is required")
	}
	prefix, err := cleanFolderPath(c.FolderPrefix)
	if err != nil || prefix == "" {
		return "", errors.New("invalid UPLOADER_FOLDER_PREFIX")
	}
	if strings.TrimSpace(folderPath) == "" {
		return prefix, nil
	}
	clean, err := cleanFolderPath(folderPath)
	if err != nil {
		return "", err
	}
	if clean != prefix && !strings.HasPrefix(clean, prefix+"/") {
		return "", fmt.Errorf("%w: %q", ErrOutsidePrefix, clean)
	}
	return clean, nil
}

func (c *Client) isPathInPrefix(storagePath string) bool {
	if c == nil || c.FolderPrefix == "" {
		return false
	}
	prefix, err := cleanFolderPath(c.FolderPrefix)
	if err != nil || prefix == "" {
		return false
	}
	p := strings.TrimPrefix(strings.TrimSpace(storagePath), "/")
	if strings.HasPrefix(p, prefix+"/") || p == prefix {
		return true
	}
	// uploader-service stores keys under tenants/<company_slug>/<folder_prefix>/...
	if strings.HasPrefix(p, "tenants/") {
		parts := strings.SplitN(p, "/", 3)
		if len(parts) == 3 {
			return parts[2] == prefix || strings.HasPrefix(parts[2], prefix+"/")
		}
	}
	return false
}

// GetFile fetches metadata for a file from GET /api/v1/files/:id.
func (c *Client) GetFile(ctx context.Context, fileID string) (FileRecord, error) {
	endpoint := fmt.Sprintf("/api/v1/files/%s", url.PathEscape(fileID))
	req, err := c.newRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return FileRecord{}, err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return FileRecord{}, err
	}
	defer resp.Body.Close()

	var rec FileRecord
	if err := decodeEnvelope(resp, &rec); err != nil {
		return FileRecord{}, err
	}
	return rec, nil
}

// Upload streams a single file to POST /api/v1/files/upload without buffering the whole file in memory.
func (c *Client) Upload(ctx context.Context, folderPath, fileName, contentType string, r io.Reader) (FileRecord, error) {
	if c == nil || c.BaseURL == "" || c.APIKey == "" {
		return FileRecord{}, errors.New("uploader-service is not configured")
	}
	resolvedFolder, err := c.resolveFolderPath(folderPath)
	if err != nil {
		return FileRecord{}, err
	}
	folderPath = resolvedFolder
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	go func() {
		defer pw.Close()
		defer mw.Close()
		if folderPath != "" {
			if err := mw.WriteField("folder_path", folderPath); err != nil {
				_ = pw.CloseWithError(err)
				return
			}
		}
		h := make(textproto.MIMEHeader)
		safeName := strings.NewReplacer(`"`, "_", "\r", "", "\n", "").Replace(path.Base(fileName))
		if safeName == "" || safeName == "." {
			safeName = "file"
		}
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, safeName))
		if ct := strings.TrimSpace(contentType); ct != "" {
			h.Set("Content-Type", ct)
		} else {
			h.Set("Content-Type", "application/octet-stream")
		}
		part, err := mw.CreatePart(h)
		if err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		if _, err := io.Copy(part, r); err != nil {
			_ = pw.CloseWithError(err)
			return
		}
	}()

	req, err := c.newRequest(ctx, http.MethodPost, "/api/v1/files/upload", pr)
	if err != nil {
		return FileRecord{}, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return FileRecord{}, err
	}
	defer resp.Body.Close()

	var rec FileRecord
	if err := decodeEnvelope(resp, &rec); err != nil {
		return FileRecord{}, err
	}
	return rec, nil
}

// InitChunkedUpload initializes a staged chunked upload session on uploader-service.
func (c *Client) InitChunkedUpload(ctx context.Context, folderPath, fileName, contentType string, sizeBytes int64, totalChunks int) (ChunkedInitResponse, error) {
	resolvedFolder, err := c.resolveFolderPath(folderPath)
	if err != nil {
		return ChunkedInitResponse{}, err
	}
	payload := map[string]any{
		"filename":     fileName,
		"size_bytes":   sizeBytes,
		"mime_type":    contentType,
		"folder_path":  resolvedFolder,
		"total_chunks": totalChunks,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return ChunkedInitResponse{}, err
	}
	req, err := c.newRequest(ctx, http.MethodPost, "/api/v1/files/chunked/init", bytes.NewReader(body))
	if err != nil {
		return ChunkedInitResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return ChunkedInitResponse{}, err
	}
	defer resp.Body.Close()

	var out ChunkedInitResponse
	if err := decodeEnvelope(resp, &out); err != nil {
		return ChunkedInitResponse{}, err
	}
	return out, nil
}

// UploadChunk streams a single 0-based chunk to PUT /api/v1/files/chunked/:id/chunks/:index.
func (c *Client) UploadChunk(ctx context.Context, uploadID string, index int, r io.Reader, contentLength int64) error {
	endpoint := fmt.Sprintf("/api/v1/files/chunked/%s/chunks/%d", url.PathEscape(uploadID), index)
	req, err := c.newRequest(ctx, http.MethodPut, endpoint, r)
	if err != nil {
		return err
	}
	if contentLength > 0 {
		req.ContentLength = contentLength
	}
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decodeEnvelope(resp, nil)
}

// CompleteChunkedUpload finalizes a chunked upload and returns the resulting FileRecord.
func (c *Client) CompleteChunkedUpload(ctx context.Context, uploadID string) (FileRecord, error) {
	endpoint := fmt.Sprintf("/api/v1/files/chunked/%s/complete", url.PathEscape(uploadID))
	req, err := c.newRequest(ctx, http.MethodPost, endpoint, nil)
	if err != nil {
		return FileRecord{}, err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return FileRecord{}, err
	}
	defer resp.Body.Close()

	var rec FileRecord
	if err := decodeEnvelope(resp, &rec); err != nil {
		return FileRecord{}, err
	}
	return rec, nil
}

// AbortChunkedUpload cancels an in-progress chunked upload on uploader-service.
func (c *Client) AbortChunkedUpload(ctx context.Context, uploadID string) error {
	endpoint := fmt.Sprintf("/api/v1/files/chunked/%s", url.PathEscape(uploadID))
	req, err := c.newRequest(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decodeEnvelope(resp, nil)
}

// Download opens a stream from GET /api/v1/files/:id/download after verifying the file is inside UPLOADER_FOLDER_PREFIX.
// Caller must close the returned ReadCloser.
func (c *Client) Download(ctx context.Context, fileID string) (io.ReadCloser, string, int64, string, error) {
	rec, err := c.GetFile(ctx, fileID)
	if err != nil {
		return nil, "", 0, "", err
	}
	if !c.isPathInPrefix(rec.StoragePath) {
		return nil, "", 0, "", fmt.Errorf("%w: %q", ErrOutsidePrefix, rec.StoragePath)
	}
	endpoint := fmt.Sprintf("/api/v1/files/%s/download", url.PathEscape(fileID))
	req, err := c.newRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, "", 0, "", err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, "", 0, "", err
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		return nil, "", 0, "", decodeEnvelope(resp, nil)
	}
	return resp.Body, resp.Header.Get("Content-Type"), resp.ContentLength, resp.Header.Get("Content-Disposition"), nil
}

// Delete removes a file from uploader-service via DELETE /api/v1/files/:id after verifying it is inside UPLOADER_FOLDER_PREFIX.
func (c *Client) Delete(ctx context.Context, fileID string) error {
	rec, err := c.GetFile(ctx, fileID)
	if err != nil {
		return err
	}
	if !c.isPathInPrefix(rec.StoragePath) {
		return fmt.Errorf("%w: %q", ErrOutsidePrefix, rec.StoragePath)
	}
	endpoint := fmt.Sprintf("/api/v1/files/%s", url.PathEscape(fileID))
	req, err := c.newRequest(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decodeEnvelope(resp, nil)
}
