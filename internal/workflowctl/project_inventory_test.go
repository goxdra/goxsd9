package workflowctl

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
)

func inventoryDrafts(first, count int) []projectItem {
	items := make([]projectItem, count)
	for index := range items {
		id := strconv.Itoa(first + index)
		items[index] = projectItem{ID: "item-" + id, Content: projectContent{Type: "DraftIssue", Title: "Draft " + id}}
	}
	return items
}

func inventoryPages(count int) []string {
	if count == 0 {
		return []string{projectInventoryTestPage(nil, 0, false, "")}
	}
	var pages []string
	for first := 0; first < count; first += projectInventoryPageSize {
		end := first + projectInventoryPageSize
		if end > count {
			end = count
		}
		next := end < count
		pages = append(pages, projectInventoryTestPage(inventoryDrafts(first+1, end-first), count, next, fmt.Sprintf("cursor-%d", end)))
	}
	return pages
}

func inventoryPageApp(t *testing.T, pages []string, failurePage int, cause error, output *bytes.Buffer, calls *[]string) app {
	t.Helper()
	pageIndex := 0
	return app{ctx: context.Background(), stdout: output, executeCommand: func(_ string, _ io.Reader, name string, args ...string) (string, error) {
		call := name + " " + strings.Join(args, " ")
		*calls = append(*calls, call)
		if call == "git rev-parse --show-toplevel" {
			return "/repo", nil
		}
		if projectInventoryTestCommand(name, args) {
			return inventoryTestNextPage(args, pages, &pageIndex, failurePage, cause)
		}
		if call == "gh project field-list 1 --owner goxdra --format json" {
			return `{"fields":[]}`, nil
		}
		if call == "git ls-remote --heads origin refs/heads/agent/*" {
			return "", nil
		}
		return "", fmt.Errorf("unexpected command: %s", call)
	}}
}

func inventoryTestNextPage(args []string, pages []string, pageIndex *int, failurePage int, cause error) (string, error) {
	if *pageIndex > 0 {
		want := "after=cursor-" + strconv.Itoa(*pageIndex*projectInventoryPageSize)
		if args[len(args)-1] != want {
			return "", fmt.Errorf("cursor argument = %q, want %q", args[len(args)-1], want)
		}
	}
	*pageIndex++
	if *pageIndex == failurePage {
		return "", cause
	}
	if *pageIndex > len(pages) {
		return "", fmt.Errorf("unexpected Project page %d", *pageIndex)
	}
	return pages[*pageIndex-1], nil
}

func TestProjectInventoryCompleteBoundaries(t *testing.T) {
	for _, count := range []int{0, 1, 100, 500, 501, 602} {
		for _, command := range []string{"sync", "backlog"} {
			t.Run(fmt.Sprintf("%d/%s", count, command), func(t *testing.T) {
				assertCompleteInventoryCommand(t, count, command)
			})
		}
	}
}

func assertCompleteInventoryCommand(t *testing.T, count int, command string) {
	t.Helper()
	var output bytes.Buffer
	var calls []string
	pages := inventoryPages(count)
	application := inventoryPageApp(t, pages, 0, nil, &output, &calls)
	args := []string{"sync"}
	if command == "backlog" {
		args = []string{"backlog", "health", "--format", "json"}
	}
	err := application.run(args)
	if command == "sync" && (err != nil || !strings.Contains(output.String(), "0 change(s)")) {
		t.Fatalf("sync complete inventory = (%q, %v)", output.String(), err)
	}
	if command == "backlog" && (err == nil || !strings.Contains(err.Error(), "ready-work buffer is below target") || !strings.Contains(output.String(), `"counts":{"ready":0`)) {
		t.Fatalf("health complete inventory = (%q, %v)", output.String(), err)
	}
	reads := 0
	for _, call := range calls {
		if strings.HasPrefix(call, "gh api graphql -f query="+projectInventoryQuery) {
			reads++
		}
	}
	if reads != len(pages) {
		t.Fatalf("Project page reads = %d, want %d", reads, len(pages))
	}
}

