package goxsd9

import (
	"errors"
	"fmt"
)

type schemaGroupLeaf struct {
	name         QName
	declaredType QName
	loc          Loc
	local        bool
	reference    bool
}

// validateSchemaModelGroupLocalOverlaps checks all declaration consistency
// before the bounded attribution gate, using surviving ordered input terms.
func validateSchemaModelGroupLocalOverlaps(records []schemaComponentRecord, byName map[QName][]int, visibleSources map[SourceID][]SourceID, simpleTypes schemaSimpleTypeResolution, version XSDVersion) error {
	groups, err := collectSchemaGroupInputLeaves(records, byName, visibleSources, simpleTypes, version, false)
	if err != nil {
		return err
	}
	if err := validateSchemaGroupElementConsistency(groups, version); err != nil {
		return err
	}
	return validateSchemaGroupAttribution(groups, records, version)
}

func collectSchemaGroupInputLeaves(records []schemaComponentRecord, byName map[QName][]int, visibleSources map[SourceID][]SourceID, simpleTypes schemaSimpleTypeResolution, version XSDVersion, tolerateIncomplete bool) ([][]schemaGroupLeaf, error) {
	groups := make([][]schemaGroupLeaf, len(records))
	walker := schemaGroupInputWalker{records: records, byName: byName, visibleSources: visibleSources, simpleTypes: simpleTypes, version: version, tolerateIncomplete: tolerateIncomplete}
	for index, record := range records {
		if record.modelGroup == nil {
			continue
		}
		active := make([]bool, len(records))
		active[index] = true
		if err := walker.walk(record.modelGroup.particle, record, Loc{}, active, &groups[index]); err != nil {
			return nil, err
		}
	}
	return groups, nil
}

func validateSchemaGroupElementConsistency(groups [][]schemaGroupLeaf, version XSDVersion) error {
	for _, leaves := range groups {
		for laterIndex := 1; laterIndex < len(leaves); laterIndex++ {
			later := leaves[laterIndex]
			for _, first := range leaves[:laterIndex] {
				if !first.local && !later.local || first.name != later.name || first.declaredType.IsZero() || later.declaredType.IsZero() || first.declaredType == later.declaredType {
					continue
				}
				return newSchemaGroupElementConsistencyDiagnostic(later, first, version)
			}
		}
	}
	return nil
}

func validateSchemaGroupAttribution(groups [][]schemaGroupLeaf, records []schemaComponentRecord, version XSDVersion) error { //nolint:gocognit // Preserve ordered attribution witnesses across groups.
	for _, leaves := range groups {
		seen := make([]schemaGroupLeaf, 0, len(leaves))
		seenReferences := make(map[QName]bool)
		for _, later := range leaves {
			if later.reference && seenReferences[later.name] {
				continue
			}
			for _, first := range seen {
				if err := schemaGroupLeafAttribution(first, later, records, version); err != nil {
					return err
				}
			}
			seen = append(seen, later)
			if later.reference {
				seenReferences[later.name] = true
			}
		}
	}
	return nil
}

func schemaGroupLeafAttribution(first, later schemaGroupLeaf, records []schemaComponentRecord, version XSDVersion) error {
	if !first.local && !later.local {
		return nil
	}
	if first.name == later.name {
		return newSchemaGroupOverlapDiagnostic(later, first, version)
	}
	if first.local && later.reference && schemaGroupSubstitutionMayMatch(records, later.name, first.name) ||
		later.local && first.reference && schemaGroupSubstitutionMayMatch(records, first.name, later.name) {
		return newSchemaGroupOverlapDiagnostic(later, first, version)
	}
	return nil
}

type schemaGroupInputWalker struct {
	records            []schemaComponentRecord
	byName             map[QName][]int
	visibleSources     map[SourceID][]SourceID
	simpleTypes        schemaSimpleTypeResolution
	version            XSDVersion
	tolerateIncomplete bool
}

