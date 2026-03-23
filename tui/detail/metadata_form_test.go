package detail

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/repo"
	"github.com/hsaksela/intent/schema"
	zone "github.com/lrstanley/bubblezone"
)

func TestMain(m *testing.M) {
	zone.NewGlobal()
	os.Exit(m.Run())
}

func openTestRepo(t *testing.T) *repo.Repository {
	t.Helper()
	r, err := repo.Open("../../testdata/valid_repo/.intent")
	if err != nil {
		t.Fatalf("Open test repo: %v", err)
	}
	return r
}

func TestBuildMetadataForm_Feature(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}

	form := BuildMetadataForm(art, r, 80, 40)
	result := form.Result()

	// Should have fields for identity: title, status.
	for _, name := range []string{"title", "status"} {
		if _, ok := result.Fields[name]; !ok {
			t.Errorf("expected field %q in result.Fields", name)
		}
	}

	// Should have content field: outcome.
	if _, ok := result.Fields["outcome"]; !ok {
		t.Error("expected 'outcome' in result.Fields")
	}

	// Should have list fields: in_scope, out_of_scope.
	for _, name := range []string{"in_scope", "out_of_scope"} {
		if _, ok := result.Lists[name]; !ok {
			t.Errorf("expected list field %q in result.Lists", name)
		}
	}

	// id and type should NOT be in the form.
	if _, ok := result.Fields["id"]; ok {
		t.Error("'id' should be excluded from form")
	}
	if _, ok := result.Fields["type"]; ok {
		t.Error("'type' should be excluded from form")
	}
}

func TestBuildMetadataForm_Scenario(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("SCN-retry-after-timeout")
	if art == nil {
		t.Fatal("SCN-retry-after-timeout not found")
	}

	form := BuildMetadataForm(art, r, 80, 40)
	result := form.Result()

	// Scenarios should have ref field 'feature'.
	if _, ok := result.Fields["feature"]; !ok {
		t.Error("expected 'feature' in result.Fields for scenario")
	}

	// Should have list fields for given/when/then.
	for _, name := range []string{"given", "when", "then"} {
		if _, ok := result.Lists[name]; !ok {
			t.Errorf("expected list field %q in result.Lists", name)
		}
	}
}

func TestBuildMetadataForm_Concept(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("CON-checkout-session")
	if art == nil {
		t.Fatal("CON-checkout-session not found")
	}

	form := BuildMetadataForm(art, r, 80, 40)
	result := form.Result()

	// Should have definition field.
	if _, ok := result.Fields["definition"]; !ok {
		t.Error("expected 'definition' in result.Fields")
	}
}

func TestBuildMetadataForm_Invariant(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("INV-payment-atomicity")
	if art == nil {
		t.Fatal("INV-payment-atomicity not found")
	}

	form := BuildMetadataForm(art, r, 80, 40)
	result := form.Result()

	if _, ok := result.Fields["statement"]; !ok {
		t.Error("expected 'statement' in result.Fields")
	}
}

func TestBuildMetadataForm_FormNotNil(t *testing.T) {
	r := openTestRepo(t)
	for _, artType := range []model.ArtifactType{
		model.TypeFeature, model.TypeConcept, model.TypeScenario,
		model.TypeInvariant,
	} {
		arts := r.ListByType(artType)
		if len(arts) == 0 {
			continue
		}
		art := arts[0]
		form := BuildMetadataForm(art, r, 80, 40)
		result := form.Result()
		if len(result.Fields)+len(result.Lists) == 0 {
			t.Errorf("no fields generated for type %s", artType)
		}
	}
}

func TestBuildMetadataForm_InitDoesNotPanic(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}

	form := BuildMetadataForm(art, r, 80, 40)
	cmd := form.Init()
	// Init should return a blink command for the focused input.
	_ = cmd
}

func TestBuildMetadataForm_ViewRendersWithoutPanic(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}

	form := BuildMetadataForm(art, r, 80, 40)
	view := form.View()
	if view == "" {
		t.Error("expected non-empty view")
	}
}

func TestApplyFormResult_DetectsChanges(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}

	form := BuildMetadataForm(art, r, 80, 40)
	result := form.Result()

	// No changes — should return false.
	if ApplyFormResult(art, result, r) {
		t.Error("expected no changes when form values are unchanged")
	}

	// Modify a field — should return true.
	*result.Fields["title"] = "Modified title"
	if !ApplyFormResult(art, result, r) {
		t.Error("expected changes when title is modified")
	}
}