func TestProjectInventoryReadPreservesOrderAcrossPages(t *testing.T) {
	for repeat := 0; repeat < 2; repeat++ {
		var output bytes.Buffer
		var calls []string
		application := inventoryPageApp(t, inventoryPages(501), 0, nil, &output, &calls)
		list, err := application.projectItems("/repo")
		if err != nil || len(list.Items) != 501 {
			t.Fatalf("repeat %d: inventory = (%d, %v)", repeat, len(list.Items), err)
		}
		for index, item := range list.Items {
			want := "item-" + strconv.Itoa(index+1)
			if item.ID != want {
				t.Fatalf("repeat %d item %d = %q, want %q", repeat, index, item.ID, want)
			}
		}
	}
}

func TestPickFindsReadyIssueAfterFiveHundredProjectItems(t *testing.T) {
	items := []projectItem{{ID: "tail", Content: projectContent{Type: "Issue", Number: 999, Repository: repositoryKey,
		Title: "Tail issue", URL: "https://example.test/999"}, Status: "Ready", Effort: "M", Priority: "P1", Phase: "Bootstrap"}}
	pages := inventoryPages(500)
	last := projectInventoryTestPage(items, 501, false, "")
	for index := range pages {
		pages[index] = strings.Replace(pages[index], `"totalCount":500`, `"totalCount":501`, 1)
	}
	pages[len(pages)-1] = strings.Replace(pages[len(pages)-1], `"hasNextPage":false`, `"hasNextPage":true`, 1)
	pages = append(pages, last)
	var output bytes.Buffer
	var calls []string
	application := inventoryPageApp(t, pages, 0, nil, &output, &calls)
	baseCommand := application.executeCommand
	application.executeCommand = func(dir string, input io.Reader, name string, args ...string) (string, error) {
		if name == "gh" && len(args) > 3 && args[3] == "query="+issueRelationsQuery {
			calls = append(calls, "issue relations")
			return `{"data":{"repository":{"issue":{"createdAt":"2026-12-03T00:00:00Z","blockedBy":{"nodes":[]},"blocking":{"nodes":[]}}}}}`, nil
		}
		return baseCommand(dir, input, name, args...)
	}
	candidates, err := application.pickCandidates("/repo")
	if err != nil || len(candidates) != 1 || candidates[0].Number != 999 || candidates[0].Title != "Tail issue" ||
		candidates[0].URL != "https://example.test/999" || candidates[0].Priority != "P1" || calls[len(calls)-1] != "issue relations" {
		t.Fatalf("tail selection = (%#v, %v), calls %v", candidates, err, calls)
	}
}

func TestProjectInventoryCopiesIssueFactsAndKeepsOtherItems(t *testing.T) {
	items := []projectItem{
		{ID: "foreign", Content: projectContent{Type: "Issue", Number: 8, Repository: "other/repo", Title: "Foreign", URL: "https://example.test/8", State: "OPEN"}, Status: "Ready"},
		{ID: "pull", Content: projectContent{Type: "PullRequest", Title: "PR"}, Status: "Ready"},
		{ID: "draft", Content: projectContent{Type: "DraftIssue", Title: "Draft"}},
		{ID: "canonical", Content: projectContent{Type: "Issue", Number: 9, Repository: repositoryKey, Title: "Nine", URL: "https://example.test/9", State: "OPEN"},
			Labels: []string{"needs-human", "area/workflow"}, Status: "Ready", Priority: "P1", Effort: "M", Phase: "Bootstrap"},
	}
	var output bytes.Buffer
	var calls []string
	application := inventoryPageApp(t, []string{projectInventoryTestPage(items, len(items), false, "")}, 0, nil, &output, &calls)
	list, err := application.projectItems("/repo")
	if err != nil || len(list.Items) != len(items) {
		t.Fatalf("inventory = (%#v, %v)", list, err)
	}
	for index, want := range items {
		got := list.Items[index]
		if got.ID != want.ID || got.Content.Type != want.Content.Type || got.Title != want.Content.Title {
			t.Fatalf("item %d = %#v, want ordered identity/title %#v", index, got, want)
		}
	}
	got := list.Items[3]
	if got.Content.Number != 9 || got.Content.Repository != repositoryKey || got.Content.URL != "https://example.test/9" || got.Content.State != "OPEN" ||
		got.Status != "Ready" || got.Priority != "P1" || got.Effort != "M" || got.Phase != "Bootstrap" ||
		len(got.Labels) != 2 || got.Labels[0] != "needs-human" || got.Labels[1] != "area/workflow" || readyIssueEligible(got) {
		t.Fatalf("copied canonical Issue facts = %#v", got)
	}
}

