package cli

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/viniolvs/wrks/internal/domain"
	"github.com/viniolvs/wrks/internal/workitems"
)

type fakeWorkItemRunner struct {
	providerID string
	query      workitems.ListQuery
	ref        domain.WorkItemRef
	items      []domain.WorkItem
	item       domain.WorkItem
	err        error
}

func (r *fakeWorkItemRunner) List(_ context.Context, providerID string, query workitems.ListQuery) ([]domain.WorkItem, error) {
	r.providerID, r.query = providerID, query
	return r.items, r.err
}
func (r *fakeWorkItemRunner) Get(_ context.Context, ref domain.WorkItemRef) (domain.WorkItem, error) {
	r.ref = ref
	return r.item, r.err
}

type fakeLinkOpener struct {
	url string
	err error
}

func (o *fakeLinkOpener) Open(_ context.Context, target string) error {
	o.url = target
	return o.err
}

func executeWorkItemCommand(t *testing.T, runner WorkItemRunner, opener LinkOpener, args ...string) (string, error) {
	t.Helper()
	command := NewRootCmd("test", fakeProviderLister{}, nil, runner, opener)
	stdout := new(bytes.Buffer)
	command.SetOut(stdout)
	command.SetErr(new(bytes.Buffer))
	command.SetArgs(args)
	err := command.Execute()
	return stdout.String(), err
}

func TestWorkAndWListAliasesUseSameProviderAndOptions(t *testing.T) {
	for _, command := range []string{"work", "w"} {
		runner := &fakeWorkItemRunner{items: []domain.WorkItem{{Ref: domain.WorkItemRef{Provider: "azure-work", ID: "42"}, Title: "Fix bug", Type: "Bug", State: "Active"}}}
		output, err := executeWorkItemCommand(t, runner, nil, command, "list", "--provider", "azure-work", "--all")
		if err != nil {
			t.Fatalf("%s list error = %v", command, err)
		}
		if runner.providerID != "azure-work" || !runner.query.IncludeComplete || !strings.Contains(output, "azure-work:42") || !strings.Contains(output, "Fix bug") {
			t.Fatalf("%s output=%q provider=%q query=%#v", command, output, runner.providerID, runner.query)
		}
	}
}

func TestWorkListAcceptsShortProviderAndRepeatableFilters(t *testing.T) {
	for _, command := range []string{"work", "w"} {
		runner := &fakeWorkItemRunner{}
		_, err := executeWorkItemCommand(t, runner, nil, command, "list", "-p", "aliare", "--type", "Task", "--type", "Bug", "--state", "PR Aberta", "--state", "In Progress")
		if err != nil {
			t.Fatalf("%s list error = %v", command, err)
		}
		if runner.providerID != "aliare" || !runner.query.IncludeComplete || strings.Join(runner.query.Types, ",") != "Task,Bug" || strings.Join(runner.query.States, ",") != "PR Aberta,In Progress" {
			t.Fatalf("%s provider=%q query=%#v", command, runner.providerID, runner.query)
		}
	}
}

func TestWorkListShortProviderFlagRequiresValue(t *testing.T) {
	_, err := executeWorkItemCommand(t, &fakeWorkItemRunner{}, nil, "w", "list", "-p")
	if err == nil || ExitCode(err) != 2 {
		t.Fatalf("Execute() error = %v", err)
	}
}

func TestWorkListRejectsEmptyTypeAndStateValues(t *testing.T) {
	for _, args := range [][]string{
		{"work", "list", "-p", "aliare", "--type", ""},
		{"work", "list", "-p", "aliare", "--state", " "},
	} {
		_, err := executeWorkItemCommand(t, &fakeWorkItemRunner{}, nil, args...)
		if err == nil || ExitCode(err) != 2 {
			t.Fatalf("args=%q error=%v", args, err)
		}
	}
}

func TestWorkListRequiresProvider(t *testing.T) {
	_, err := executeWorkItemCommand(t, &fakeWorkItemRunner{}, nil, "work", "list")
	if err == nil || ExitCode(err) != 2 || !strings.Contains(err.Error(), "--provider") {
		t.Fatalf("Execute() error = %v", err)
	}
}

func TestWorkShowSupportsQualifiedReferenceAndJSON(t *testing.T) {
	runner := &fakeWorkItemRunner{item: domain.WorkItem{
		Title: "Fix bug", URL: "https://example.test/item/42",
	}}
	output, err := executeWorkItemCommand(t, runner, nil, "w", "show", "azure-work:42", "--json")
	if err != nil {
		t.Fatalf("show error = %v", err)
	}
	if runner.ref.Provider != "azure-work" || runner.ref.ID != "42" || !strings.Contains(output, `"schema_version": 1`) || !strings.Contains(output, `"title": "Fix bug"`) {
		t.Fatalf("show output=%q ref=%#v", output, runner.ref)
	}
}

func TestWorkOpenPrintsURLWhenOpenerFails(t *testing.T) {
	const target = "https://example.test/item/42"
	runner := &fakeWorkItemRunner{item: domain.WorkItem{URL: target}}
	opener := &fakeLinkOpener{err: errors.New("no browser")}
	output, err := executeWorkItemCommand(t, runner, opener, "work", "open", "azure-work:42")
	if err != nil {
		t.Fatalf("open error = %v", err)
	}
	if opener.url != target || !strings.Contains(output, target) {
		t.Fatalf("output=%q opened=%q", output, opener.url)
	}
}

func TestWorkOpenRejectsUnqualifiedReference(t *testing.T) {
	_, err := executeWorkItemCommand(t, &fakeWorkItemRunner{}, nil, "work", "open", "42")
	if err == nil || ExitCode(err) != 2 || !strings.Contains(err.Error(), "provider:id") {
		t.Fatalf("open error = %v", err)
	}
}
