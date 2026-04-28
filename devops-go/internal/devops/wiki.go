package devops

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// --- Wiki basic operations ---

func (s *Service) GetWikis() (string, error) {
	u := withParams(s.wikiAPIURL("/wiki/wikis"), map[string]string{
		"api-version": s.cfg.ApiVersion,
	})
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

func (s *Service) GetWikiPages(path string, depth int) (string, error) {
	wikiId := s.cfg.WikiIdentifier
	if wikiId == "" {
		return "", fmt.Errorf("WikiIdentifier not configured")
	}
	recursion := "oneLevel"
	if depth >= 100 {
		recursion = "full"
	} else if depth > 1 {
		recursion = fmt.Sprintf("%d", depth)
	}
	params := map[string]string{
		"api-version":    s.cfg.ApiVersion,
		"recursionLevel": recursion,
	}
	if path != "" {
		params["path"] = normalizeWikiPath(path)
	}
	u := withParams(s.wikiAPIURL(fmt.Sprintf("/wiki/wikis/%s/pages", wikiId)), params)
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

func (s *Service) GetWikiPageContent(path string) (string, error) {
	wikiId := s.cfg.WikiIdentifier
	if wikiId == "" {
		return "", fmt.Errorf("WikiIdentifier not configured")
	}
	u := withParams(s.wikiAPIURL(fmt.Sprintf("/wiki/wikis/%s/pages", wikiId)), map[string]string{
		"api-version":    s.cfg.ApiVersion,
		"path":           normalizeWikiPath(path),
		"includeContent": "true",
	})
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

func (s *Service) CreateOrUpdateWikiPage(path, content, comment string) (string, error) {
	wikiId := s.cfg.WikiIdentifier
	if wikiId == "" {
		return "", fmt.Errorf("WikiIdentifier not configured")
	}
	normalizedPath := normalizeWikiPath(path)

	// Try to get the existing page ETag for updates
	var eTag string
	getURL := withParams(s.wikiAPIURL(fmt.Sprintf("/wiki/wikis/%s/pages", wikiId)), map[string]string{
		"api-version": s.cfg.ApiVersion,
		"path":        normalizedPath,
	})
	if _, headers, err := s.getWithHeaders(getURL); err == nil {
		eTag = headers.Get("ETag")
	}

	params := map[string]string{
		"api-version": s.cfg.ApiVersion,
		"path":        normalizedPath,
	}
	if comment != "" {
		params["comment"] = comment
	}
	u := withParams(s.wikiAPIURL(fmt.Sprintf("/wiki/wikis/%s/pages", wikiId)), params)

	extraHeaders := map[string]string{}
	if eTag != "" {
		extraHeaders["If-Match"] = eTag
	}

	data, err := s.putJSON(u, map[string]string{"content": content}, extraHeaders)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

func (s *Service) DeleteWikiPage(path, comment string) (string, error) {
	wikiId := s.cfg.WikiIdentifier
	if wikiId == "" {
		return "", fmt.Errorf("WikiIdentifier not configured")
	}
	params := map[string]string{
		"api-version": s.cfg.ApiVersion,
		"path":        normalizeWikiPath(path),
	}
	if comment != "" {
		params["comment"] = comment
	}
	u := withParams(s.wikiAPIURL(fmt.Sprintf("/wiki/wikis/%s/pages", wikiId)), params)
	data, err := s.deleteReq(u)
	if err != nil {
		return "", err
	}
	if len(data) == 0 {
		return `{"deleted": true}`, nil
	}
	return prettyJSON(data)
}

// --- Wiki Search (Azure DevOps Search API) ---

func (s *Service) SearchWikiPages(searchText string, top int) (string, error) {
	u := withParams(s.searchAPIURL("/search/wikisearchresults"), map[string]string{
		"api-version": s.cfg.ApiVersion,
	})
	body := map[string]interface{}{
		"searchText":    searchText,
		"top":           top,
		"filters":       map[string]interface{}{},
		"includeFacets": false,
	}
	data, err := s.postJSON(u, body)
	if err != nil {
		return "", err
	}

	var resp struct {
		Results []struct {
			Path     string `json:"path"`
			FileName string `json:"fileName"`
			Project  struct {
				Name string `json:"name"`
			} `json:"project"`
			Wiki struct {
				Name string `json:"name"`
			} `json:"wiki"`
			Hits []struct {
				FieldReferenceName string   `json:"fieldReferenceName"`
				Highlights         []string `json:"highlights"`
			} `json:"hits"`
		} `json:"results"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return prettyJSON(data)
	}
	if len(resp.Results) == 0 {
		return "[]", nil
	}

	type hit struct {
		FieldName  string   `json:"fieldName"`
		Highlights []string `json:"highlights"`
	}
	type result struct {
		Path     string `json:"path"`
		FileName string `json:"fileName"`
		Project  string `json:"project"`
		Wiki     string `json:"wiki"`
		Hits     []hit  `json:"hits"`
	}
	results := make([]result, 0, len(resp.Results))
	for _, r := range resp.Results {
		hits := make([]hit, len(r.Hits))
		for i, h := range r.Hits {
			hits[i] = hit{h.FieldReferenceName, h.Highlights}
		}
		results = append(results, result{r.Path, r.FileName, r.Project.Name, r.Wiki.Name, hits})
	}
	return toJSON(results)
}

// --- Wiki Tree (recursive, cached) ---

type WikiPage struct {
	Path   string `json:"path"`
	Depth  int    `json:"depth"`
	Indent string `json:"indent"`
}

type wikiPageInfo struct {
	path  string
	name  string
	depth int
}

func (s *Service) GetAllWikiPages(rootPath string, showProgress, forceRefresh bool) (string, error) {
	wikiId := s.cfg.WikiIdentifier
	if wikiId == "" {
		return "", fmt.Errorf("WikiIdentifier not configured")
	}
	if rootPath == "" {
		rootPath = "/"
	}

	cachePath := s.wikiCachePath(wikiId, rootPath)

	if !forceRefresh {
		if cached := tryLoadCache(cachePath); cached != "" {
			if showProgress {
				var pages []WikiPage
				if err := json.Unmarshal([]byte(cached), &pages); err == nil {
					fmt.Fprintf(os.Stderr, "Loaded %d pages from cache.\n", len(pages))
				}
			}
			return cached, nil
		}
	}

	if showProgress {
		fmt.Fprintf(os.Stderr, "Fetching wiki pages from '%s'...\n", rootPath)
	}

	var mu sync.Mutex
	var allPages []wikiPageInfo
	var count int64

	var collectRecursive func(path string, depth int) error
	collectRecursive = func(path string, depth int) error {
		if depth > 10 {
			return nil
		}
		u := withParams(s.wikiAPIURL(fmt.Sprintf("/wiki/wikis/%s/pages", wikiId)), map[string]string{
			"api-version":    s.cfg.ApiVersion,
			"path":           normalizeWikiPath(path),
			"recursionLevel": "oneLevel",
		})
		data, err := s.get(u)
		if err != nil {
			return nil // skip unreadable pages
		}

		var page struct {
			Path     string `json:"path"`
			SubPages []struct {
				Path string `json:"path"`
			} `json:"subPages"`
		}
		if err := json.Unmarshal(data, &page); err != nil {
			return nil
		}

		pageName := filepath.Base(strings.TrimRight(page.Path, "/"))
		if pageName == "" || pageName == "." {
			pageName = page.Path
		}

		mu.Lock()
		allPages = append(allPages, wikiPageInfo{path: page.Path, name: pageName, depth: depth})
		mu.Unlock()

		n := atomic.AddInt64(&count, 1)
		if showProgress && n%10 == 0 {
			fmt.Fprintf(os.Stderr, "Processed %d pages...\n", n)
		}

		// Process subpages in parallel batches of 5
		subs := page.SubPages
		for i := 0; i < len(subs); i += 5 {
			end := i + 5
			if end > len(subs) {
				end = len(subs)
			}
			batch := subs[i:end]
			var wg sync.WaitGroup
			for _, sub := range batch {
				if sub.Path == "" {
					continue
				}
				wg.Add(1)
				go func(subPath string) {
					defer wg.Done()
					_ = collectRecursive(subPath, depth+1)
				}(sub.Path)
			}
			wg.Wait()
		}
		return nil
	}

	if err := collectRecursive(rootPath, 0); err != nil {
		return "", err
	}

	if showProgress {
		fmt.Fprintf(os.Stderr, "Completed! Found %d pages.\n", len(allPages))
	}

	// Sort and format
	sortWikiPages(allPages)
	output := make([]WikiPage, 0, len(allPages))
	for _, p := range allPages {
		indent := ""
		if p.depth > 0 {
			indent = strings.Repeat("  ", p.depth) + "├─ " + p.name
		} else {
			indent = p.name
		}
		output = append(output, WikiPage{Path: p.path, Depth: p.depth, Indent: indent})
	}

	result, err := toJSON(output)
	if err != nil {
		return "", err
	}

	saveCache(cachePath, result)
	if showProgress {
		fmt.Fprintf(os.Stderr, "Saved to cache (expires in 12 hours).\n")
	}
	return result, nil
}

// --- Wiki Content Search (local grep) ---

func (s *Service) SearchWikiContent(searchTerm, rootPath string, maxPages int, showProgress, forceRefresh bool) (string, error) {
	if showProgress {
		fmt.Fprintf(os.Stderr, "Searching for '%s' in wiki pages...\n", searchTerm)
	}

	pagesJSON, err := s.GetAllWikiPages(rootPath, showProgress, forceRefresh)
	if err != nil {
		return "", err
	}

	var pages []WikiPage
	if err := json.Unmarshal([]byte(pagesJSON), &pages); err != nil {
		return "", err
	}

	if len(pages) > maxPages {
		pages = pages[:maxPages]
	}

	if showProgress {
		fmt.Fprintf(os.Stderr, "Downloading and searching content from %d pages...\n", len(pages))
	}

	var (
		mu            sync.Mutex
		matches       []matchResult
		pagesSearched int64
	)
	searchLower := strings.ToLower(searchTerm)

	// Process in batches of 3
	for i := 0; i < len(pages); i += 3 {
		end := i + 3
		if end > len(pages) {
			end = len(pages)
		}
		batch := pages[i:end]

		var wg sync.WaitGroup
		for _, page := range batch {
			wg.Add(1)
			go func(p WikiPage) {
				defer wg.Done()
				contentJSON, err := s.GetWikiPageContent(p.Path)
				if err != nil {
					return
				}

				var pageData struct {
					Content string `json:"content"`
				}
				if err := json.Unmarshal([]byte(contentJSON), &pageData); err != nil {
					return
				}

				n := atomic.AddInt64(&pagesSearched, 1)
				if showProgress && n%5 == 0 {
					fmt.Fprintf(os.Stderr, "Searched %d/%d pages...\n", n, len(pages))
				}

				if !strings.Contains(strings.ToLower(pageData.Content), searchLower) {
					return
				}

				lines := strings.Split(pageData.Content, "\n")
				var matchingLines []string
				for j, line := range lines {
					if strings.Contains(strings.ToLower(line), searchLower) {
						preview := strings.TrimSpace(line)
						if len(preview) > 100 {
							preview = preview[:100] + "..."
						}
						matchingLines = append(matchingLines, fmt.Sprintf("L%d: %s", j+1, preview))
						if len(matchingLines) >= 5 {
							break
						}
					}
				}

				mu.Lock()
				matches = append(matches, matchResult{
					Path:       p.Path,
					MatchCount: len(matchingLines),
					Matches:    matchingLines,
				})
				mu.Unlock()
			}(page)
		}
		wg.Wait()
	}

	if showProgress {
		fmt.Fprintf(os.Stderr, "Search complete! Found %d pages with matches.\n", len(matches))
	}

	// Sort results by path
	sortMatchResults(matches)

	type summary struct {
		SearchTerm       string        `json:"searchTerm"`
		PagesSearched    int64         `json:"pagesSearched"`
		PagesWithMatches int           `json:"pagesWithMatches"`
		Results          []matchResult `json:"results"`
	}
	return toJSON(summary{
		SearchTerm:       searchTerm,
		PagesSearched:    pagesSearched,
		PagesWithMatches: len(matches),
		Results:          matches,
	})
}

// --- Cache helpers ---

type wikiCache struct {
	Timestamp time.Time       `json:"timestamp"`
	Data      json.RawMessage `json:"data"`
}

func (s *Service) wikiCachePath(wikiId, rootPath string) string {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		cacheDir = os.TempDir()
	}
	dir := filepath.Join(cacheDir, "DevopsManager", "cache")
	_ = os.MkdirAll(dir, 0755)

	safe := strings.NewReplacer("/", "_", "\\", "_").Replace(strings.Trim(rootPath, "/"))
	if safe == "" {
		safe = "root"
	}
	return filepath.Join(dir, fmt.Sprintf("wiki-tree-%s-%s.json", wikiId, safe))
}

func tryLoadCache(cachePath string) string {
	data, err := os.ReadFile(cachePath)
	if err != nil {
		return ""
	}
	var c wikiCache
	if err := json.Unmarshal(data, &c); err != nil {
		return ""
	}
	if time.Since(c.Timestamp) > 12*time.Hour {
		_ = os.Remove(cachePath)
		return ""
	}
	return string(c.Data)
}

func saveCache(cachePath, jsonData string) {
	c := wikiCache{
		Timestamp: time.Now().UTC(),
		Data:      json.RawMessage(jsonData),
	}
	out, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(cachePath, out, 0644)
}

// --- Helpers ---

func normalizeWikiPath(path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return path
}

func sortWikiPages(pages []wikiPageInfo) {
	n := len(pages)
	for i := 1; i < n; i++ {
		for j := i; j > 0 && pages[j].path < pages[j-1].path; j-- {
			pages[j], pages[j-1] = pages[j-1], pages[j]
		}
	}
}

type matchResult struct {
	Path       string   `json:"path"`
	MatchCount int      `json:"matchCount"`
	Matches    []string `json:"matches"`
}

func sortMatchResults(results []matchResult) {
	n := len(results)
	for i := 1; i < n; i++ {
		for j := i; j > 0 && results[j].Path < results[j-1].Path; j-- {
			results[j], results[j-1] = results[j-1], results[j]
		}
	}
}