func TestApplyFormResult_ListChanges(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}

	form := BuildMetadataForm(art, r, 80, 40)
	result := form.Result()

	// Add a new scope item.
	if ptr, ok := result.Lists["in_scope"]; ok {
		*ptr = *ptr + "\nnew scope item"
		if !ApplyFormResult(art, result, r) {
			t.Error("expected changes when list is modified")
		}
	}
}

func TestIsIdentityField(t *testing.T) {
	identity := []string{"id", "title", "status", "created", "updated"}
	for _, name := range identity {
		if !isIdentityField(name) {
			t.Errorf("expected %q to be identity field", name)
		}
	}

	nonIdentity := []string{"outcome", "definition", "feature", "tags", "type"}
	for _, name := range nonIdentity {
		if isIdentityField(name) {
			t.Errorf("did not expect %q to be identity field", name)
		}
	}
}

func TestIsMetadataField(t *testing.T) {
	metadata := []string{"tags", "aliases"}
	for _, name := range metadata {
		if !isMetadataField(name) {
			t.Errorf("expected %q to be metadata field", name)
		}
	}

	nonMetadata := []string{"title", "outcome", "feature", "id"}
	for _, name := range nonMetadata {
		if isMetadataField(name) {
			t.Errorf("did not expect %q to be metadata field", name)
		}
	}
}

func TestIsLongField(t *testing.T) {
	long := []string{"outcome", "definition", "statement", "decision"}
	for _, name := range long {
		if !isLongField(name) {
			t.Errorf("expected %q to be long field", name)
		}
	}

	short := []string{"title", "created", "id", "tags"}
	for _, name := range short {
		if isLongField(name) {
			t.Errorf("did not expect %q to be long field", name)
		}
	}
}

func TestRefHint(t *testing.T) {
	r := openTestRepo(t)

	fd := schema.FieldDef{
		Name:               "touches",
		Type:               schema.IDRefList,
		AllowedTargetTypes: []model.ArtifactType{model.TypeConcept},
	}
	hint := refHint(r, fd)
	if hint == "" {
		t.Error("expected non-empty hint for concept refs")
	}
	if hint == "(no matching artifacts)" {
		t.Error("expected matching concepts to exist")
	}

	// Empty target types should return empty.
	emptyFd := schema.FieldDef{Name: "x", Type: schema.IDRef}
	if refHint(r, emptyFd) != "" {
		t.Error("expected empty hint when no AllowedTargetTypes")
	}
}

func TestFieldCategorization_EveryTypeHasNonEmptyForm(t *testing.T) {
	// Ensure BuildMetadataForm produces at least one field for each artifact type.
	r := openTestRepo(t)

	for artType := range schema.TypeSchema {
		// Build a minimal artifact for this type.
		art := &model.Artifact{
			ID:       "TEST-id",
			Type:     artType,
			Title:    "Test",
			Status:   model.StatusDraft,
			Metadata: map[string]any{"id": "TEST-id", "type": string(artType), "title": "Test", "status": "draft"},
		}
		form := BuildMetadataForm(art, r, 80, 40)
		result := form.Result()
		if len(result.Fields)+len(result.Lists) == 0 {
			t.Errorf("no fields generated for type %s", artType)
		}
	}
}

func TestSplitLines(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"", nil},
		{"  ", nil},
		{"a\nb\nc", []string{"a", "b", "c"}},
		{"a\n\nb", []string{"a", "b"}},
		{"  a  \n  b  ", []string{"a", "b"}},
	}

	for _, tt := range tests {
		got := splitLines(tt.input)
		if !stringSliceEqual(got, tt.expected) {
			t.Errorf("splitLines(%q) = %v, want %v", tt.input, got, tt.expected)
		}
	}
}

func TestStringSliceEqual(t *testing.T) {
	if !stringSliceEqual(nil, nil) {
		t.Error("nil == nil should be true")
	}
	if !stringSliceEqual([]string{"a"}, []string{"a"}) {
		t.Error("same slices should be equal")
	}
	if stringSliceEqual([]string{"a"}, []string{"b"}) {
		t.Error("different slices should not be equal")
	}
	if stringSliceEqual([]string{"a"}, []string{"a", "b"}) {
		t.Error("different lengths should not be equal")
	}
}

