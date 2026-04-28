package devops

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// --- WIQL / Shared Queries ---

func (s *Service) RunWiql(wiql string, top int) (string, error) {
	u := withParams(s.apiURL("/wit/wiql"), map[string]string{
		"api-version": s.cfg.ApiVersion,
		"$top":        fmt.Sprintf("%d", top),
	})
	data, err := s.postJSON(u, map[string]string{"query": wiql})
	if err != nil {
		return "", err
	}
	ids, err := extractWorkItemIDs(data)
	if err != nil {
		return "", err
	}
	if len(ids) == 0 {
		return "[]", nil
	}
	return s.getWorkItemsByIds(ids, "System.Id", "System.Title", "System.State", "System.WorkItemType", "System.AssignedTo")
}

func (s *Service) GetSharedQueries(folderPath string) (string, error) {
	path := "/queries"
	if folderPath != "" {
		path = "/queries/" + folderPath
	}
	u := withParams(s.apiURL("/wit"+path), map[string]string{
		"api-version": s.cfg.ApiVersion,
		"$depth":      "2",
		"$expand":     "minimal",
	})
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

func (s *Service) RunSharedQuery(queryId string) (string, error) {
	u := withParams(s.apiURL("/wit/wiql/"+queryId), map[string]string{
		"api-version": s.cfg.ApiVersion,
	})
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	ids, err := extractWorkItemIDs(data)
	if err != nil {
		return "", err
	}
	if len(ids) == 0 {
		return "[]", nil
	}
	return s.getWorkItemsByIds(ids, "System.Id", "System.Title", "System.State", "System.WorkItemType", "System.AssignedTo")
}

// --- Local Query Store ---

type SavedQuery struct {
	Name        string `json:"name"`
	Wiql        string `json:"wiql"`
	Description string `json:"description,omitempty"`
}

type QueryStore struct {
	Queries []SavedQuery `json:"queries"`
}

func queryStorePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		if home, err2 := os.UserHomeDir(); err2 == nil {
			dir = home
		}
	}
	return filepath.Join(dir, "devops", "queries.json")
}

func LoadQueryStore() *QueryStore {
	path := queryStorePath()
	data, err := os.ReadFile(path)
	if err != nil {
		return &QueryStore{}
	}
	var store QueryStore
	if err := json.Unmarshal(data, &store); err != nil {
		return &QueryStore{}
	}
	return &store
}

func (qs *QueryStore) Save() error {
	path := queryStorePath()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(qs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func (qs *QueryStore) Get(name string) *SavedQuery {
	for i := range qs.Queries {
		if strings.EqualFold(qs.Queries[i].Name, name) {
			return &qs.Queries[i]
		}
	}
	return nil
}

func (qs *QueryStore) Add(name, wiql, description string) {
	for i := range qs.Queries {
		if strings.EqualFold(qs.Queries[i].Name, name) {
			qs.Queries[i] = SavedQuery{Name: name, Wiql: wiql, Description: description}
			return
		}
	}
	qs.Queries = append(qs.Queries, SavedQuery{Name: name, Wiql: wiql, Description: description})
}

func (qs *QueryStore) Delete(name string) bool {
	for i, q := range qs.Queries {
		if strings.EqualFold(q.Name, name) {
			qs.Queries = append(qs.Queries[:i], qs.Queries[i+1:]...)
			return true
		}
	}
	return false
}
