package goxsd9

import (
	"errors"
	"fmt"
)

type schemaGroupLeaf struct {
	name         QName
	declaredType QName
	anonymous    bool
	loc          Loc
	local        bool
	reference    bool
	fixedLoc     bool
}

type schemaGroupLeafKey struct {
	name         QName
	declaredType QName
	anonymous    bool
	local        bool
	reference    bool
}

type schemaGroupLeafSummary struct {
	leaves   []schemaGroupLeaf
	seen     map[schemaGroupLeafKey]uint8
	hasLocal bool
}

func (summary *schemaGroupLeafSummary) append(leaf schemaGroupLeaf) {
	key := schemaGroupLeafKey{name: leaf.name, declaredType: leaf.declaredType, anonymous: leaf.anonymous, local: leaf.local, reference: leaf.reference}
	limit := uint8(1)
	if leaf.local {
		limit = 2
	}
	if summary.seen[key] >= limit {
		return
	}
	if summary.seen == nil {
		summary.seen = make(map[schemaGroupLeafKey]uint8)
	}
	summary.seen[key]++
	summary.leaves = append(summary.leaves, leaf)
	summary.hasLocal = summary.hasLocal || leaf.local
}

func (leaf schemaGroupLeaf) through(refLoc Loc) schemaGroupLeaf {
	if !leaf.fixedLoc {
		leaf.loc = refLoc
		leaf.fixedLoc = true
	}
	return leaf
}

// validateSchemaModelGroupLocalOverlaps checks all declaration consistency
// before the bounded attribution gate, using surviving ordered input terms.
func validateSchemaModelGroupLocalOverlaps(records []schemaComponentRecord, byName map[QName][]int, visibleSources map[SourceID][]SourceID, simpleTypes schemaSimpleTypeResolution, complexTypes []schemaComplexTypeResult, version XSDVersion) error {
	groups, err := collectSchemaGroupInputLeaves(records, byName, visibleSources, simpleTypes, complexTypes, version, false)
	if err != nil {
		return err
	}
	if err := validateSchemaGroupElementConsistency(groups, version); err != nil {
		return err
	}
	return validateSchemaGroupAttribution(groups, records, version)
}

func collectSchemaGroupInputLeaves(records []schemaComponentRecord, byName map[QName][]int, visibleSources map[SourceID][]SourceID, simpleTypes schemaSimpleTypeResolution, complexTypes []schemaComplexTypeResult, version XSDVersion, tolerateIncomplete bool) ([]schemaGroupLeafSummary, error) {
	groups := make([]schemaGroupLeafSummary, len(records))
	walker := schemaGroupInputWalker{records: records, byName: byName, visibleSources: visibleSources, simpleTypes: simpleTypes, complexTypes: complexTypes, version: version, tolerateIncomplete: tolerateIncomplete, summaries: groups, states: make([]uint8, len(records)), targetTypes: make(map[int]schemaGroupTargetType)}
	for index, record := range records {
		if record.modelGroup == nil {
			continue
		}
		if err := walker.group(index); err != nil {
			return nil, err
		}
	}
	return walker.summaries, nil
}

func validateSchemaGroupElementConsistency(groups []schemaGroupLeafSummary, version XSDVersion) error {
	for _, group := range groups {
		if !group.hasLocal {
			continue
		}
		leaves := group.leaves
		for laterIndex := 1; laterIndex < len(leaves); laterIndex++ {
			later := leaves[laterIndex]
			for _, first := range leaves[:laterIndex] {
				if !first.local && !later.local || first.name != later.name || (!first.anonymous && !later.anonymous && first.declaredType == later.declaredType) {
					continue
				}
				return newSchemaGroupElementConsistencyDiagnostic(later, first, version)
			}
		}
	}
	return nil
}