func TestColumnLayout_ShortFieldsGrouped(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}

	form := BuildMetadataForm(art, r, 80, 40)

	// Find layout rows for the fields.
	rowsByName := make(map[string]int)
	for _, f := range form.fields {
		rowsByName[f.Name] = f.LayoutRow
	}

	// created and updated are auto-managed, so they should not be in the form.
	if _, ok := rowsByName["created"]; ok {
		t.Error("'created' should not be in the edit form")
	}
	if _, ok := rowsByName["updated"]; ok {
		t.Error("'updated' should not be in the edit form")
	}

	// title should be on its own row (not short).
	if titleRow, ok := rowsByName["title"]; ok {
		if statusRow, ok2 := rowsByName["status"]; ok2 {
			if titleRow == statusRow {
				t.Error("title and status should not be on the same row")
			}
		}
	}
}

func TestFieldCategories(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}

	form := BuildMetadataForm(art, r, 80, 40)

	categories := make(map[string]string)
	for _, f := range form.fields {
		categories[f.Name] = f.Category
	}

	// Identity fields.
	for _, name := range []string{"title", "status"} {
		if categories[name] != "identity" {
			t.Errorf("expected %q category 'identity', got %q", name, categories[name])
		}
	}

	// Content fields.
	if categories["outcome"] != "content" {
		t.Errorf("expected 'outcome' category 'content', got %q", categories["outcome"])
	}

	// Ref fields (touches).
	if categories["touches"] != "refs" {
		t.Errorf("expected 'touches' category 'refs', got %q", categories["touches"])
	}

	// Metadata fields.
	if cat, ok := categories["tags"]; ok && cat != "metadata" {
		t.Errorf("expected 'tags' category 'metadata', got %q", cat)
	}
}

func TestEnumField_StatusHasOptions(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}

	form := BuildMetadataForm(art, r, 80, 40)

	for _, f := range form.fields {
		if f.Name == "status" {
			if f.Kind != fieldEnum {
				t.Error("expected status to be an enum field")
			}
			if len(f.EnumOpts) == 0 {
				t.Error("expected status to have enum options")
			}
			return
		}
	}
	t.Error("status field not found in form")
}

// --- Creation form tests ---

func TestBuildCreationForm_IncludesID(t *testing.T) {
	r := openTestRepo(t)
	form := BuildCreationForm(model.TypeFeature, r, 80, 40)
	result := form.Result()

	if _, ok := result.Fields["id"]; !ok {
		t.Error("expected 'id' in creation form result.Fields")
	}
}

func TestBuildCreationForm_ExcludesType(t *testing.T) {
	r := openTestRepo(t)
	form := BuildCreationForm(model.TypeFeature, r, 80, 40)
	result := form.Result()

	if _, ok := result.Fields["type"]; ok {
		t.Error("'type' should not be in creation form result.Fields")
	}
}

func TestBuildCreationForm_DefaultStatus(t *testing.T) {
	r := openTestRepo(t)
	form := BuildCreationForm(model.TypeFeature, r, 80, 40)
	result := form.Result()

	if statusPtr, ok := result.Fields["status"]; ok {
		if *statusPtr != "draft" {
			t.Errorf("expected status 'draft', got %q", *statusPtr)
		}
	} else {
		t.Error("expected 'status' in creation form result.Fields")
	}
}

func TestBuildCreationForm_CreatedNotInForm(t *testing.T) {
	r := openTestRepo(t)
	form := BuildCreationForm(model.TypeFeature, r, 80, 40)
	result := form.Result()

	// created and updated are auto-managed, not in form.
	if _, ok := result.Fields["created"]; ok {
		t.Error("'created' should not be in creation form (auto-managed)")
	}
	if _, ok := result.Fields["updated"]; ok {
		t.Error("'updated' should not be in creation form (auto-managed)")
	}
}

func TestBuildCreationForm_AllTypes(t *testing.T) {
	r := openTestRepo(t)
	for _, artType := range []model.ArtifactType{
		model.TypeFeature, model.TypeConcept, model.TypeScenario,
		model.TypeNote, model.TypeInvariant,
	} {
		form := BuildCreationForm(artType, r, 80, 40)
		result := form.Result()
		if len(result.Fields)+len(result.Lists) == 0 {
			t.Errorf("no fields generated for creation form type %s", artType)
		}
		if form.Mode() != FormModeCreate {
			t.Errorf("expected FormModeCreate for creation form, got %d", form.Mode())
		}
	}
}