func TestProjectInventoryRefusesDuplicateCanonicalIssue(t *testing.T) {
	items := []projectItem{
		{ID: "first", Content: projectContent{Type: "Issue", Number: 7, Repository: repositoryKey}},
		{ID: "second", Content: projectContent{Type: "Issue", Number: 7, Repository: repositoryKey}},
	}
	var output bytes.Buffer
	var calls []string
	application := inventoryPageApp(t, []string{projectInventoryTestPage(items, 2, false, "")}, 0, nil, &output, &calls)
	list, err := application.projectItems("/repo")
	if err == nil || !strings.Contains(err.Error(), "duplicate canonical Issue item for issue #7") || list.Items != nil {
		t.Fatalf("duplicate inventory = (%#v, %v)", list, err)
	}
}

type inventoryFailureCase struct {
	name  string
	first string
	page  string
	cause error
	want  string
}

func TestProjectInventoryCommandsRefuseIncompleteLaterPages(t *testing.T) {
	first := projectInventoryTestPage(inventoryDrafts(1, 100), 101, true, "cursor-100")
	complete := projectInventoryTestPage(inventoryDrafts(101, 1), 101, false, "")
	tests := []inventoryFailureCase{
		{name: "truncated", page: strings.Replace(complete, `"totalCount":101`, `"totalCount":102`, 1), want: "totalCount changed"},
		{name: "missing pageInfo", page: strings.Replace(complete, `"pageInfo":{"endCursor":"","hasNextPage":false}`, `"pageInfo":null`, 1), want: "incomplete Project item connection"},
		{name: "missing nodes", page: strings.Replace(complete, `"nodes":[`, `"nodes":null,"unused":[`, 1), want: "incomplete Project item connection"},
		{name: "duplicate item", page: projectInventoryTestPage(inventoryDrafts(100, 1), 101, false, ""), want: "duplicate Project item"},
		{name: "terminal short", page: projectInventoryTestPage(nil, 101, false, ""), want: "totalCount 101, returned 100"},
		{name: "partial GraphQL error", page: strings.Replace(complete, `"data":`, `"errors":[{"message":"API quota"}],"data":`, 1), want: "API quota"},
		{name: "API failure", cause: errors.New("API unavailable"), want: "API unavailable"},
		{name: "successor after total", page: projectInventoryTestPage(inventoryDrafts(101, 1), 101, true, "cursor-101"), want: "successor after totalCount"},
		{name: "repeated cursor", first: projectInventoryTestPage(inventoryDrafts(1, 100), 102, true, "cursor-100"), page: projectInventoryTestPage(inventoryDrafts(101, 1), 102, true, "cursor-100"), want: "cursor did not advance"},
	}
	for _, test := range tests {
		for _, command := range []string{"sync", "backlog", "pick"} {
			t.Run(test.name+"/"+command, func(t *testing.T) {
				assertIncompleteInventoryCommand(t, first, test, command)
			})
		}
	}
}

func assertIncompleteInventoryCommand(t *testing.T, first string, test inventoryFailureCase, command string) {
	t.Helper()
	var output bytes.Buffer
	var calls []string
	if test.first != "" {
		first = test.first
	}
	failurePage := 0
	if test.cause != nil {
		failurePage = 2
	}
	application := inventoryPageApp(t, []string{first, test.page}, failurePage, test.cause, &output, &calls)
	var err error
	var selected []pickCandidate
	switch command {
	case "sync":
		err = application.run([]string{"sync"})
	case "backlog":
		err = application.run([]string{"backlog", "health", "--format", "json"})
	case "pick":
		selected, err = application.pickCandidates("/repo")
	}
	assertIncompleteInventoryResult(t, test, command, output.String(), calls, selected, err)
}

