package repo

import (
	"sort"

	"github.com/hsaksela/intent/model"
)

// Trace returns a typed semantic trace centered on one artifact.
func (r *Repository) Trace(id string) model.TraceReport {
	root := r.GetByID(id)
	if root == nil {
		return model.TraceReport{}
	}

	report := model.TraceReport{
		Root: artifactSummary(root),
	}

	for _, ref := range r.RefsFrom(id) {
		target := r.GetByID(ref.TargetID)
		if target == nil {
			continue
		}

		switch ref.Field {
		case "feature":
			switch root.Type {
			case model.TypeScenario:
				report.Specifies = appendLink(report.Specifies, target, ref.Field)
			case model.TypeNote:
				report.Explains = appendLink(report.Explains, target, ref.Field)
			}
		case "applies_to":
			report.Constrains = appendLink(report.Constrains, target, ref.Field)
		case "supersedes":
			report.Supersedes = appendLink(report.Supersedes, target, ref.Field)
		}
	}

	for _, ref := range r.BacklinksTo(id) {
		source := r.GetByID(ref.SourceID)
		if source == nil {
			continue
		}

		switch ref.Field {
		case "feature":
			switch source.Type {
			case model.TypeScenario:
				report.SpecifiedBy = appendLink(report.SpecifiedBy, source, ref.Field)
			case model.TypeNote:
				report.ExplainedBy = appendLink(report.ExplainedBy, source, ref.Field)
			}
		case "applies_to":
			if source.Type == model.TypeInvariant {
				report.ConstrainedBy = appendLink(report.ConstrainedBy, source, ref.Field)
			}
		case "verified_by":
			if root.Type == model.TypeScenario && source.Type == model.TypeInvariant {
				report.Verifies = appendLink(report.Verifies, source, ref.Field)
			}
		case "supersedes":
			report.SupersededBy = appendLink(report.SupersededBy, source, ref.Field)
		}
	}

	report.VerifiedBy = r.VerificationEvidence(id)

	sortTraceLinks(report.Specifies)
	sortTraceLinks(report.SpecifiedBy)
	sortTraceLinks(report.Explains)
	sortTraceLinks(report.ExplainedBy)
	sortTraceLinks(report.Constrains)
	sortTraceLinks(report.ConstrainedBy)
	sortTraceLinks(report.Verifies)
	sortTraceLinks(report.Supersedes)
	sortTraceLinks(report.SupersededBy)
	sortVerificationEvidence(report.VerifiedBy)

	return report
}

// VerificationEvidence returns invariant-to-scenario evidence centered on one artifact.
func (r *Repository) VerificationEvidence(id string) []model.VerificationEvidence {
	root := r.GetByID(id)
	if root == nil {
		return nil
	}

	var evidence []model.VerificationEvidence
	seen := make(map[string]bool)

	add := func(inv, scn *model.Artifact) {
		if inv == nil || scn == nil {
			return
		}
		key := inv.ID + "\x00" + scn.ID
		if seen[key] {
			return
		}
		seen[key] = true
		evidence = append(evidence, model.VerificationEvidence{
			Invariant: artifactSummary(inv),
			Scenario:  artifactSummary(scn),
		})
	}

	switch root.Type {
	case model.TypeFeature, model.TypeConcept:
		for _, ref := range r.BacklinksTo(id) {
			if ref.Field != "applies_to" {
				continue
			}
			inv := r.GetByID(ref.SourceID)
			if inv == nil || inv.Type != model.TypeInvariant {
				continue
			}
			for _, verifyRef := range r.RefsFrom(inv.ID) {
				if verifyRef.Field != "verified_by" {
					continue
				}
				scn := r.GetByID(verifyRef.TargetID)
				if scn == nil || scn.Type != model.TypeScenario {
					continue
				}
				add(inv, scn)
			}
		}
	case model.TypeInvariant:
		for _, ref := range r.RefsFrom(id) {
			if ref.Field != "verified_by" {
				continue
			}
			scn := r.GetByID(ref.TargetID)
			if scn == nil || scn.Type != model.TypeScenario {
				continue
			}
			add(root, scn)
		}
	case model.TypeScenario:
		for _, ref := range r.BacklinksTo(id) {
			if ref.Field != "verified_by" {
				continue
			}
			inv := r.GetByID(ref.SourceID)
			if inv == nil || inv.Type != model.TypeInvariant {
				continue
			}
			add(inv, root)
		}
	}

	sortVerificationEvidence(evidence)
	return evidence
}

func artifactSummary(art *model.Artifact) model.ArtifactSummary {
	return model.ArtifactSummary{
		ID:     art.ID,
		Type:   art.Type,
		Title:  art.Title,
		Status: art.Status,
	}
}

func appendLink(links []model.TraceLink, art *model.Artifact, viaField string) []model.TraceLink {
	for _, existing := range links {
		if existing.Artifact.ID == art.ID && existing.ViaField == viaField {
			return links
		}
	}
	return append(links, model.TraceLink{
		Artifact: artifactSummary(art),
		ViaField: viaField,
	})
}

func sortTraceLinks(links []model.TraceLink) {
	sort.Slice(links, func(i, j int) bool {
		return links[i].Artifact.ID < links[j].Artifact.ID
	})
}

func sortVerificationEvidence(items []model.VerificationEvidence) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Invariant.ID == items[j].Invariant.ID {
			return items[i].Scenario.ID < items[j].Scenario.ID
		}
		return items[i].Invariant.ID < items[j].Invariant.ID
	})
}