func TestBuildCreationForm_SetFieldValue(t *testing.T) {
	r := openTestRepo(t)
	form := BuildCreationForm(model.TypeScenario, r, 80, 40)

	form.SetFieldValue("feature", "FEAT-checkout-retry")
	result := form.Result()

	if fPtr, ok := result.Fields["feature"]; ok {
		if *fPtr != "FEAT-checkout-retry" {
			t.Errorf("expected feature 'FEAT-checkout-retry', got %q", *fPtr)
		}
	} else {
		t.Error("expected 'feature' in creation form result.Fields")
	}
}

func TestBuildCreationForm_ViewRendersWithoutPanic(t *testing.T) {
	r := openTestRepo(t)
	form := BuildCreationForm(model.TypeFeature, r, 80, 40)
	view := form.View()
	if view == "" {
		t.Error("expected non-empty view for creation form")
	}
}

func TestDeriveID(t *testing.T) {
	tests := []struct {
		artType  model.ArtifactType
		title    string
		expected string
	}{
		{model.TypeFeature, "Checkout Retry", "FEAT-checkout-retry"},
		{model.TypeScenario, "", "SCN-"},
		{model.TypeConcept, "Special Ch@rs!", "CON-special-chrs"},
		{model.TypeNote, "A simple note", "NOTE-a-simple-note"},
		{model.TypeInvariant, "Must be valid", "INV-must-be-valid"},
	}

	for _, tt := range tests {
		got := deriveID(tt.artType, tt.title)
		if got != tt.expected {
			t.Errorf("deriveID(%s, %q) = %q, want %q", tt.artType, tt.title, got, tt.expected)
		}
	}
}

func TestRefFieldsHaveCompletions(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}

	form := BuildMetadataForm(art, r, 80, 40)

	// touches is IDRefList targeting Concepts — should have completions.
	for _, f := range form.fields {
		if f.Name == "touches" {
			if len(f.Completions) == 0 {
				t.Error("expected 'touches' to have completions (concepts should exist)")
			}
			return
		}
	}
	t.Error("'touches' field not found in form")
}

func TestRefFieldsFilterCompletions(t *testing.T) {
	completions := []string{"FEAT-checkout-retry", "FEAT-login", "CON-session"}

	// Empty filter returns all.
	got := filterCompletions(completions, "")
	if len(got) != 3 {
		t.Errorf("expected 3 completions for empty filter, got %d", len(got))
	}

	// Substring match (partial, not exact).
	got = filterCompletions(completions, "checkout")
	if len(got) != 1 || got[0] != "FEAT-checkout-retry" {
		t.Errorf("expected [FEAT-checkout-retry], got %v", got)
	}

	// Exact match is excluded (already selected).
	got = filterCompletions(completions, "CON-session")
	if len(got) != 0 {
		t.Errorf("exact match should be excluded, got %v", got)
	}

	// Case-insensitive partial match.
	got = filterCompletions(completions, "CON")
	if len(got) != 1 || got[0] != "CON-session" {
		t.Errorf("expected [CON-session], got %v", got)
	}

	// No match.
	got = filterCompletions(completions, "nonexistent")
	if len(got) != 0 {
		t.Errorf("expected 0 completions, got %d", len(got))
	}
}

// --- Interaction tests ---
// These simulate key sequences and assert the form state after each step.

// helper: build a form and find the field index by name.
func fieldIndex(form *MetadataForm, name string) int {
	for i, f := range form.fields {
		if f.Name == name {
			return i
		}
	}
	return -1
}

// helper: simulate a key press and return the updated form.
func pressKey(form MetadataForm, keyType tea.KeyType) MetadataForm {
	msg := tea.KeyMsg(tea.Key{Type: keyType})
	form, _ = form.Update(msg)
	return form
}

// helper: simulate typing a rune.
func pressRune(form MetadataForm, r rune) MetadataForm {
	msg := tea.KeyMsg(tea.Key{Type: tea.KeyRunes, Runes: []rune{r}})
	form, _ = form.Update(msg)
	return form
}

