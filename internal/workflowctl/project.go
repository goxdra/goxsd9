package workflowctl

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type projectList struct {
	Items []projectItem `json:"items"`
}

type projectItem struct {
	Content  projectContent `json:"content"`
	Effort   string         `json:"effort"`
	ID       string         `json:"id"`
	Labels   []string       `json:"labels"`
	Phase    string         `json:"phase"`
	Priority string         `json:"priority"`
	Status   string         `json:"status"`
	Title    string         `json:"title"`
}

type projectContent struct {
	Number     int    `json:"number"`
	Repository string `json:"repository"`
	State      string `json:"state"`
	Title      string `json:"title"`
	Type       string `json:"type"`
	URL        string `json:"url"`
}

func readyIssueEligible(item projectItem) bool {
	if item.Status != "Ready" || item.Content.Type != "Issue" {
		return false
	}
	for _, label := range item.Labels {
		if label == "needs-human" {
			return false
		}
	}
	return true
}

func canonicalProjectItemTitle(item projectItem) (string, error) {
	if strings.TrimSpace(item.Title) != "" {
		return item.Title, nil
	}
	if strings.TrimSpace(item.Content.Title) != "" {
		return item.Content.Title, nil
	}
	return "", fmt.Errorf("canonical Issue #%d has no nonblank title", item.Content.Number)
}

type projectFieldList struct {
	Fields []projectField `json:"fields"`
}

type projectField struct {
	ID      string               `json:"id"`
	Name    string               `json:"name"`
	Options []projectFieldOption `json:"options"`
}

type projectFieldOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (a app) projectItems(root string) (projectList, error) {
	scan := projectInventoryScan{itemIDs: make(map[string]bool), cursors: make(map[string]bool), issues: make(map[int]bool)}
	for pageNumber := 1; ; pageNumber++ {
		page, err := a.readProjectInventoryPage(root, scan.cursor)
		if err != nil {
			return projectList{}, fmt.Errorf("project inventory page %d: %w", pageNumber, err)
		}
		more, err := scan.addPage(page)
		if err != nil {
			return projectList{}, terminalOperation("Project item list", fmt.Errorf("project inventory page %d: %w", pageNumber, err))
		}
		if !more {
			return projectList{Items: scan.items}, nil
		}
	}
}

const projectInventoryPageSize = 100

const projectInventoryQuery = `query($projectID:ID!,$after:String){node(id:$projectID){__typename ... on ProjectV2{id number items(first:100,after:$after,archivedStates:NOT_ARCHIVED,orderBy:{field:POSITION,direction:ASC}){totalCount nodes{id type content{__typename ... on Issue{id number title url state repository{nameWithOwner} labels(first:100){totalCount nodes{name} pageInfo{hasNextPage endCursor}}} ... on PullRequest{title} ... on DraftIssue{title}} status:fieldValueByName(name:"Status"){__typename ... on ProjectV2ItemFieldSingleSelectValue{name}} priority:fieldValueByName(name:"Priority"){__typename ... on ProjectV2ItemFieldSingleSelectValue{name}} effort:fieldValueByName(name:"Effort"){__typename ... on ProjectV2ItemFieldSingleSelectValue{name}} phase:fieldValueByName(name:"Phase"){__typename ... on ProjectV2ItemFieldSingleSelectValue{name}}} pageInfo{hasNextPage endCursor}}}}}`

type projectInventoryPage struct {
	Data *struct {
		Node *struct {
			Type   string                      `json:"__typename"`
			ID     string                      `json:"id"`
			Number int                         `json:"number"`
			Items  *projectInventoryConnection `json:"items"`
		} `json:"node"`
	} `json:"data"`
	Errors []graphqlIssueError `json:"errors"`
}

type projectInventoryConnection struct {
	TotalCount *int                    `json:"totalCount"`
	Nodes      []*projectInventoryNode `json:"nodes"`
	PageInfo   *struct {
		HasNextPage *bool  `json:"hasNextPage"`
		EndCursor   string `json:"endCursor"`
	} `json:"pageInfo"`
}

type projectInventoryNode struct {
	ID       string                   `json:"id"`
	Type     string                   `json:"type"`
	Content  *projectInventoryContent `json:"content"`
	Status   *projectInventoryField   `json:"status"`
	Priority *projectInventoryField   `json:"priority"`
	Effort   *projectInventoryField   `json:"effort"`
	Phase    *projectInventoryField   `json:"phase"`
}

type projectInventoryField struct {
	Type string `json:"__typename"`
	Name string `json:"name"`
}

