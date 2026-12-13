package goxsd9

import (
	"errors"
)

var errSchemaNamedAllTargetUnsupported = errors.New("reference to a named all group is not implemented")

// The early pass preserves prior exits until the first all-target reference.
// The late pass runs after named-all member dependencies and overlap checks.
//
//nolint:gocognit // Ordered owner and term traversal must select one diagnostic.
func validateSchemaExcludedGroupReferences(records []schemaComponentRecord, byName map[QName][]int, visibleSources map[SourceID][]SourceID, version XSDVersion, early bool) error {
	for _, record := range records {
		body, ok := record.complexTypeBody().(*schemaComplexTypeDirectBodyInput)
		if !ok || body == nil {
			continue
		}
		var terms []schemaParticleTermInput
		switch particle := body.particle.(type) {
		case *schemaChoiceParticleInput:
			terms = particle.alternatives
		case *schemaSequenceParticleInput:
			terms = particle.particles
		default:
			continue
		}
		for _, term := range terms {
			excluded, ok := term.(*schemaExcludedGroupReferenceInput)
			if !ok {
				continue
			}
			if excluded == nil || excluded.reference == nil || excluded.reference.reference == nil {
				return newSchemaBridgeInvariant(record.loc, "excluded group reference has no target input")
			}
			ref := excluded.reference
			index, err := schemaModelGroupReferenceTarget(ref, record, records, byName, visibleSources, version)
			if err != nil {
				return err
			}
			if early {
				if _, all := records[index].modelGroup.particle.(*schemaAllParticleInput); all {
					return nil
				}
			}
			if _, all := records[index].modelGroup.particle.(*schemaAllParticleInput); all && ref.occurrences.mapsToParticle() {
				diagnostic := newSchemaCompositionDiagnostic(ref.reference.loc, "named all group cannot occur in a direct sequence or choice")
				diagnostic.related = []Loc{records[index].loc}
				diagnostic.specRef = schemaAllLimitedSpecRef(version)
				return diagnostic
			}
			diagnostic := newSchemaSyntaxUnsupported(ref.reference.loc, "group reference particles are not implemented")
			if _, all := records[index].modelGroup.particle.(*schemaAllParticleInput); all {
				diagnostic = newSchemaSyntaxUnsupportedForVersion(ref.reference.loc, "references to named all groups are not implemented", version)
				diagnostic.related = []Loc{records[index].loc}
				diagnostic.specRef = schemaModelGroupReferenceSpecRef(version)
				diagnostic.cause = errors.Join(diagnostic.cause, errSchemaNamedAllTargetUnsupported)
			}
			return diagnostic
		}
	}
	return nil
}

// validateSchemaNamedAllMembers checks all authored references before omission.
//
//nolint:gocognit // Resolution, overlap, and scalar gating share authored order.
func validateSchemaNamedAllMembers(records []schemaComponentRecord, byName map[QName][]int, visibleSources map[SourceID][]SourceID, elements []schemaElementTypeResult, version XSDVersion) error {
	for _, owner := range records {
		if owner.modelGroup == nil {
			continue
		}
		all, ok := owner.modelGroup.particle.(*schemaAllParticleInput)
		if !ok {
			continue
		}
		refs := make([]Particle, 0, len(all.members))
		for _, term := range all.members {
			if _, group := term.(*schemaModelGroupReferenceParticleInput); group {
				continue
			}
			member, ok := schemaElementParticleInputValue(term)
			if !ok || member.reference == nil {
				return newSchemaBridgeInvariant(all.loc, "named all member has no element reference")
			}
			ref, err := resolveSchemaElementReferenceParticle(member, owner, records, byName, visibleSources, version)
			if err != nil {
				return err
			}
			refs = append(refs, ref)
		}
		if err := checkSchemaReferenceChoiceAlternatives(refs, records, elements, version, "all"); err != nil {
			return err
		}
		for _, particle := range refs {
			ref, ok := particle.(ElementReferenceParticle)
			if !ok {
				return newSchemaBridgeInvariant(all.loc, "named all resolved member is not an element reference")
			}
			index := schemaGroupRecordByID(records, ref.TargetID())
			if index < 0 || !elements[index].present {
				return newSchemaBridgeInvariant(ref.RefLoc(), "named all member target has no resolved element")
			}
			resolved := elements[index]
			if resolved.hasTypeReference && (resolved.typeReference.kind == SimpleTypeReferenceBuiltin || resolved.typeReference.kind == SimpleTypeReferenceNamed) && schemaAllScalarAllowed(resolved.typeReference) {
				continue
			}
			diagnostic := newSchemaSyntaxUnsupportedForVersion(ref.RefLoc(), "named all member target is outside supported global scalar declarations", version)
			diagnostic.related = []Loc{records[index].loc}
			diagnostic.specRef = schemaAllLimitedSpecRef(version)
			diagnostic.cause = errors.Join(diagnostic.cause, errSchemaAllMemberScalar)
			return diagnostic
		}
	}
	return nil
}