func TestInteraction_TabAcceptsThenTabMovesOn(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}
	form := BuildMetadataForm(art, r, 80, 40)

	// Use "supersedes" (IDRef / textinput, empty by default).
	idx := fieldIndex(&form, "supersedes")
	if idx < 0 {
		t.Fatal("supersedes field not found")
	}
	form.focusField(idx)

	f := &form.fields[idx]
	t.Logf("focused supersedes: value=%q, filtered=%d, idx=%d",
		f.Input.Value(), len(f.filteredCompletions), f.completionIdx)

	if len(f.filteredCompletions) == 0 {
		t.Fatal("expected completions on supersedes (empty field shows all)")
	}

	// Step 1: Tab accepts the completion.
	firstCompletion := f.filteredCompletions[0]
	form = pressKey(form, tea.KeyTab)
	f = &form.fields[idx]

	t.Logf("after accept: value=%q, filtered=%d", f.Input.Value(), len(f.filteredCompletions))

	if f.Input.Value() != firstCompletion {
		t.Errorf("expected value %q after tab-accept, got %q",
			firstCompletion, f.Input.Value())
	}
	if len(f.filteredCompletions) != 0 {
		t.Errorf("completions should be dismissed, got %d", len(f.filteredCompletions))
	}

	// Step 2: Tab should submit (supersedes is last field).
	// The key point: it does NOT re-accept, it actually proceeds.
	prevCursor := form.cursor
	form = pressKey(form, tea.KeyTab)
	t.Logf("after second tab: prevCursor=%d, cursor=%d", prevCursor, form.cursor)
}

func TestInteraction_EnterAcceptsThenTabMoves(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}
	form := BuildMetadataForm(art, r, 80, 40)

	// Use supersedes (empty, IDRef).
	idx := fieldIndex(&form, "supersedes")
	if idx < 0 {
		t.Fatal("supersedes field not found")
	}
	form.focusField(idx)

	f := &form.fields[idx]
	if len(f.filteredCompletions) == 0 {
		t.Fatal("expected completions on supersedes")
	}

	// Enter accepts the completion.
	firstCompletion := f.filteredCompletions[0]
	form = pressKey(form, tea.KeyEnter)
	f = &form.fields[idx]

	t.Logf("after enter: value=%q, filtered=%d, cursor=%d",
		f.Input.Value(), len(f.filteredCompletions), form.cursor)

	if f.Input.Value() != firstCompletion {
		t.Errorf("expected value %q, got %q", firstCompletion, f.Input.Value())
	}

	// Completions should be dismissed, cursor stays.
	if len(f.filteredCompletions) != 0 {
		t.Errorf("expected completions dismissed, got %d", len(f.filteredCompletions))
	}
	if form.cursor != idx {
		t.Errorf("enter-accept should not move cursor, expected %d got %d", idx, form.cursor)
	}

	// Tab should proceed (submit, since supersedes is last).
	prevCursor := form.cursor
	form = pressKey(form, tea.KeyTab)
	t.Logf("after tab: prevCursor=%d, cursor=%d", prevCursor, form.cursor)
}

func TestInteraction_CompletionsReappearAfterForwarding(t *testing.T) {
	// This test checks the core bug: after accepting a completion, does a
	// subsequent forwarded event (like a rune) cause completions to reappear?
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}
	form := BuildMetadataForm(art, r, 80, 40)

	idx := fieldIndex(&form, "supersedes")
	form.focusField(idx)

	// Accept the completion via tab.
	form = pressKey(form, tea.KeyTab)

	// Now the value is e.g. "FEAT-checkout-retry" and completions should be gone.
	f := &form.fields[idx]
	t.Logf("after accept: value=%q, filtered=%d, completionIdx=%d",
		f.Input.Value(), len(f.filteredCompletions), f.completionIdx)

	if len(f.filteredCompletions) != 0 {
		t.Errorf("BUG: completions reappeared after accept! got %d completions: %v",
			len(f.filteredCompletions), f.filteredCompletions)
	}
}

