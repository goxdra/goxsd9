package goxsd9

import "fmt"

type schemaGroupLeaf struct {
	name         QName
	typeIdentity schemaGroupTypeIdentity
	loc          Loc
	local        bool
	reference    bool
	topIndex     int
	nested       bool
}

type schemaGroupTypeKind uint8

const (
	schemaGroupTypeBuiltin schemaGroupTypeKind = iota + 1
	schemaGroupTypeNamed
	schemaGroupTypeAnonymousSimple
	schemaGroupTypeAnonymousComplex
)

type schemaGroupTypeIdentity struct {
	kind      schemaGroupTypeKind
	name      QName
	component ComponentID
	simple    SimpleTypeID
	complex   ComplexTypeID
}

// Declaration consistency runs before attribution, including repeated siblings.
func validateSchemaModelGroupElementConsistency(records []schemaComponentRecord, groups []schemaModelGroupResult, elements []schemaElementTypeResult, version XSDVersion) error {
	return validateSchemaModelGroupLocalLeaves(records, groups, elements, version, true)
}

// Uncovered local attribution remains explicitly unsupported.
func validateSchemaModelGroupLocalOverlaps(records []schemaComponentRecord, groups []schemaModelGroupResult, elements []schemaElementTypeResult, version XSDVersion) error {
	return validateSchemaModelGroupLocalLeaves(records, groups, elements, version, false)
}

func validateSchemaModelGroupLocalLeaves(records []schemaComponentRecord, groups []schemaModelGroupResult, elements []schemaElementTypeResult, version XSDVersion, consistencyOnly bool) error { //nolint:gocognit // Compare lexical leaves, retaining top-level origins for the bounded sibling proof.
	if len(elements) != len(records) {
		return newSchemaBridgeInvariant(Loc{}, "model-group consistency has incomplete element type results")
	}
	hasLocal := make(map[ComponentID]bool)
	for index, record := range records {
		if record.modelGroup == nil || !groups[index].present || groups[index].particle == nil {
			continue
		}
		if !schemaGroupParticleHasLocal(groups[index].particle, records, groups, hasLocal) {
			continue
		}
		var repeated []Particle
		if sequence, ok := groups[index].particle.(SequenceParticle); ok && countNestedChoices(sequence.Particles()) >= 2 {
			repeated = sequence.Particles()
		}
		seen := make([]schemaGroupLeaf, 0)
		seenReferences := make(map[QName]bool)
		topIndex := -1
		nested := false
		visit := func(leaf schemaGroupLeaf) error {
			leaf.topIndex = topIndex
			leaf.nested = nested
			if leaf.reference && seenReferences[leaf.name] {
				return nil
			}
			for _, first := range seen {
				covered := len(repeated) > 0 && first.topIndex != leaf.topIndex && (first.nested || leaf.nested)
				if err := schemaGroupLeafConflict(first, leaf, records, version, consistencyOnly, covered); err != nil {
					return err
				}
			}
			seen = append(seen, leaf)
			if leaf.reference {
				seenReferences[leaf.name] = true
			}
			return nil
		}
		visited := make(map[ComponentID]bool)
		if len(repeated) == 0 {
			if err := walkSchemaGroupLeaves(groups[index].particle, records, groups, elements, Loc{}, hasLocal, visited, visit); err != nil {
				return err
			}
			continue
		}
		for termIndex, term := range repeated {
			topIndex = termIndex
			_, nested = term.(ChoiceParticle)
			if err := walkSchemaGroupLeaves(term, records, groups, elements, Loc{}, hasLocal, visited, visit); err != nil {
				return err
			}
		}
	}
	return nil
}