// validateSchemaNamedAllPlacements rejects every use of a newly modeled all group.
//
//nolint:gocognit // All owner variants share the one target-aware gate.
func validateSchemaNamedAllPlacements(records []schemaComponentRecord, byName map[QName][]int, visibleSources map[SourceID][]SourceID, version XSDVersion) error {
	for _, record := range records {
		if record.modelGroup != nil {
			if err := checkNamedAllGroupParticle(record.modelGroup.particle, "group", record, records, byName, visibleSources, version); err != nil {
				return err
			}
		}
		switch body := record.complexTypeBody().(type) {
		case *schemaComplexTypeDirectBodyInput:
			if err := checkNamedAllGroupParticle(body.particle, "direct", record, records, byName, visibleSources, version); err != nil {
				return err
			}
		case *schemaComplexTypeExtensionBodyInput:
			if body.particle != nil {
				if err := checkNamedAllGroupParticle(body.particle, "extension", record, records, byName, visibleSources, version); err != nil {
					return err
				}
			}
		case *schemaComplexTypeGroupedExtensionBodyInput:
			if err := checkNamedAllGroupReference(body.group, "extension", record, records, byName, visibleSources, version); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkNamedAllGroupParticle(particle any, placement string, owner schemaComponentRecord, records []schemaComponentRecord, byName map[QName][]int, visibleSources map[SourceID][]SourceID, version XSDVersion) error { //nolint:gocognit // Recursion preserves lexical placement order.
	switch typed := particle.(type) {
	case *schemaModelGroupReferenceParticleInput:
		return checkNamedAllGroupReference(typed, placement, owner, records, byName, visibleSources, version)
	case *schemaAllParticleInput:
		for _, term := range typed.members {
			if _, group := term.(*schemaModelGroupReferenceParticleInput); !group {
				continue
			}
			if err := checkNamedAllGroupParticle(term, "all", owner, records, byName, visibleSources, version); err != nil {
				return err
			}
		}
	case *schemaChoiceParticleInput:
		for _, term := range typed.alternatives {
			if err := checkNamedAllGroupParticle(term, "choice", owner, records, byName, visibleSources, version); err != nil {
				return err
			}
		}
	case *schemaSequenceParticleInput:
		for _, term := range typed.particles {
			if err := checkNamedAllGroupParticle(term, "sequence", owner, records, byName, visibleSources, version); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkNamedAllGroupReference(input *schemaModelGroupReferenceParticleInput, placement string, owner schemaComponentRecord, records []schemaComponentRecord, byName map[QName][]int, visibleSources map[SourceID][]SourceID, version XSDVersion) error {
	if input == nil || input.reference == nil {
		return newSchemaBridgeInvariant(owner.loc, "named all placement has no group reference")
	}
	index, err := schemaModelGroupReferenceTarget(input, owner, records, byName, visibleSources, version)
	if err != nil {
		return err
	}
	if _, ok := records[index].modelGroup.particle.(*schemaAllParticleInput); !ok {
		if placement != "all" {
			return nil
		}
		diagnostic := newSchemaCompositionDiagnostic(input.reference.loc, "all group reference target must also be an all group")
		diagnostic.specRef = schemaAllLimitedSpecRef(version)
		diagnostic.related = []Loc{records[index].loc}
		return diagnostic
	}
	loc := input.reference.loc
	if input.occurrences.mapsToParticle() && (placement == "choice" || placement == "sequence" || placement == "group") {
		diagnostic := newSchemaCompositionDiagnostic(loc, "named all group cannot occur in "+placement)
		diagnostic.specRef = schemaAllLimitedSpecRef(version)
		diagnostic.related = []Loc{records[index].loc}
		return diagnostic
	}
	if input.occurrences.mapsToParticle() && placement == "direct" && !namedAllReferenceMaxAtMostOne(input.occurrences) {
		diagnostic := newSchemaCompositionDiagnostic(loc, "direct named all group maximum must be 1")
		diagnostic.specRef = schemaAllLimitedSpecRef(version)
		diagnostic.related = []Loc{records[index].loc}
		return diagnostic
	}
	diagnostic := newSchemaSyntaxUnsupportedForVersion(loc, "references to named all groups are not implemented", version)
	diagnostic.related = []Loc{records[index].loc}
	diagnostic.specRef = schemaModelGroupReferenceSpecRef(version)
	if input.occurrences.mapsToParticle() {
		diagnostic.specRef = schemaAllLimitedSpecRef(version)
	}
	diagnostic.cause = errors.Join(diagnostic.cause, errSchemaNamedAllTargetUnsupported)
	return diagnostic
}

func namedAllReferenceMaxAtMostOne(occurrences particleOccurrenceRange) bool {
	maximum, ok := occurrences.maximumOccurrence().finiteValue()
	if !ok {
		return false
	}
	one, err := ParseStrictInteger("1", Loc{})
	if err != nil {
		return false
	}
	return maximum.Compare(one) <= 0
}