func (walker schemaGroupInputWalker) walk(input schemaParticleTermInput, owner schemaComponentRecord, via Loc, active []bool, leaves *[]schemaGroupLeaf) error { //nolint:gocognit,funlen // Ordered input variants retain excluded scalar candidates without publishing them.
	switch term := input.(type) {
	case *schemaChoiceParticleInput:
		if term == nil {
			return newSchemaBridgeInvariant(owner.loc, "model-group choice input is nil")
		}
		if !term.occurrences.mapsToParticle() {
			return nil
		}
		for _, child := range term.alternatives {
			if err := walker.walk(child, owner, via, active, leaves); err != nil {
				return err
			}
		}
		return nil
	case *schemaSequenceParticleInput:
		if term == nil {
			return newSchemaBridgeInvariant(owner.loc, "model-group sequence input is nil")
		}
		if !term.occurrences.mapsToParticle() {
			return nil
		}
		for _, child := range term.particles {
			if err := walker.walk(child, owner, via, active, leaves); err != nil {
				return err
			}
		}
		return nil
	case *schemaModelGroupReferenceParticleInput:
		if term == nil {
			return newSchemaBridgeInvariant(owner.loc, "model-group reference input is nil")
		}
		if !term.occurrences.mapsToParticle() {
			return nil
		}
		index, err := schemaModelGroupReferenceTarget(term, owner, walker.records, walker.byName, walker.visibleSources, walker.version)
		if err != nil {
			if walker.incompleteError(err) {
				return nil
			}
			return err
		}
		if active[index] {
			if walker.tolerateIncomplete {
				return nil
			}
			return newSchemaBridgeInvariant(term.reference.loc, "resolved model-group reference still forms a cycle")
		}
		active[index] = true
		target := walker.records[index]
		err = walker.walk(target.modelGroup.particle, target, term.reference.loc, active, leaves)
		active[index] = false
		return err
	default:
		element, ok := schemaElementParticleInputValue(input)
		if !ok {
			return newSchemaBridgeInvariant(owner.loc, "model-group has an unknown input term")
		}
		if !element.occurrences.mapsToParticle() {
			return nil
		}
		if element.reference == nil {
			if element.typeInput == nil || element.typeInput.inlineSimpleType != nil {
				if walker.tolerateIncomplete {
					return nil
				}
				return newSchemaBridgeInvariant(element.loc, "surviving model-group local has no resolved type input")
			}
			resolved, err := resolveSchemaScalarType(
				element.typeInput, walker.records, walker.byName, walker.visibleSources,
				owner.id.Source(), walker.simpleTypes, walker.version,
				"for named model-group local elements", schemaScalarTypeLocalParticle,
				true, false, true, true,
			)
			if err != nil {
				var diagnostic Diagnostic
				if errors.As(err, &diagnostic) && diagnostic.Class() == FailureUnsupported || walker.incompleteError(err) {
					return nil
				}
				return err
			}
			*leaves = append(*leaves, schemaGroupLeaf{name: element.name, declaredType: resolved.declaredType, loc: schemaGroupLeafLoc(element.loc, via), local: true})
			return nil
		}
		if walker.tolerateIncomplete {
			return nil
		}
		particle, err := resolveSchemaElementReferenceParticle(element, owner, walker.records, walker.byName, walker.visibleSources, walker.version)
		if err != nil {
			return err
		}
		reference, ok := particle.(ElementReferenceParticle)
		if !ok {
			return newSchemaBridgeInvariant(element.reference.loc, "model-group element reference has no resolved target")
		}
		index := schemaGroupRecordByID(walker.records, reference.TargetID())
		if index < 0 || walker.records[index].element == nil {
			return newSchemaBridgeInvariant(element.reference.loc, "model-group element reference target has no element input")
		}
		*leaves = append(*leaves, schemaGroupLeaf{name: element.reference.name, declaredType: walker.records[index].element.declaredType, loc: schemaGroupLeafLoc(element.reference.loc, via), reference: true})
		return nil
	}
}

func (walker schemaGroupInputWalker) incompleteError(err error) bool {
	if !walker.tolerateIncomplete {
		return false
	}
	var diagnostic Diagnostic
	return errors.As(err, &diagnostic) && diagnostic.Class() != FailureInternal
}

func schemaGroupLeafLoc(declaration, via Loc) Loc {
	if !via.IsZero() {
		return via
	}
	return declaration
}

func schemaGroupRecordByID(records []schemaComponentRecord, id ComponentID) int {
	for index, record := range records {
		if record.id == id {
			return index
		}
	}
	return -1
}

func schemaGroupSubstitutionMayMatch(records []schemaComponentRecord, head, member QName) bool {
	pending := []QName{member}
	seen := make(map[QName]bool)
	for len(pending) > 0 {
		current := pending[0]
		pending = pending[1:]
		if current == head {
			return true
		}
		if seen[current] {
			continue
		}
		seen[current] = true
		for _, record := range records {
			if record.element == nil || record.name != current {
				continue
			}
			for _, affiliation := range record.element.substitutionGroup {
				pending = append(pending, affiliation.name)
			}
		}
	}
	return false
}

func newSchemaGroupElementConsistencyDiagnostic(later, first schemaGroupLeaf, version XSDVersion) Diagnostic {
	return Diagnostic{
		class: FailureInvalid, code: diagnosticSchemaGroupElementConsistencyCode,
		loc: later.loc, related: []Loc{first.loc},
		message: fmt.Sprintf("named model-group element %q has inconsistent declared types", later.name),
		specRef: schemaGroupElementConsistencySpecRef(version),
		cause:   errSchemaGroupElementConsistency,
	}
}

func newSchemaGroupOverlapDiagnostic(later, first schemaGroupLeaf, version XSDVersion) Diagnostic {
	diagnostic := newSchemaSyntaxUnsupportedForVersion(later.loc, fmt.Sprintf("named model-group elements %q and %q require unimplemented attribution checks", first.name, later.name), version)
	diagnostic.related = []Loc{first.loc}
	diagnostic.specRef = schemaGroupNonAmbiguousSpecRef(version)
	return diagnostic
}

func schemaGroupElementConsistencySpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return "xsd10-structures#cos-element-consistent"
	}
	return "xsd11-structures#cos-element-consistent"
}

func schemaGroupNonAmbiguousSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return "xsd10-structures#cos-nonambig"
	}
	return "xsd11-structures#cos-nonambig"
}
