package devops

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var attachmentIDRegex = regexp.MustCompile(`/attachments/([a-f0-9-]+)`)

func (s *Service) GetAttachments(workItemId int) (string, error) {
	workItem, err := s.GetWorkItemById(workItemId)
	if err != nil {
		return "", err
	}

	var wi struct {
		Relations []struct {
			Rel        string `json:"rel"`
			URL        string `json:"url"`
			Attributes struct {
				Name         string `json:"name"`
				ResourceSize *int64 `json:"resourceSize"`
				Comment      string `json:"comment"`
			} `json:"attributes"`
		} `json:"relations"`
	}
	if err := json.Unmarshal([]byte(workItem), &wi); err != nil {
		return "", err
	}

	type attachment struct {
		Name    string `json:"name"`
		ID      string `json:"id"`
		URL     string `json:"url"`
		Size    *int64 `json:"size"`
		Comment string `json:"comment"`
	}

	var results []attachment
	for _, r := range wi.Relations {
		if r.Rel != "AttachedFile" {
			continue
		}
		id := extractAttachmentID(r.URL)
		results = append(results, attachment{
			Name:    r.Attributes.Name,
			ID:      id,
			URL:     r.URL,
			Size:    r.Attributes.ResourceSize,
			Comment: r.Attributes.Comment,
		})
	}
	if results == nil {
		return "[]", nil
	}
	return toJSON(results)
}

func (s *Service) GetAttachmentInfo(workItemId int, attachmentId string) (string, error) {
	attachmentsJSON, err := s.GetAttachments(workItemId)
	if err != nil {
		return "", err
	}

	type attachment struct {
		Name    string `json:"name"`
		ID      string `json:"id"`
		URL     string `json:"url"`
		Size    *int64 `json:"size"`
		Comment string `json:"comment"`
	}
	var attachments []attachment
	if err := json.Unmarshal([]byte(attachmentsJSON), &attachments); err != nil {
		return "", err
	}

	if attachmentId != "" {
		filtered := attachments[:0]
		for _, a := range attachments {
			if a.ID == attachmentId {
				filtered = append(filtered, a)
			}
		}
		attachments = filtered
	}

	type enriched struct {
		Name          string `json:"name"`
		ID            string `json:"id"`
		URL           string `json:"url"`
		SizeBytes     *int64 `json:"sizeBytes"`
		SizeFormatted string `json:"sizeFormatted"`
		Comment       string `json:"comment"`
		Extension     string `json:"extension"`
		MimeType      string `json:"mimeType"`
		Category      string `json:"category"`
		AiProcessable bool   `json:"aiProcessable"`
		AiNotes       string `json:"aiNotes"`
	}

	results := make([]enriched, 0, len(attachments))
	for _, a := range attachments {
		ext := strings.ToLower(filepath.Ext(a.Name))
		cat := categorizeFile(ext)
		sz := int64(0)
		if a.Size != nil {
			sz = *a.Size
		}
		results = append(results, enriched{
			Name:          a.Name,
			ID:            a.ID,
			URL:           a.URL,
			SizeBytes:     a.Size,
			SizeFormatted: formatFileSize(sz),
			Comment:       a.Comment,
			Extension:     ext,
			MimeType:      getMimeType(ext),
			Category:      cat,
			AiProcessable: isAiProcessable(cat),
			AiNotes:       getAiNotes(cat),
		})
	}
	return toJSON(results)
}

func (s *Service) DownloadAttachment(attachmentId string) ([]byte, string, error) {
	u := withParams(s.apiURL("/wit/attachments/"+attachmentId), map[string]string{
		"api-version": s.cfg.ApiVersion,
	})
	data, headers, err := s.getWithHeaders(u)
	if err != nil {
		return nil, "", err
	}

	fileName := attachmentId
	if cd := headers.Get("Content-Disposition"); cd != "" {
		re := regexp.MustCompile(`filename="?([^"]+)"?`)
		if m := re.FindStringSubmatch(cd); len(m) > 1 {
			fileName = m[1]
		}
	}
	return data, fileName, nil
}

