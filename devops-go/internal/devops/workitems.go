package devops

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// --- Type / Field discovery ---

func (s *Service) GetWorkItemTypes() (string, error) {
	u := withParams(s.apiURL("/wit/workitemtypes"), map[string]string{
		"api-version": s.cfg.ApiVersion,
	})
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	var resp struct {
		Value []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"value"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return prettyJSON(data)
	}
	type item struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	results := make([]item, 0, len(resp.Value))
	for _, t := range resp.Value {
		results = append(results, item{t.Name, t.Description})
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Name < results[j].Name })
	return toJSON(results)
}

func (s *Service) GetWorkItemTypeFields(typeName string, requiredOnly bool) (string, error) {
	u := withParams(s.apiURL("/wit/workitemtypes/"+typeName+"/fields"), map[string]string{
		"api-version": s.cfg.ApiVersion,
		"$expand":     "all",
	})
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	var resp struct {
		Value []struct {
			ReferenceName  string   `json:"referenceName"`
			Name           string   `json:"name"`
			Type           string   `json:"type"`
			AlwaysRequired bool     `json:"alwaysRequired"`
			DefaultValue   *string  `json:"defaultValue"`
			HelpText       *string  `json:"helpText"`
			AllowedValues  []string `json:"allowedValues"`
		} `json:"value"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return prettyJSON(data)
	}
	type field struct {
		ReferenceName  string   `json:"referenceName"`
		Name           string   `json:"name"`
		Type           string   `json:"type"`
		AlwaysRequired bool     `json:"alwaysRequired"`
		DefaultValue   *string  `json:"defaultValue"`
		HelpText       *string  `json:"helpText"`
		AllowedValues  []string `json:"allowedValues"`
	}
	results := make([]field, 0, len(resp.Value))
	for _, f := range resp.Value {
		if requiredOnly && !f.AlwaysRequired {
			continue
		}
		results = append(results, field{
			f.ReferenceName, f.Name, f.Type, f.AlwaysRequired,
			f.DefaultValue, f.HelpText, f.AllowedValues,
		})
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].AlwaysRequired != results[j].AlwaysRequired {
			return results[i].AlwaysRequired
		}
		return results[i].Name < results[j].Name
	})
	return toJSON(results)
}

func (s *Service) GetWorkItemTypeStates(typeName string) (string, error) {
	u := withParams(s.apiURL("/wit/workitemtypes/"+typeName+"/states"), map[string]string{
		"api-version": s.cfg.ApiVersion,
	})
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	var resp struct {
		Value []struct {
			Name     string `json:"name"`
			Color    string `json:"color"`
			Category string `json:"category"`
		} `json:"value"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return prettyJSON(data)
	}
	type stateItem struct {
		Name             string `json:"name"`
		Color            string `json:"color"`
		Category         string `json:"category"`
		ValidForCreation bool   `json:"validForCreation"`
	}
	results := make([]stateItem, 0, len(resp.Value))
	for _, st := range resp.Value {
		results = append(results, stateItem{st.Name, st.Color, st.Category, st.Category == "Proposed"})
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Category != results[j].Category {
			return results[i].Category < results[j].Category
		}
		return results[i].Name < results[j].Name
	})
	return toJSON(results)
}