func schemaGroupLeafConflict(first, later schemaGroupLeaf, records []schemaComponentRecord, version XSDVersion, consistencyOnly, covered bool) error {
	if !first.local && !later.local {
		return nil
	}
	if first.name == later.name {
		if schemaGroupLeavesHaveInconsistentTypes(first, later) {
			return newSchemaGroupElementConsistencyDiagnostic(later, first, version)
		}
		if consistencyOnly || covered {
			return nil
		}
		return newSchemaGroupOverlapDiagnostic(later, first, version)
	}
	if first.local && later.reference && schemaGroupSubstitutionMayMatch(records, later.name, first.name) ||
		later.local && first.reference && schemaGroupSubstitutionMayMatch(records, first.name, later.name) {
		if consistencyOnly || covered {
			return nil
		}
		return newSchemaGroupOverlapDiagnostic(later, first, version)
	}
	return nil
}

func schemaGroupLeavesHaveInconsistentTypes(first, later schemaGroupLeaf) bool {
	return first.typeIdentity != later.typeIdentity
}

func schemaGroupLocalTypeIdentity(particle ElementParticle) (schemaGroupTypeIdentity, error) {
	if particle.facts.hasTypeReference {
		return schemaGroupSimpleTypeIdentity(particle.facts.typeReference, particle.Loc())
	}
	if particle.facts.hasTypeID && !particle.facts.typeID.IsZero() {
		return schemaGroupTypeIdentity{kind: schemaGroupTypeNamed, component: particle.facts.typeID}, nil
	}
	return schemaGroupTypeIdentity{}, newSchemaBridgeInvariant(particle.Loc(), "completed model-group local element has no effective type identity")
}

func schemaGroupGlobalTypeIdentity(record schemaComponentRecord, result schemaElementTypeResult) (schemaGroupTypeIdentity, error) {
	if result.untyped {
		return schemaGroupTypeIdentity{kind: schemaGroupTypeBuiltin, name: QName{namespace: xsdNamespaceURI, local: "anyType"}}, nil
	}
	if result.hasTypeReference {
		return schemaGroupSimpleTypeIdentity(result.typeReference, record.loc)
	}
	if result.hasTypeID && !result.typeID.IsZero() {
		return schemaGroupTypeIdentity{kind: schemaGroupTypeNamed, component: result.typeID}, nil
	}
	if record.element != nil && record.element.inlineComplexType != nil && record.element.inlineComplexType.hasNodeID && !record.element.inlineComplexType.nodeID.IsZero() {
		return schemaGroupTypeIdentity{kind: schemaGroupTypeAnonymousComplex, complex: record.element.inlineComplexType.nodeID}, nil
	}
	return schemaGroupTypeIdentity{}, newSchemaBridgeInvariant(record.loc, "completed model-group reference target has no effective type identity")
}

func schemaGroupSimpleTypeIdentity(reference schemaSimpleTypeReferenceComponent, loc Loc) (schemaGroupTypeIdentity, error) {
	switch reference.kind {
	case SimpleTypeReferenceBuiltin:
		if !reference.name.IsZero() {
			return schemaGroupTypeIdentity{kind: schemaGroupTypeBuiltin, name: reference.name}, nil
		}
	case SimpleTypeReferenceNamed:
		if reference.hasID && !reference.id.IsZero() {
			return schemaGroupTypeIdentity{kind: schemaGroupTypeNamed, component: reference.id}, nil
		}
	case SimpleTypeReferenceAnonymous:
		if reference.hasAnonymousID && !reference.anonymousID.IsZero() {
			return schemaGroupTypeIdentity{kind: schemaGroupTypeAnonymousSimple, simple: reference.anonymousID}, nil
		}
	}
	return schemaGroupTypeIdentity{}, newSchemaBridgeInvariant(loc, "completed model-group element has an incomplete simple type identity")
}

func schemaGroupParticleHasLocal(particle Particle, records []schemaComponentRecord, groups []schemaModelGroupResult, cache map[ComponentID]bool) bool {
	switch term := particle.(type) {
	case ElementParticle:
		return true
	case ModelGroupReferenceParticle:
		id := term.TargetID()
		if present, checked := cache[id]; checked {
			return present
		}
		index := schemaGroupRecordByID(records, id)
		if index < 0 || !groups[index].present || groups[index].particle == nil {
			return false
		}
		cache[id] = false
		present := schemaGroupParticleHasLocal(groups[index].particle, records, groups, cache)
		cache[id] = present
		return present
	case ChoiceParticle:
		return schemaGroupTermsHaveLocal(term.Alternatives(), records, groups, cache)
	case SequenceParticle:
		return schemaGroupTermsHaveLocal(term.Particles(), records, groups, cache)
	}
	return false
}

