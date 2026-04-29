package devops

import (
	"encoding/json"
	"fmt"
	"strings"
)

// GetWorkItemTypeProcessRules fetches creation-time rules for a work item type
// via the Process API. Unlike GetWorkItemTypeRules (which uses the WIT API),
// this returns the richer creation-relevant rule set: conditions, defaults,
// field constraints — the data an AI agent needs before calling create.
//
// Resolves processId from project capabilities and the type's reference name
// (e.g., "User Story" → "Microsoft.VSTS.WorkItemTypes.UserStory") automatically.
func (s *Service) GetWorkItemTypeProcessRules(typeName string) (string, error) {
	processID, err := s.getProcessID()
	if err != nil {
		return "", fmt.Errorf("resolve process id: %w", err)
	}
	refName, err := s.resolveTypeRefName(typeName)
	if err != nil {
		return "", fmt.Errorf("resolve type reference name: %w", err)
	}

	u := withParams(
		s.orgAPIURL(fmt.Sprintf("/work/processes/%s/workItemTypes/%s/rules", processID, refName)),
		map[string]string{"api-version": s.cfg.ApiVersion + "-preview.2"},
	)
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

// getProcessID reads the project's processTemplate.templateTypeId via the
// project capabilities endpoint.
func (s *Service) getProcessID() (string, error) {
	u := withParams(
		s.orgAPIURL("/projects/"+s.cfg.Project),
		map[string]string{
			"api-version":         s.cfg.ApiVersion,
			"includeCapabilities": "true",
		},
	)
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	var resp struct {
		Capabilities struct {
			ProcessTemplate struct {
				TemplateTypeID string `json:"templateTypeId"`
			} `json:"processTemplate"`
		} `json:"capabilities"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", err
	}
	if resp.Capabilities.ProcessTemplate.TemplateTypeID == "" {
		return "", fmt.Errorf("processTemplate.templateTypeId not present in project capabilities")
	}
	return resp.Capabilities.ProcessTemplate.TemplateTypeID, nil
}

// resolveTypeRefName converts a display name ("User Story", "Bug") into the
// Azure DevOps reference name ("Microsoft.VSTS.WorkItemTypes.UserStory").
// Match is case-insensitive against the type's display name. If the input is
// already a reference name (contains a dot), it is returned as-is.
func (s *Service) resolveTypeRefName(displayName string) (string, error) {
	if strings.Contains(displayName, ".") {
		return displayName, nil
	}
	u := withParams(s.apiURL("/wit/workitemtypes"), map[string]string{
		"api-version": s.cfg.ApiVersion,
	})
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	var resp struct {
		Value []struct {
			Name          string `json:"name"`
			ReferenceName string `json:"referenceName"`
		} `json:"value"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", err
	}
	for _, t := range resp.Value {
		if strings.EqualFold(t.Name, displayName) {
			return t.ReferenceName, nil
		}
	}
	return "", fmt.Errorf("work item type %q not found in project", displayName)
}
