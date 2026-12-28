package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"anesidora-go/src/config"
	"anesidora-go/src/store"
)

const apiBase = "https://api.telegram.org"

var ErrNotConfigured = errors.New("telegram storage credentials are not configured")

// Client talks to the Telegram Bot API, which stores the actual file bytes.
type Client struct {
	token  string
	chatID string
	http   *http.Client
}

func New(cfg config.Config) *Client {
	return &Client{
		token:  cfg.TelegramToken,
		chatID: cfg.TelegramChat,
		http: &http.Client{
			Transport: &http.Transport{ResponseHeaderTimeout: 60 * time.Second},
		},
	}
}

func (c *Client) Ready() bool {
	return c.token != "" && c.chatID != ""
}

// safeErr removes the bot token from network errors, which include the request URL.
func (c *Client) safeErr(err error) error {
	if err == nil {
		return nil
	}
	msg := strings.ReplaceAll(err.Error(), "/bot"+c.token, "/bot<redacted>")
	msg = strings.ReplaceAll(msg, url.QueryEscape(c.token), "<redacted>")
	return errors.New(msg)
}

type apiResponse struct {
	OK          bool            `json:"ok"`
	Description string          `json:"description"`
	Result      json.RawMessage `json:"result"`
}

// SendDocument uploads a document to the configured Telegram chat and returns its file_id.
// The multipart body is staged in a temporary file so uploads do not sit in RAM
// and Telegram receives a request with a known Content-Length.
func (c *Client) SendDocument(ctx context.Context, filename, caption string, src io.Reader) (string, error) {
	if !c.Ready() {
		return "", ErrNotConfigured
	}

	temp, err := os.CreateTemp("", "anesidora-tg-*.part")
	if err != nil {
		return "", fmt.Errorf("create staging file: %w", err)
	}
	defer os.Remove(temp.Name())

	writer := multipart.NewWriter(temp)
	if err := writer.WriteField("chat_id", c.chatID); err != nil {
		temp.Close()
		return "", err
	}
	if caption != "" {
		if err := writer.WriteField("caption", caption); err != nil {
			temp.Close()
			return "", err
		}
	}
	part, err := writer.CreateFormFile("document", filename)
	if err != nil {
		temp.Close()
		return "", err
	}
	if _, err := io.Copy(part, src); err != nil {
		temp.Close()
		return "", fmt.Errorf("read upload: %w", err)
	}
	if err := writer.Close(); err != nil {
		temp.Close()
		return "", err
	}
	if _, err := temp.Seek(0, io.SeekStart); err != nil {
		temp.Close()
		return "", err
	}
	defer temp.Close()

	endpoint := fmt.Sprintf("%s/bot%s/sendDocument", apiBase, url.PathEscape(c.token))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, temp)
	if err != nil {
		return "", c.safeErr(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("telegram request: %w", c.safeErr(err))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	var api apiResponse
	if err := json.Unmarshal(body, &api); err != nil {
		return "", fmt.Errorf("telegram response: %w", err)
	}
	if resp.StatusCode != http.StatusOK || !api.OK {
		return "", fmt.Errorf("telegram rejected upload: %s", sanitizeDescription(api.Description, resp.StatusCode))
	}

	var result struct {
		Document struct {
			FileID string `json:"file_id"`
		} `json:"document"`
	}
	if err := json.Unmarshal(api.Result, &result); err != nil {
		return "", fmt.Errorf("parse telegram document: %w", err)
	}
	if result.Document.FileID == "" {
		return "", errors.New("telegram did not return a file_id")
	}
	return result.Document.FileID, nil
}

// GetFilePath resolves a file_id into the temporary path used by the file API.
func (c *Client) GetFilePath(ctx context.Context, fileID string) (string, error) {
	if !c.Ready() {
		return "", ErrNotConfigured
	}
	endpoint := fmt.Sprintf("%s/bot%s/getFile?file_id=%s", apiBase, url.PathEscape(c.token), url.QueryEscape(fileID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", c.safeErr(err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("telegram request: %w", c.safeErr(err))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	var api apiResponse
	if err := json.Unmarshal(body, &api); err != nil {
		return "", fmt.Errorf("telegram response: %w", err)
	}
	if resp.StatusCode != http.StatusOK || !api.OK {
		return "", fmt.Errorf("telegram getFile failed: %s", sanitizeDescription(api.Description, resp.StatusCode))
	}
	var result struct {
		FilePath string `json:"file_path"`
	}
	if err := json.Unmarshal(api.Result, &result); err != nil {
		return "", err
	}
	if result.FilePath == "" {
		return "", errors.New("telegram did not return a file_path")
	}
	return result.FilePath, nil
}

// StreamChunks proxies a chunked file from Telegram to the browser in order.
// The bot token is never exposed to the client.
func (c *Client) StreamChunks(ctx context.Context, w http.ResponseWriter, chunks []store.FileChunk, filename, mimeType string, totalSize int64) error {
	if len(chunks) == 0 {
		return errors.New("file has no stored chunks")
	}
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if totalSize > 0 {
		w.Header().Set("Content-Length", fmt.Sprint(totalSize))
	}

	for _, chunk := range chunks {
		if err := c.streamOne(ctx, w, chunk.FileID); err != nil {
			return fmt.Errorf("chunk %d: %w", chunk.Index, err)
		}
		// Flush when supported so large downloads start promptly.
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}
	return nil
}

func (c *Client) streamOne(ctx context.Context, w io.Writer, fileID string) error {
	filePath, err := c.GetFilePath(ctx, fileID)
	if err != nil {
		return err
	}
	fileURL := fmt.Sprintf("%s/file/bot%s/%s", apiBase, url.PathEscape(c.token), strings.TrimPrefix(filePath, "/"))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fileURL, nil)
	if err != nil {
		return c.safeErr(err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("telegram download: %w", c.safeErr(err))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram download returned status %d", resp.StatusCode)
	}
	_, err = io.Copy(w, resp.Body)
	return err
}

var tokenPattern = regexp.MustCompile(`\d{6,}:AA[A-Za-z0-9_-]+`)

func sanitizeDescription(description string, status int) string {
	// Never echo a bot token or API URL back to clients.
	if description == "" {
		return fmt.Sprintf("HTTP %d", status)
	}
	description = tokenPattern.ReplaceAllString(description, "[redacted]")
	if len(description) > 240 {
		description = description[:240]
	}
	return description
}