func schemaGroupTermsHaveLocal(terms []Particle, records []schemaComponentRecord, groups []schemaModelGroupResult, cache map[ComponentID]bool) bool {
	present := false
	for _, term := range terms {
		if schemaGroupParticleHasLocal(term, records, groups, cache) {
			present = true
		}
	}
	return present
}

func walkSchemaGroupLeaves(particle Particle, records []schemaComponentRecord, groups []schemaModelGroupResult, elements []schemaElementTypeResult, via Loc, hasLocal, visitedRefOnly map[ComponentID]bool, visit func(schemaGroupLeaf) error) error { //nolint:gocognit // Each resolved particle variant contributes its ordered leaf projection.
	switch term := particle.(type) {
	case ElementParticle:
		if term.facts == nil {
			return newSchemaBridgeInvariant(Loc{}, "model-group local element has no facts")
		}
		identity, err := schemaGroupLocalTypeIdentity(term)
		if err != nil {
			return err
		}
		return visit(schemaGroupLeaf{name: term.Name(), typeIdentity: identity, loc: schemaGroupLeafLoc(term.Loc(), via), local: true})
	case ElementReferenceParticle:
		if term.facts == nil {
			return newSchemaBridgeInvariant(Loc{}, "model-group element reference has no facts")
		}
		index := schemaGroupRecordByID(records, term.TargetID())
		if index < 0 || records[index].element == nil || !elements[index].present {
			return newSchemaBridgeInvariant(term.RefLoc(), "model-group element reference target has no element input")
		}
		identity, err := schemaGroupGlobalTypeIdentity(records[index], elements[index])
		if err != nil {
			return err
		}
		return visit(schemaGroupLeaf{name: term.Ref(), typeIdentity: identity, loc: schemaGroupLeafLoc(term.RefLoc(), via), reference: true})
	case ModelGroupReferenceParticle:
		if term.facts == nil {
			return newSchemaBridgeInvariant(Loc{}, "model-group reference has no facts")
		}
		id := term.TargetID()
		index := schemaGroupRecordByID(records, id)
		if index < 0 || !groups[index].present || groups[index].particle == nil {
			return newSchemaBridgeInvariant(term.RefLoc(), "model-group reference target has no particle")
		}
		if !hasLocal[id] && visitedRefOnly[id] {
			return nil
		}
		if !hasLocal[id] {
			visitedRefOnly[id] = true
		}
		return walkSchemaGroupLeaves(groups[index].particle, records, groups, elements, term.RefLoc(), hasLocal, visitedRefOnly, visit)
	case ChoiceParticle:
		if term.facts == nil {
			return newSchemaBridgeInvariant(Loc{}, "model-group choice has no facts")
		}
		return walkSchemaGroupTerms(term.facts.alternatives, records, groups, elements, via, hasLocal, visitedRefOnly, visit)
	case SequenceParticle:
		if term.facts == nil {
			return newSchemaBridgeInvariant(Loc{}, "model-group sequence has no facts")
		}
		return walkSchemaGroupTerms(term.facts.particles, records, groups, elements, via, hasLocal, visitedRefOnly, visit)
	}
	return newSchemaBridgeInvariant(particle.Loc(), "model-group has an unknown resolved particle")
}

func walkSchemaGroupTerms(terms []Particle, records []schemaComponentRecord, groups []schemaModelGroupResult, elements []schemaElementTypeResult, via Loc, hasLocal, visitedRefOnly map[ComponentID]bool, visit func(schemaGroupLeaf) error) error {
	for _, term := range terms {
		if err := walkSchemaGroupLeaves(term, records, groups, elements, via, hasLocal, visitedRefOnly, visit); err != nil {
			return err
		}
	}
	return nil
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
		message: fmt.Sprintf("named model-group element %q has inconsistent type definitions", later.name),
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