type projectInventoryContent struct {
	Type       string `json:"__typename"`
	ID         string `json:"id"`
	Number     int    `json:"number"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	State      string `json:"state"`
	Repository *struct {
		NameWithOwner string `json:"nameWithOwner"`
	} `json:"repository"`
	Labels *struct {
		TotalCount *int `json:"totalCount"`
		Nodes      []*struct {
			Name string `json:"name"`
		} `json:"nodes"`
		PageInfo *struct {
			HasNextPage *bool `json:"hasNextPage"`
		} `json:"pageInfo"`
	} `json:"labels"`
}

type projectInventoryScan struct {
	items      []projectItem
	itemIDs    map[string]bool
	cursors    map[string]bool
	issues     map[int]bool
	cursor     string
	totalCount int
	started    bool
}

func (a app) readProjectInventoryPage(root, cursor string) (projectInventoryPage, error) {
	args := []string{"api", "graphql", "-f", "query=" + projectInventoryQuery, "-f", "projectID=" + projectID}
	if cursor != "" {
		args = append(args, "-f", "after="+cursor)
	}
	output, err := a.command(root, "gh", args...)
	if err != nil {
		return projectInventoryPage{}, retryableOperation("Project item list", fmt.Errorf("read Project inventory: %w", err))
	}
	var page projectInventoryPage
	if err := json.Unmarshal([]byte(output), &page); err != nil {
		return projectInventoryPage{}, terminalOperation("Project item list", fmt.Errorf("decode Project inventory: %w", err))
	}
	if err := graphQLErrors(page.Errors); err != nil {
		return projectInventoryPage{}, retryableOperation("Project item list", fmt.Errorf("read Project inventory: %w", err))
	}
	return page, nil
}

func (scan *projectInventoryScan) addPage(page projectInventoryPage) (bool, error) {
	connection, err := scan.validConnection(page)
	if err != nil {
		return false, err
	}
	for _, node := range connection.Nodes {
		item, err := scan.addNode(node)
		if err != nil {
			return false, fmt.Errorf("item %d: %w", len(scan.items)+1, err)
		}
		scan.items = append(scan.items, item)
	}
	return scan.finishPage(connection)
}

func (scan *projectInventoryScan) validConnection(page projectInventoryPage) (*projectInventoryConnection, error) {
	if page.Data == nil || page.Data.Node == nil || page.Data.Node.Type != "ProjectV2" || page.Data.Node.ID != projectID || page.Data.Node.Number != projectNumber {
		return nil, errors.New("missing or mismatched Project identity")
	}
	connection := page.Data.Node.Items
	if connection == nil || connection.TotalCount == nil || connection.Nodes == nil || connection.PageInfo == nil || connection.PageInfo.HasNextPage == nil {
		return nil, errors.New("incomplete Project item connection")
	}
	if *connection.TotalCount < 0 {
		return nil, fmt.Errorf("negative totalCount %d", *connection.TotalCount)
	}
	if scan.started && *connection.TotalCount != scan.totalCount {
		return nil, fmt.Errorf("totalCount changed from %d to %d", scan.totalCount, *connection.TotalCount)
	}
	if len(connection.Nodes) > projectInventoryPageSize {
		return nil, fmt.Errorf("page has %d items, exceeds requested %d", len(connection.Nodes), projectInventoryPageSize)
	}
	if len(connection.Nodes) == 0 && *connection.PageInfo.HasNextPage {
		return nil, errors.New("empty Project item page has a successor")
	}
	if !scan.started {
		scan.totalCount = *connection.TotalCount
		scan.started = true
	}
	return connection, nil
}

func (scan *projectInventoryScan) finishPage(connection *projectInventoryConnection) (bool, error) {
	if len(scan.items) > scan.totalCount {
		return false, fmt.Errorf("totalCount %d, returned %d", scan.totalCount, len(scan.items))
	}
	if !*connection.PageInfo.HasNextPage {
		if len(scan.items) != scan.totalCount {
			return false, fmt.Errorf("incomplete Project item response: totalCount %d, returned %d", scan.totalCount, len(scan.items))
		}
		return false, nil
	}
	if len(scan.items) == scan.totalCount {
		return false, fmt.Errorf("project item response has successor after totalCount %d", scan.totalCount)
	}
	next := connection.PageInfo.EndCursor
	if strings.TrimSpace(next) == "" || next == scan.cursor || scan.cursors[next] {
		return false, errors.New("project item cursor did not advance")
	}
	scan.cursors[next] = true
	scan.cursor = next
	return true, nil
}

func (scan *projectInventoryScan) addNode(node *projectInventoryNode) (projectItem, error) {
	if node == nil || strings.TrimSpace(node.ID) == "" || node.Content == nil {
		return projectItem{}, errors.New("missing Project item identity or content")
	}
	if scan.itemIDs[node.ID] {
		return projectItem{}, fmt.Errorf("duplicate Project item %s", node.ID)
	}
	scan.itemIDs[node.ID] = true
	content := node.Content
	if !validProjectContentType(node.Type, content.Type) {
		return projectItem{}, fmt.Errorf("project item %s has mismatched content type %q/%q", node.ID, node.Type, content.Type)
	}
	item := projectItem{ID: node.ID, Title: content.Title, Content: projectContent{Type: content.Type, Title: content.Title, URL: content.URL, State: content.State}}
	if err := copyProjectInventoryFields(&item, node); err != nil {
		return projectItem{}, err
	}
	if content.Type != "Issue" {
		return item, nil
	}
	if err := scan.copyIssueContent(&item, content); err != nil {
		return projectItem{}, err
	}
	return item, nil
}

func copyProjectInventoryFields(item *projectItem, node *projectInventoryNode) error {
	for _, field := range []struct {
		source *projectInventoryField
		target *string
		name   string
	}{
		{node.Status, &item.Status, "Status"}, {node.Priority, &item.Priority, "Priority"},
		{node.Effort, &item.Effort, "Effort"}, {node.Phase, &item.Phase, "Phase"},
	} {
		if field.source == nil {
			continue
		}
		if field.source.Type != "ProjectV2ItemFieldSingleSelectValue" || strings.TrimSpace(field.source.Name) == "" {
			return fmt.Errorf("project item %s has malformed %s field", node.ID, field.name)
		}
		*field.target = field.source.Name
	}
	return nil
}

func (scan *projectInventoryScan) copyIssueContent(item *projectItem, content *projectInventoryContent) error {
	if strings.TrimSpace(content.ID) == "" || content.Number < 1 || content.Repository == nil || strings.TrimSpace(content.Repository.NameWithOwner) == "" {
		return fmt.Errorf("project item %s has malformed Issue identity", item.ID)
	}
	item.Content.Number = content.Number
	item.Content.Repository = content.Repository.NameWithOwner
	if item.Content.Repository == repositoryKey {
		if scan.issues[content.Number] {
			return fmt.Errorf("duplicate canonical Issue item for issue #%d", content.Number)
		}
		scan.issues[content.Number] = true
	}
	if content.Labels == nil || content.Labels.TotalCount == nil || content.Labels.Nodes == nil || content.Labels.PageInfo == nil || content.Labels.PageInfo.HasNextPage == nil || *content.Labels.TotalCount < 0 || *content.Labels.PageInfo.HasNextPage || len(content.Labels.Nodes) != *content.Labels.TotalCount {
		return fmt.Errorf("project item %s has incomplete Issue labels", item.ID)
	}
	for _, label := range content.Labels.Nodes {
		if label == nil || strings.TrimSpace(label.Name) == "" {
			return fmt.Errorf("project item %s has malformed Issue label", item.ID)
		}
		item.Labels = append(item.Labels, label.Name)
	}
	return nil
}

func validProjectContentType(itemType, contentType string) bool {
	switch itemType {
	case "ISSUE":
		return contentType == "Issue"
	case "PULL_REQUEST":
		return contentType == "PullRequest"
	case "DRAFT_ISSUE":
		return contentType == "DraftIssue"
	}
	return false
}

func (a app) projectFields(root string) (projectFieldList, error) {
	output, err := a.command(root, "gh", "project", "field-list", strconv.Itoa(projectNumber), "--owner", owner,
		"--format", "json")
	if err != nil {
		return projectFieldList{}, fmt.Errorf("list Project fields: %w", err)
	}
	var list projectFieldList
	if err := json.Unmarshal([]byte(output), &list); err != nil {
		return projectFieldList{}, terminalOperation("Project field list", fmt.Errorf("decode Project fields: %w", err))
	}
	return list, nil
}

func (list projectFieldList) option(fieldName, optionName string) (string, string, error) {
	for _, field := range list.Fields {
		if field.Name != fieldName {
			continue
		}
		for _, option := range field.Options {
			if option.Name == optionName {
				return field.ID, option.ID, nil
			}
		}
		return "", "", fmt.Errorf("project field %s has no option %s", fieldName, optionName)
	}
	return "", "", fmt.Errorf("project has no field %s", fieldName)
}

func (a app) setProjectField(root, itemID, fieldName, optionName string) error {
	fieldID, optionID, err := a.projectFieldOption(root, fieldName, optionName)
	if err != nil {
		return err
	}
	return a.setProjectFieldOption(root, itemID, fieldName, optionName, fieldID, optionID)
}

func (a app) projectFieldOption(root, fieldName, optionName string) (string, string, error) {
	fields, err := a.projectFields(root)
	if err != nil {
		return "", "", err
	}
	fieldID, optionID, err := fields.option(fieldName, optionName)
	if err != nil {
		return "", "", err
	}
	return fieldID, optionID, nil
}

func (a app) setProjectFieldOption(root, itemID, fieldName, optionName, fieldID, optionID string) error {
	_, err := a.command(root, "gh", "project", "item-edit", "--project-id", projectID, "--id", itemID,
		"--field-id", fieldID, "--single-select-option-id", optionID)
	if err != nil {
		return fmt.Errorf("set %s=%s: %w", fieldName, optionName, err)
	}
	return nil
}

func findProjectIssue(list projectList, number int) (projectItem, error) {
	for _, item := range list.Items {
		if item.Content.Number != number || item.Content.Repository != repositoryKey {
			continue
		}
		if item.Content.Type != "Issue" || strings.TrimSpace(item.ID) == "" {
			continue
		}
		return item, nil
	}
	return projectItem{}, fmt.Errorf("issue #%d is not in Project #%d as a canonical Issue item", number, projectNumber)
}
