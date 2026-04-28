package devops

import (
	"encoding/json"
	"fmt"
)

func (s *Service) GetTeamMembers() (string, error) {
	u := withParams(s.apiURL("/wit/wiql"), map[string]string{
		"api-version": s.cfg.ApiVersion,
	})
	body := map[string]string{
		"query": "SELECT [System.AssignedTo] FROM WorkItems WHERE [System.TeamProject] = @project GROUP BY [System.AssignedTo]",
	}
	data, err := s.postJSON(u, body)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

// GetConnectionData returns identity info for the currently authenticated principal.
// Used by `devops whoami` to verify auth.
func (s *Service) GetConnectionData() (string, error) {
	u := withParams(
		fmt.Sprintf("https://dev.azure.com/%s/_apis/ConnectionData", s.cfg.Organization),
		map[string]string{"api-version": s.cfg.ApiVersion + "-preview"},
	)
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (s *Service) GetProjectUsers() (string, error) {
	teamsURL := withParams(
		fmt.Sprintf("https://dev.azure.com/%s/_apis/projects/%s/teams", s.cfg.Organization, s.cfg.Project),
		map[string]string{"api-version": s.cfg.ApiVersion},
	)
	teamsData, err := s.get(teamsURL)
	if err != nil {
		return "", err
	}

	var teamsResp struct {
		Value []struct {
			ID string `json:"id"`
		} `json:"value"`
	}
	if err := json.Unmarshal(teamsData, &teamsResp); err != nil {
		return "", err
	}
	if len(teamsResp.Value) == 0 {
		return "[]", nil
	}

	membersURL := withParams(
		fmt.Sprintf("https://dev.azure.com/%s/_apis/projects/%s/teams/%s/members",
			s.cfg.Organization, s.cfg.Project, teamsResp.Value[0].ID),
		map[string]string{"api-version": s.cfg.ApiVersion},
	)
	membersData, err := s.get(membersURL)
	if err != nil {
		return "", err
	}
	return prettyJSON(membersData)
}
