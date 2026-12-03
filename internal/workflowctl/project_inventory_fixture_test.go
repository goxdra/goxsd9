package workflowctl

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func projectInventoryTestCommand(name string, args []string) bool {
	if name != "gh" || len(args) < 6 || args[0] != "api" || args[1] != "graphql" || args[2] != "-f" || args[3] != "query="+projectInventoryQuery || args[4] != "-f" || args[5] != "projectID="+projectID {
		return false
	}
	return len(args) == 6 || (len(args) == 8 && args[6] == "-f" && strings.HasPrefix(args[7], "after="))
}

func projectInventoryTestPage(items []projectItem, total int, next bool, cursor string) string {
	nodes := make([]any, len(items))
	for index, item := range items {
		nodes[index] = projectInventoryTestNode(item, index)
	}
	page := map[string]any{"data": map[string]any{"node": map[string]any{"__typename": "ProjectV2", "id": projectID,
		"number": projectNumber, "items": map[string]any{"totalCount": total, "nodes": nodes,
			"pageInfo": map[string]any{"hasNextPage": next, "endCursor": cursor}}}}}
	encoded, err := json.Marshal(page)
	if err != nil {
		panic(fmt.Sprintf("encode test Project page: %v", err))
	}
	return string(encoded)
}

func projectInventoryTestNode(item projectItem, index int) any {
	id := item.ID
	if id == "" {
		id = "fixture-item-" + strconv.Itoa(index+1)
	}
	kind := "DRAFT_ISSUE"
	if item.Content.Type == "Issue" {
		kind = "ISSUE"
	}
	if item.Content.Type == "PullRequest" {
		kind = "PULL_REQUEST"
	}
	content := map[string]any{"__typename": item.Content.Type, "title": item.Content.Title, "url": item.Content.URL,
		"state": item.Content.State, "number": item.Content.Number, "id": "content-" + id}
	if item.Content.Type == "Issue" {
		labels := make([]any, len(item.Labels))
		for labelIndex, label := range item.Labels {
			labels[labelIndex] = map[string]any{"name": label}
		}
		content["repository"] = map[string]any{"nameWithOwner": item.Content.Repository}
		content["labels"] = map[string]any{"totalCount": len(labels), "nodes": labels, "pageInfo": map[string]any{"hasNextPage": false}}
	}
	if item.Content.Title == "" {
		content["title"] = item.Title
	}
	node := map[string]any{"id": id, "type": kind, "content": content}
	for _, field := range []struct{ name, value string }{{"status", item.Status}, {"priority", item.Priority}, {"effort", item.Effort}, {"phase", item.Phase}} {
		if field.value != "" {
			node[field.name] = map[string]any{"__typename": "ProjectV2ItemFieldSingleSelectValue", "name": field.value}
		}
	}
	return node
}

func projectInventoryTestFromLegacy(response string) string {
	var legacy struct {
		Items      []projectItem `json:"items"`
		TotalCount int           `json:"totalCount"`
	}
	if err := json.Unmarshal([]byte(response), &legacy); err != nil {
		panic(fmt.Sprintf("decode legacy test fixture: %v", err))
	}
	return projectInventoryTestPage(legacy.Items, legacy.TotalCount, false, "")
}