func assertIncompleteInventoryResult(t *testing.T, test inventoryFailureCase, command, output string, calls []string, selected []pickCandidate, err error) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), test.want) {
		t.Fatalf("%s error = %v, want %q", command, err, test.want)
	}
	if test.cause != nil && !errors.Is(err, test.cause) {
		t.Fatalf("%s error = %v, want preserved cause %v", command, err, test.cause)
	}
	wantDisposition := operationDispositionTerminal
	if test.cause != nil || test.name == "partial GraphQL error" {
		wantDisposition = operationDispositionRetryable
	}
	if got := operationDispositionOf(err); got != wantDisposition {
		t.Fatalf("%s disposition = %d, want %d", command, got, wantDisposition)
	}
	if selected != nil {
		t.Fatalf("pick returned partial candidates: %#v", selected)
	}
	if command == "backlog" && output != "" {
		t.Fatalf("health rendered partial report: %q", output)
	}
	for _, call := range calls {
		if strings.Contains(call, "item-edit") || strings.Contains(call, "field-list") || strings.Contains(call, "ls-remote") {
			t.Fatalf("lifecycle call after incomplete inventory: %s", call)
		}
	}
}

func TestProjectInventoryCursorAndShapeFaults(t *testing.T) {
	base := projectInventoryTestPage(inventoryDrafts(1, 1), 2, true, "cursor-1")
	tests := []struct{ name, page, want string }{
		{"missing cursor", strings.Replace(base, `"endCursor":"cursor-1"`, `"endCursor":null`, 1), "cursor did not advance"},
		{"empty successor", projectInventoryTestPage(nil, 2, true, "cursor-1"), "empty Project item page"},
		{"negative total", strings.Replace(base, `"totalCount":2`, `"totalCount":-1`, 1), "negative totalCount"},
		{"null Project", strings.Replace(base, `"node":{`, `"node":null,"unused":{`, 1), "Project identity"},
		{"missing hasNext", strings.Replace(base, `"hasNextPage":true`, `"hasNextPage":null`, 1), "incomplete Project item connection"},
		{"bad issue identity", projectInventoryTestPage([]projectItem{{ID: "x", Content: projectContent{Type: "Issue"}}}, 1, false, ""), "malformed Issue identity"},
		{"truncated labels", strings.Replace(projectInventoryTestPage([]projectItem{{ID: "x", Content: projectContent{Type: "Issue", Number: 7, Repository: repositoryKey}}}, 1, false, ""), `"hasNextPage":false`, `"hasNextPage":true`, 1), "incomplete Issue labels"},
		{"malformed field", strings.Replace(projectInventoryTestPage([]projectItem{{ID: "x", Content: projectContent{Type: "DraftIssue"}, Status: "Ready"}}, 1, false, ""), `"__typename":"ProjectV2ItemFieldSingleSelectValue","name":"Ready"`, `"__typename":"ProjectV2ItemFieldTextValue","name":"Ready"`, 1), "malformed Status field"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			var calls []string
			application := inventoryPageApp(t, []string{test.page}, 0, nil, &output, &calls)
			list, err := application.projectItems("/repo")
			if err == nil || !strings.Contains(err.Error(), test.want) || list.Items != nil {
				t.Fatalf("inventory = (%v, %v), want %q and nil items", list, err, test.want)
			}
		})
	}
}

func TestProjectInventoryMalformedJSONPreservesCause(t *testing.T) {
	var output bytes.Buffer
	var calls []string
	page := strings.Replace(projectInventoryTestPage(nil, 0, false, ""), `"totalCount":0`, `"totalCount":"zero"`, 1)
	application := inventoryPageApp(t, []string{page}, 0, nil, &output, &calls)
	_, err := application.projectItems("/repo")
	var typeError *json.UnmarshalTypeError
	if !errors.As(err, &typeError) {
		t.Fatalf("malformed total error = %v, want JSON type cause", err)
	}
}