func (s *Service) GetWorkItemTypeRules(typeName string) (string, error) {
	u := withParams(s.apiURL("/wit/workitemtypes/"+typeName+"/rules"), map[string]string{
		"api-version": s.cfg.ApiVersion + "-preview",
	})
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

// --- Work Item CRUD ---

func (s *Service) GetWorkItemById(id int) (string, error) {
	u := withParams(s.apiURL(fmt.Sprintf("/wit/workitems/%d", id)), map[string]string{
		"api-version": s.cfg.ApiVersion,
		"$expand":     "all",
	})
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

func (s *Service) GetWorkItems(typeName string, top int, afterDate, beforeDate *time.Time) (string, error) {
	ids, err := s.getWorkItemIds(typeName, top, afterDate, beforeDate)
	if err != nil {
		return "", err
	}
	if len(ids) == 0 {
		return "[]", nil
	}
	return s.getWorkItemsByIds(ids, "System.Id", "System.Title", "System.State")
}

func (s *Service) CreateWorkItem(typeName, title, description string, priority int, state string) (string, error) {
	ops := buildPatchOps(title, description, state, priority)
	return s.createWorkItemRaw(typeName, ops)
}

func (s *Service) CreateBug(title, reproSteps string, priority int, severity, state string) (string, error) {
	ops := buildPatchOps(title, "", state, priority)
	if reproSteps != "" {
		ops = append(ops, patchAdd("/fields/Microsoft.VSTS.TCM.ReproSteps", reproSteps))
	}
	if severity != "" {
		ops = append(ops, patchAdd("/fields/Microsoft.VSTS.Common.Severity", severity))
	}
	return s.createWorkItemRaw("Bug", ops)
}

func (s *Service) UpdateWorkItem(id int, title, description string, priority int, state string) (string, error) {
	ops := buildUpdateOps(title, description, state, priority)
	return s.updateWorkItemRaw(id, ops)
}

func (s *Service) UpdateBug(id int, title, reproSteps string, priority int, severity, state string) (string, error) {
	ops := buildUpdateOps(title, "", state, priority)
	if reproSteps != "" {
		ops = append(ops, patchReplace("/fields/Microsoft.VSTS.TCM.ReproSteps", reproSteps))
	}
	if severity != "" {
		ops = append(ops, patchReplace("/fields/Microsoft.VSTS.Common.Severity", severity))
	}
	return s.updateWorkItemRaw(id, ops)
}

// CreateWorkItemWithFields creates a work item from an arbitrary map of field
// reference names → values. The caller is responsible for supplying every
// field the work item type requires (call `fields rules <type>` to discover
// them). Field reference names look like "System.Title", "Custom.FixType",
// "Microsoft.VSTS.Common.Priority". Empty maps are rejected.
func (s *Service) CreateWorkItemWithFields(typeName string, fields map[string]any) (string, error) {
	if len(fields) == 0 {
		return "", fmt.Errorf("at least one field is required (e.g. System.Title)")
	}
	ops := make([]PatchOp, 0, len(fields))
	for ref, val := range fields {
		ops = append(ops, patchAdd("/fields/"+ref, val))
	}
	return s.createWorkItemRaw(typeName, ops)
}

// UpdateWorkItemWithFields updates a work item from a map of field reference
// names → values. Uses "replace" ops, so all listed fields are overwritten;
// fields not in the map are left untouched.
func (s *Service) UpdateWorkItemWithFields(id int, fields map[string]any) (string, error) {
	if len(fields) == 0 {
		return "{}", nil
	}
	ops := make([]PatchOp, 0, len(fields))
	for ref, val := range fields {
		ops = append(ops, patchReplace("/fields/"+ref, val))
	}
	return s.updateWorkItemRaw(id, ops)
}

func (s *Service) SetWorkItemState(id int, state string) (string, error) {
	return s.updateWorkItemRaw(id, []PatchOp{patchReplace("/fields/System.State", state)})
}

// --- Hierarchy ---

func (s *Service) LinkParentChild(parentId, childId int) (string, error) {
	type linkValue struct {
		Rel string `json:"rel"`
		URL string `json:"url"`
	}
	ops := []PatchOp{
		{
			Op:   "add",
			Path: "/relations/-",
			Value: linkValue{
				Rel: "System.LinkTypes.Hierarchy-Forward",
				URL: fmt.Sprintf("%s/wit/workitems/%d", s.cfg.BaseURL(), childId),
			},
		},
	}
	u := withParams(s.apiURL(fmt.Sprintf("/wit/workitems/%d", parentId)), map[string]string{
		"api-version": s.cfg.ApiVersion,
	})
	data, err := s.updatePatchDoc(u, ops)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

func (s *Service) GetChildWorkItems(parentId int) (string, error) {
	u := withParams(s.apiURL("/wit/wiql"), map[string]string{
		"api-version": s.cfg.ApiVersion,
	})
	body := map[string]string{
		"query": fmt.Sprintf(
			"SELECT [System.Id], [System.Title], [System.State], [System.WorkItemType] "+
				"FROM WorkItemLinks "+
				"WHERE [Source].[System.Id] = %d "+
				"AND [System.Links.LinkType] = 'System.LinkTypes.Hierarchy-Forward' "+
				"MODE (MustContain)",
			parentId),
	}
	data, err := s.postJSON(u, body)
	if err != nil {
		return "", err
	}
	var resp struct {
		WorkItemRelations []struct {
			Target *struct {
				ID int `json:"id"`
			} `json:"target"`
		} `json:"workItemRelations"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", err
	}
	var ids []int
	for _, r := range resp.WorkItemRelations {
		if r.Target != nil {
			ids = append(ids, r.Target.ID)
		}
	}
	if len(ids) == 0 {
		return "[]", nil
	}
	return s.getWorkItemsByIds(ids, "System.Id", "System.Title", "System.State", "System.WorkItemType")
}

// --- Querying ---

func (s *Service) GetWorkItemsByState(typeName, state string, top int) (string, error) {
	u := withParams(s.apiURL("/wit/wiql"), map[string]string{
		"api-version": s.cfg.ApiVersion,
		"$top":        fmt.Sprintf("%d", top),
	})
	body := map[string]string{
		"query": fmt.Sprintf(
			"SELECT [System.Id] FROM WorkItems WHERE [System.WorkItemType] = '%s' AND [System.State] = '%s' ORDER BY [System.Id] DESC",
			escapeSingle(typeName), escapeSingle(state)),
	}
	data, err := s.postJSON(u, body)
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
	return s.getWorkItemsByIds(ids, "System.Id", "System.Title", "System.State")
}

func (s *Service) SearchWorkItems(keyword, tag string, top int) (string, error) {
	if keyword == "" && tag == "" {
		return "", fmt.Errorf("at least one of keyword or tag is required")
	}

	var clauses []string
	if keyword != "" {
		clauses = append(clauses, fmt.Sprintf("[System.Title] CONTAINS '%s'", escapeSingle(keyword)))
	}
	if tag != "" {
		clauses = append(clauses, fmt.Sprintf("[System.Tags] CONTAINS WORDS '%s'", escapeSingle(tag)))
	}
	where := strings.Join(clauses, " AND ")

	u := withParams(s.apiURL("/wit/wiql"), map[string]string{
		"api-version": s.cfg.ApiVersion,
		"$top":        fmt.Sprintf("%d", top),
	})
	body := map[string]string{
		"query": fmt.Sprintf(
			"SELECT [System.Id] FROM WorkItems WHERE %s ORDER BY [System.Id] DESC",
			where),
	}
	data, err := s.postJSON(u, body)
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
	return s.getWorkItemsByIds(ids, "System.Id", "System.Title", "System.State", "System.WorkItemType", "System.Tags")
}

// --- Comments ---

func (s *Service) GetComments(workItemId int) (string, error) {
	u := withParams(s.apiURL(fmt.Sprintf("/wit/workitems/%d/comments", workItemId)), map[string]string{
		"api-version": s.cfg.ApiVersion + "-preview.4",
	})
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

func (s *Service) AddComment(workItemId int, text string) (string, error) {
	u := withParams(s.apiURL(fmt.Sprintf("/wit/workitems/%d/comments", workItemId)), map[string]string{
		"api-version": s.cfg.ApiVersion + "-preview.4",
	})
	data, err := s.postJSON(u, map[string]string{"text": text})
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

// --- Assignment ---

func (s *Service) AssignWorkItem(id int, assignee string) (string, error) {
	return s.updateWorkItemRaw(id, []PatchOp{patchReplace("/fields/System.AssignedTo", assignee)})
}

func (s *Service) UnassignWorkItem(id int) (string, error) {
	return s.updateWorkItemRaw(id, []PatchOp{patchReplace("/fields/System.AssignedTo", "")})
}

// --- Private helpers ---

func (s *Service) getWorkItemIds(typeName string, top int, afterDate, beforeDate *time.Time) ([]int, error) {
	dateFilter := ""
	if afterDate != nil {
		dateFilter += fmt.Sprintf(" AND [System.CreatedDate] >= '%s'", afterDate.Format("2006-01-02"))
	}
	if beforeDate != nil {
		dateFilter += fmt.Sprintf(" AND [System.CreatedDate] <= '%s'", beforeDate.Format("2006-01-02"))
	}
	u := withParams(s.apiURL("/wit/wiql"), map[string]string{
		"api-version": s.cfg.ApiVersion,
		"$top":        fmt.Sprintf("%d", top),
	})
	body := map[string]string{
		"query": fmt.Sprintf(
			"SELECT [System.Id] FROM WorkItems WHERE [System.WorkItemType] = '%s'%s ORDER BY [System.Id] DESC",
			escapeSingle(typeName), dateFilter),
	}
	data, err := s.postJSON(u, body)
	if err != nil {
		return nil, err
	}
	return extractWorkItemIDs(data)
}

func (s *Service) getWorkItemsByIds(ids []int, fields ...string) (string, error) {
	idStrs := make([]string, len(ids))
	for i, id := range ids {
		idStrs[i] = fmt.Sprintf("%d", id)
	}
	u := withParams(s.apiURL("/wit/workitems"), map[string]string{
		"ids":         strings.Join(idStrs, ","),
		"fields":      strings.Join(fields, ","),
		"api-version": s.cfg.ApiVersion,
	})
	data, err := s.get(u)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

func (s *Service) createWorkItemRaw(typeName string, ops []PatchOp) (string, error) {
	u := withParams(s.apiURL(fmt.Sprintf("/wit/workitems/$%s", typeName)), map[string]string{
		"api-version": s.cfg.ApiVersion,
	})
	data, err := s.postPatchDoc(u, ops)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

func (s *Service) updateWorkItemRaw(id int, ops []PatchOp) (string, error) {
	if len(ops) == 0 {
		return "{}", nil
	}
	u := withParams(s.apiURL(fmt.Sprintf("/wit/workitems/%d", id)), map[string]string{
		"api-version": s.cfg.ApiVersion,
	})
	data, err := s.updatePatchDoc(u, ops)
	if err != nil {
		return "", err
	}
	return prettyJSON(data)
}

// buildPatchOps builds patch ops for work item creation (uses "add").
func buildPatchOps(title, description, state string, priority int) []PatchOp {
	var ops []PatchOp
	if title != "" {
		ops = append(ops, patchAdd("/fields/System.Title", title))
	}
	if description != "" {
		ops = append(ops, patchAdd("/fields/System.Description", description))
	}
	if state != "" {
		ops = append(ops, patchAdd("/fields/System.State", state))
	}
	if priority > 0 {
		ops = append(ops, patchAdd("/fields/Microsoft.VSTS.Common.Priority", priority))
	}
	return ops
}

// buildUpdateOps builds patch ops for work item updates (uses "replace").
func buildUpdateOps(title, description, state string, priority int) []PatchOp {
	var ops []PatchOp
	if title != "" {
		ops = append(ops, patchReplace("/fields/System.Title", title))
	}
	if description != "" {
		ops = append(ops, patchReplace("/fields/System.Description", description))
	}
	if state != "" {
		ops = append(ops, patchReplace("/fields/System.State", state))
	}
	if priority > 0 {
		ops = append(ops, patchReplace("/fields/Microsoft.VSTS.Common.Priority", priority))
	}
	return ops
}

func extractWorkItemIDs(data []byte) ([]int, error) {
	var resp struct {
		WorkItems []struct {
			ID int `json:"id"`
		} `json:"workItems"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	ids := make([]int, len(resp.WorkItems))
	for i, wi := range resp.WorkItems {
		ids[i] = wi.ID
	}
	return ids, nil
}