func (s *Service) DownloadAttachmentToFile(attachmentId, outputPath string) (string, error) {
	data, fileName, err := s.DownloadAttachment(attachmentId)
	if err != nil {
		return "", err
	}
	finalPath := outputPath
	if finalPath == "" {
		dir, _ := os.Getwd()
		finalPath = filepath.Join(dir, fileName)
	}
	if err := os.WriteFile(finalPath, data, 0644); err != nil {
		return "", err
	}
	return fmt.Sprintf("Downloaded to: %s (%s)", finalPath, formatFileSize(int64(len(data)))), nil
}

func (s *Service) UploadAttachment(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("file not found: %s", filePath)
	}
	fileName := filepath.Base(filePath)
	u := withParams(s.apiURL("/wit/attachments"), map[string]string{
		"api-version": s.cfg.ApiVersion,
		"fileName":    url.QueryEscape(fileName),
	})
	respData, err := s.postBytes(u, data, "application/octet-stream")
	if err != nil {
		return "", err
	}
	return prettyJSON(respData)
}

func (s *Service) LinkAttachmentToWorkItem(workItemId int, attachmentURL, comment string) (string, error) {
	type linkValue struct {
		Rel        string         `json:"rel"`
		URL        string         `json:"url"`
		Attributes map[string]any `json:"attributes"`
	}
	ops := []PatchOp{
		{
			Op:   "add",
			Path: "/relations/-",
			Value: linkValue{
				Rel:        "AttachedFile",
				URL:        attachmentURL,
				Attributes: map[string]any{"comment": comment},
			},
		},
	}
	u := withParams(s.apiURL(fmt.Sprintf("/wit/workitems/%d", workItemId)), map[string]string{
		"api-version": s.cfg.ApiVersion,
	})
	data, err := s.updatePatchDoc(u, ops)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

// --- File type helpers ---

func extractAttachmentID(rawURL string) string {
	m := attachmentIDRegex.FindStringSubmatch(rawURL)
	if len(m) > 1 {
		return m[1]
	}
	return ""
}

func formatFileSize(bytes int64) string {
	sizes := []string{"B", "KB", "MB", "GB"}
	order := 0
	size := float64(bytes)
	for size >= 1024 && order < len(sizes)-1 {
		order++
		size /= 1024
	}
	return fmt.Sprintf("%.2g %s", size, sizes[order])
}

func getMimeType(ext string) string {
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".svg":
		return "image/svg+xml"
	case ".pdf":
		return "application/pdf"
	case ".doc":
		return "application/msword"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".xls":
		return "application/vnd.ms-excel"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".txt":
		return "text/plain"
	case ".json":
		return "application/json"
	case ".xml":
		return "application/xml"
	case ".mp4":
		return "video/mp4"
	case ".mov":
		return "video/quicktime"
	case ".avi":
		return "video/x-msvideo"
	case ".webm":
		return "video/webm"
	case ".mp3":
		return "audio/mpeg"
	case ".wav":
		return "audio/wav"
	case ".zip":
		return "application/zip"
	default:
		return "application/octet-stream"
	}
}

func categorizeFile(ext string) string {
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".bmp":
		return "image"
	case ".mp4", ".mov", ".avi", ".webm", ".mkv", ".wmv":
		return "video"
	case ".mp3", ".wav", ".ogg", ".flac", ".aac":
		return "audio"
	case ".pdf":
		return "pdf"
	case ".doc", ".docx", ".txt", ".rtf":
		return "document"
	case ".xls", ".xlsx", ".csv":
		return "spreadsheet"
	case ".zip", ".rar", ".7z", ".tar", ".gz":
		return "archive"
	case ".json", ".xml", ".yaml", ".yml":
		return "data"
	default:
		return "other"
	}
}

func isAiProcessable(category string) bool {
	switch category {
	case "image", "pdf", "document", "data", "spreadsheet":
		return true
	}
	return false
}

func getAiNotes(category string) string {
	switch category {
	case "image":
		return "Can be processed by vision-capable AI models"
	case "video":
		return "Video files cannot be directly processed by most AI tools. Consider extracting key frames or providing a description"
	case "audio":
		return "Audio files cannot be directly processed. Consider transcribing the audio first"
	case "pdf":
		return "PDF can be processed. Text extraction or OCR may be applied"
	case "document":
		return "Document can be processed. Text will be extracted"
	case "spreadsheet":
		return "Spreadsheet can be processed. Data will be extracted as text/CSV"
	case "archive":
		return "Archive must be extracted first to access contents"
	case "data":
		return "Structured data file can be parsed and analyzed"
	default:
		return "File type may require special handling"
	}
}
