package devops

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"devops/internal/auth"
	"devops/internal/config"
)

// Service wraps the Azure DevOps REST API.
type Service struct {
	cfg    *config.Config
	client *http.Client
	auth   auth.Provider
}

func NewService(cfg *config.Config, authProvider auth.Provider) *Service {
	return &Service{cfg: cfg, client: &http.Client{}, auth: authProvider}
}

// AuthMode returns "pat" or "oauth" depending on which strategy is active.
func (s *Service) AuthMode() string { return s.auth.Mode() }

// PatchOp is a JSON Patch document operation.
type PatchOp struct {
	Op    string      `json:"op"`
	Path  string      `json:"path"`
	Value interface{} `json:"value"`
}

func patchAdd(path string, value interface{}) PatchOp {
	return PatchOp{Op: "add", Path: path, Value: value}
}

func patchReplace(path string, value interface{}) PatchOp {
	return PatchOp{Op: "replace", Path: path, Value: value}
}

func (s *Service) doRequest(method, rawURL string, body []byte, contentType string) ([]byte, http.Header, error) {
	var r io.Reader
	if body != nil {
		r = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, rawURL, r)
	if err != nil {
		return nil, nil, err
	}
	authHdr, err := s.auth.Header(context.Background())
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Authorization", authHdr)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.Header, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, resp.Header, fmt.Errorf("API request failed (%d %s): %s",
			resp.StatusCode, resp.Status, string(respBody))
	}
	return respBody, resp.Header, nil
}

func (s *Service) get(rawURL string) ([]byte, error) {
	b, _, err := s.doRequest("GET", rawURL, nil, "")
	return b, err
}

func (s *Service) getWithHeaders(rawURL string) ([]byte, http.Header, error) {
	return s.doRequest("GET", rawURL, nil, "")
}

func (s *Service) postJSON(rawURL string, v interface{}) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	b, _, err := s.doRequest("POST", rawURL, data, "application/json")
	return b, err
}

// postPatchDoc sends a POST with application/json-patch+json (used for work item creation).
func (s *Service) postPatchDoc(rawURL string, v interface{}) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	b, _, err := s.doRequest("POST", rawURL, data, "application/json-patch+json")
	return b, err
}

// updatePatchDoc sends a PATCH with application/json-patch+json (used for work item updates).
func (s *Service) updatePatchDoc(rawURL string, v interface{}) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	b, _, err := s.doRequest("PATCH", rawURL, data, "application/json-patch+json")
	return b, err
}

func (s *Service) putJSON(rawURL string, v interface{}, extraHeaders map[string]string) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("PUT", rawURL, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	authHdr, err := s.auth.Header(context.Background())
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", authHdr)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API request failed (%d %s): %s",
			resp.StatusCode, resp.Status, string(respBody))
	}
	return respBody, nil
}

func (s *Service) deleteReq(rawURL string) ([]byte, error) {
	b, _, err := s.doRequest("DELETE", rawURL, nil, "")
	return b, err
}

func (s *Service) postBytes(rawURL string, data []byte, contentType string) ([]byte, error) {
	b, _, err := s.doRequest("POST", rawURL, data, contentType)
	return b, err
}

// URL helpers

func (s *Service) apiURL(path string) string     { return s.cfg.BaseURL() + path }
func (s *Service) wikiAPIURL(path string) string { return s.cfg.WikiBaseURL() + path }
func (s *Service) orgAPIURL(path string) string  { return s.cfg.OrgBaseURL() + path }

func (s *Service) searchAPIURL(path string) string {
	proj := s.cfg.WikiProject
	if proj == "" {
		proj = s.cfg.Project
	}
	return fmt.Sprintf("https://almsearch.dev.azure.com/%s/%s/_apis%s",
		s.cfg.Organization, proj, path)
}

func withParams(baseURL string, params map[string]string) string {
	u, err := url.Parse(baseURL)
	if err != nil {
		return baseURL
	}
	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func prettyJSON(data []byte) (string, error) {
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return string(data), nil
	}
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return string(data), nil
	}
	return string(out), nil
}

func toJSON(v interface{}) (string, error) {
	out, err := json.MarshalIndent(v, "", "  ")
	return string(out), err
}

func escapeSingle(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// ParsePriority converts "1"/"one"/etc to an int.
func ParsePriority(s string) (int, error) {
	switch strings.ToLower(s) {
	case "1", "one":
		return 1, nil
	case "2", "two":
		return 2, nil
	case "3", "three":
		return 3, nil
	case "4", "four":
		return 4, nil
	}
	return 0, fmt.Errorf("unknown priority: %s. Use: 1, 2, 3, 4", s)
}

// ParseSeverity converts severity label to Azure DevOps API string.
func ParseSeverity(s string) (string, error) {
	switch strings.ToLower(s) {
	case "critical":
		return "1 - Critical", nil
	case "high":
		return "2 - High", nil
	case "medium":
		return "3 - Medium", nil
	case "low":
		return "4 - Low", nil
	}
	return "", fmt.Errorf("unknown severity: %s. Use: critical, high, medium, low", s)
}