func validateSchemaGroupAttribution(groups []schemaGroupLeafSummary, records []schemaComponentRecord, version XSDVersion) error { //nolint:gocognit // Preserve ordered attribution witnesses across groups.
	for _, group := range groups {
		if !group.hasLocal {
			continue
		}
		leaves := group.leaves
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
	complexTypes       []schemaComplexTypeResult
	version            XSDVersion
	tolerateIncomplete bool
	summaries          []schemaGroupLeafSummary
	states             []uint8
	targetTypes        map[int]schemaGroupTargetType
}

type schemaGroupTargetType struct {
	declaredType QName
	anonymous    bool
	valid        bool
}

func (walker *schemaGroupInputWalker) group(index int) error {
	if walker.states[index] == 2 {
		return nil
	}
	if walker.states[index] == 1 {
		return newSchemaBridgeInvariant(walker.records[index].loc, "consistency projection encountered a group cycle")
	}
	owner := walker.records[index]
	if owner.modelGroup == nil || owner.modelGroup.particle == nil {
		return newSchemaBridgeInvariant(owner.loc, "consistency projection has no model-group input")
	}
	walker.states[index] = 1
	if err := walker.walk(owner.modelGroup.particle, owner, &walker.summaries[index]); err != nil {
		return err
	}
	walker.states[index] = 2
	return nil
}

func (walker *schemaGroupInputWalker) walk(input schemaParticleTermInput, owner schemaComponentRecord, summary *schemaGroupLeafSummary) error { //nolint:gocognit,funlen // Compose ordered bounded witnesses without publishing candidates.
	switch term := input.(type) {
	case *schemaChoiceParticleInput:
		if term == nil {
			return newSchemaBridgeInvariant(owner.loc, "model-group choice input is nil")
		}
		if !term.occurrences.mapsToParticle() {
			return nil
		}
		for _, child := range term.alternatives {
			if err := walker.walk(child, owner, summary); err != nil {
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
			if err := walker.walk(child, owner, summary); err != nil {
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
		if walker.states[index] == 1 {
			if walker.tolerateIncomplete {
				return nil
			}
			return newSchemaBridgeInvariant(term.reference.loc, "resolved model-group reference still forms a cycle")
		}
		if err := walker.group(index); err != nil {
			return err
		}
		for _, leaf := range walker.summaries[index].leaves {
			summary.append(leaf.through(term.reference.loc))
		}
		return nil
	default:
		element, ok := schemaElementParticleInputValue(input)
		if !ok {
			return newSchemaBridgeInvariant(owner.loc, "model-group has an unknown input term")
		}
		if !element.occurrences.mapsToParticle() {
			return nil
		}
		if element.reference == nil {
			typeWitness, err := walker.localType(element, owner)
			if err != nil {
				return err
			}
			if typeWitness.valid {
				summary.append(schemaGroupLeaf{name: element.name, declaredType: typeWitness.declaredType, anonymous: typeWitness.anonymous, loc: element.loc, local: true})
			}
			return nil
		}
		particle, err := resolveSchemaElementReferenceParticle(element, owner, walker.records, walker.byName, walker.visibleSources, walker.version)
		if err != nil {
			if walker.incompleteError(err) {
				return nil
			}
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
		typeWitness, err := walker.targetType(index)
		if err != nil {
			return err
		}
		if typeWitness.valid {
			summary.append(schemaGroupLeaf{name: element.reference.name, declaredType: typeWitness.declaredType, anonymous: typeWitness.anonymous, loc: element.reference.loc, reference: true})
		}
		return nil
	}
}

func (walker *schemaGroupInputWalker) localType(element schemaElementParticleInput, owner schemaComponentRecord) (schemaGroupTargetType, error) { //nolint:gocognit // Complete each local type form before emitting a witness.
	if !element.inlineComplexLoc.IsZero() {
		return schemaGroupTargetType{}, nil
	}
	input := element.typeInput
	if input == nil {
		return schemaGroupTargetType{declaredType: QName{namespace: xsdNamespaceURI, local: "anyType"}, valid: true}, nil
	}
	if input.inlineSimpleType != nil {
		if walker.simpleTypes.resolver == nil {
			return schemaGroupTargetType{}, newSchemaBridgeInvariant(input.typeLoc, "inline group type has no resolver")
		}
		_, err := walker.simpleTypes.resolver.resolveInput(input.inlineSimpleType, input.typeLoc, true, owner.id.Source(), walker.version)
		if err != nil {
			if walker.skippableTypeError(err) {
				return schemaGroupTargetType{}, nil
			}
			return schemaGroupTargetType{}, err
		}
		return schemaGroupTargetType{anonymous: true, valid: true}, nil
	}
	if input.inlineComplexType != nil {
		return schemaGroupTargetType{}, nil
	}
	resolved, err := resolveSchemaScalarType(input, walker.records, walker.byName, walker.visibleSources,
		owner.id.Source(), walker.simpleTypes, walker.version, "for named model-group local elements",
		schemaScalarTypeLocalParticle, true, false, true, true)
	if err == nil {
		return schemaGroupTargetType{declaredType: resolved.declaredType, valid: true}, nil
	}
	var diagnostic Diagnostic
	if errors.As(err, &diagnostic) && diagnostic.Class() == FailureUnsupported {
		if walker.excludedNamedTypeValid(input, owner) {
			return schemaGroupTargetType{declaredType: input.declaredType, valid: true}, nil
		}
		return schemaGroupTargetType{}, nil
	}
	if walker.incompleteError(err) {
		return schemaGroupTargetType{}, nil
	}
	return schemaGroupTargetType{}, err
}

func (walker *schemaGroupInputWalker) excludedNamedTypeValid(input *schemaElementInput, owner schemaComponentRecord) bool {
	if input.declaredType.IsZero() {
		return false
	}
	if input.declaredType.Namespace() == xsdNamespaceURI {
		_, err := builtinSchemaElementTypeReference(input, walker.version)
		return err == nil
	}
	candidates := walker.byName[input.declaredType]
	visible, err := schemaVisibleCandidates(candidates, owner.id.Source(), walker.records, walker.visibleSources, input.typeLoc)
	if err != nil {
		return false
	}
	target := -1
	for _, index := range visible {
		if walker.records[index].kind != ComponentKindSimpleTypeDefinition && walker.records[index].kind != ComponentKindComplexTypeDefinition {
			continue
		}
		if target >= 0 {
			return false
		}
		target = index
	}
	if target < 0 {
		return false
	}
	if walker.records[target].kind == ComponentKindSimpleTypeDefinition {
		return walker.simpleTypes.results[target].present
	}
	return walker.complexTypes[target].present
}

func (walker *schemaGroupInputWalker) targetType(index int) (schemaGroupTargetType, error) {
	if cached, ok := walker.targetTypes[index]; ok {
		return cached, nil
	}
	record := walker.records[index]
	resolved, err := resolveSchemaElementType(index, record, walker.records, walker.byName, walker.visibleSources, walker.simpleTypes, walker.complexTypes, walker.version)
	if err != nil {
		if walker.skippableTypeError(err) {
			walker.targetTypes[index] = schemaGroupTargetType{}
			return schemaGroupTargetType{}, nil
		}
		return schemaGroupTargetType{}, err
	}
	if !resolved.present {
		return schemaGroupTargetType{}, newSchemaBridgeInvariant(record.loc, "reference target has no completed element type")
	}
	input := record.element
	witness := schemaGroupTargetType{declaredType: input.declaredType, valid: true}
	if input.untyped {
		witness.declaredType = QName{namespace: xsdNamespaceURI, local: "anyType"}
	}
	if input.inlineSimpleType != nil || input.inlineComplexType != nil {
		witness.declaredType = QName{}
		witness.anonymous = true
	}
	walker.targetTypes[index] = witness
	return witness, nil
}

func (walker schemaGroupInputWalker) skippableTypeError(err error) bool {
	var diagnostic Diagnostic
	return errors.As(err, &diagnostic) && (diagnostic.Class() == FailureUnsupported || walker.tolerateIncomplete && diagnostic.Class() != FailureInternal)
}

func (walker schemaGroupInputWalker) incompleteError(err error) bool {
	if !walker.tolerateIncomplete {
		return false
	}
	var diagnostic Diagnostic
	return errors.As(err, &diagnostic) && diagnostic.Class() != FailureInternal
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