func TestInteraction_CompletionsReappearAfterBlinkEvent(t *testing.T) {
	// After accepting a completion, simulate a non-key event being forwarded
	// to the field (like a cursor blink). This is what happens in real usage.
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}
	form := BuildMetadataForm(art, r, 80, 40)

	// Use "supersedes" (IDRef / textinput) to test input path.
	idx := fieldIndex(&form, "supersedes")
	form.focusField(idx)

	f := &form.fields[idx]
	t.Logf("before accept: value=%q, filtered=%d", f.Input.Value(), len(f.filteredCompletions))

	// Tab accepts the completion.
	form = pressKey(form, tea.KeyTab)
	f = &form.fields[idx]
	t.Logf("after accept: value=%q, filtered=%d", f.Input.Value(), len(f.filteredCompletions))

	// Simulate a cursor blink message being forwarded.
	// Blink events are not KeyMsg, so they skip our key handling and go
	// straight to the forwarding section.
	blinkMsg := f.Input.Cursor.BlinkCmd()
	if blinkMsg != nil {
		bm := blinkMsg()
		form, _ = form.Update(bm)
	}

	f = &form.fields[idx]
	t.Logf("after blink: value=%q, filtered=%d, completionIdx=%d",
		f.Input.Value(), len(f.filteredCompletions), f.completionIdx)

	if len(f.filteredCompletions) != 0 {
		t.Errorf("BUG: completions reappeared after blink! got %d: %v",
			len(f.filteredCompletions), f.filteredCompletions)
	}

	// Now Tab should move, not re-accept.
	prevCursor := form.cursor
	form = pressKey(form, tea.KeyTab)
	t.Logf("after tab: prevCursor=%d, cursor=%d", prevCursor, form.cursor)

	// supersedes is last field (idx 9), so Tab should submit.
	// The key test is that it doesn't get stuck re-accepting.
	// If it DID reappear, Tab would accept again and cursor wouldn't change.
}

func TestInteraction_TextareaCompletionsAfterBlinkEvent(t *testing.T) {
	// Same blink test but for textarea ref fields.
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}
	form := BuildMetadataForm(art, r, 80, 40)

	idx := fieldIndex(&form, "touches")
	form.focusField(idx)

	// Accept.
	form = pressKey(form, tea.KeyTab)
	f := &form.fields[idx]
	t.Logf("after accept: value=%q, filtered=%d", f.TextArea.Value(), len(f.filteredCompletions))

	// Simulate forwarded event — any non-key msg will reach the forwarding section.
	// Use a simple window size msg as a generic non-key event.
	form, _ = form.Update(tea.WindowSizeMsg{Width: 80, Height: 40})

	f = &form.fields[idx]
	t.Logf("after forwarded event: filtered=%d, completionIdx=%d",
		len(f.filteredCompletions), f.completionIdx)

	if len(f.filteredCompletions) != 0 {
		t.Errorf("BUG: textarea completions reappeared after forwarded event! got %d: %v",
			len(f.filteredCompletions), f.filteredCompletions)
	}
}

func TestInteraction_TextareaRefAutocompletTabAccept(t *testing.T) {
	r := openTestRepo(t)
	// Use a creation form so the textarea starts empty.
	form := BuildCreationForm(model.TypeFeature, r, 80, 40)

	// "touches" is IDRefList (textarea) targeting concepts.
	idx := fieldIndex(&form, "touches")
	if idx < 0 {
		t.Fatal("touches field not found")
	}
	form.focusField(idx)

	f := &form.fields[idx]
	t.Logf("touches: kind=%d, completions=%d, filtered=%d",
		f.Kind, len(f.Completions), len(f.filteredCompletions))

	if f.Kind != fieldTextArea {
		t.Fatalf("expected touches to be textarea, got kind=%d", f.Kind)
	}
	if len(f.filteredCompletions) == 0 {
		t.Fatal("expected completions on empty touches textarea")
	}

	// Tab should accept the first completion.
	firstCompletion := f.filteredCompletions[0]
	form = pressKey(form, tea.KeyTab)
	f = &form.fields[idx]

	val := f.TextArea.Value()
	t.Logf("after tab-accept touches: value=%q, filtered=%d", val, len(f.filteredCompletions))

	if !strings.Contains(val, firstCompletion) {
		t.Errorf("expected textarea to contain %q, got %q", firstCompletion, val)
	}

	// Completions should be dismissed.
	if len(f.filteredCompletions) != 0 {
		t.Errorf("completions should be dismissed after accept, got %d", len(f.filteredCompletions))
	}

	// Tab should now move to the next field.
	form = pressKey(form, tea.KeyTab)
	if form.cursor == idx {
		t.Error("second Tab should move to next field after textarea accept")
	}
}

func TestSupersedes_HasCompletions(t *testing.T) {
	r := openTestRepo(t)
	art := r.GetByID("FEAT-checkout-retry")
	if art == nil {
		t.Fatal("FEAT-checkout-retry not found")
	}

	form := BuildMetadataForm(art, r, 80, 40)

	for _, f := range form.fields {
		if f.Name == "supersedes" {
			if len(f.Completions) == 0 {
				t.Error("expected 'supersedes' to have completions (features should exist)")
			}
			return
		}
	}
	t.Error("'supersedes' field not found in form")
}
