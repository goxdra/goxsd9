package goxsd9

import "fmt"

type schemaGroupLeaf struct {
	name         QName
	declaredType QName
	loc          Loc
	declaration  Loc
	local        bool
	reference    bool
	anonymousID  SimpleTypeID
	anonymous    bool
	sequence     *schemaSequenceParticle
	position     int
	exactlyOnce  bool
	repeated     bool
}

type schemaGroupWalkContext struct {
	via      Loc
	sequence *schemaSequenceParticle
	position int
	repeated bool
}

// validateSchemaModelGroupLocalOverlaps checks declaration consistency and
// rejects attribution that cannot be proved from ordered group and owner terms.
func validateSchemaModelGroupLocalOverlaps(records []schemaComponentRecord, groups []schemaModelGroupResult, complexTypes []schemaComplexTypeResult, elements []schemaElementTypeResult, version XSDVersion) error { //nolint:gocognit // Compare leaves in lexical discovery order, including owner occurrences.
	if len(records) != len(groups) || len(records) != len(complexTypes) || len(records) != len(elements) {
		return newSchemaBridgeInvariant(Loc{}, "named-group local overlap results are incomplete")
	}
	hasLocal := make(map[ComponentID]bool)
	for index, record := range records {
		var particle Particle
		if record.modelGroup != nil && groups[index].present {
			particle = groups[index].particle
		}
		if (record.complexType != nil || record.element != nil && record.element.inlineComplexType != nil) && complexTypes[index].present {
			particle = schemaGroupOwnerParticle(complexTypes[index].body)
		}
		if particle == nil {
			continue
		}
		if record.modelGroup != nil && !schemaGroupParticleHasLocal(particle, records, groups, hasLocal) {
			continue
		}
		if record.modelGroup == nil && !schemaGroupParticleReferencesLocalGroup(particle, records, groups, hasLocal) {
			continue
		}
		seen := make([]schemaGroupLeaf, 0)
		seenReferences := make(map[QName]bool)
		visit := func(leaf schemaGroupLeaf) error {
			if leaf.reference && seenReferences[leaf.name] {
				return nil
			}
			for _, first := range seen {
				if err := schemaGroupLeafConflict(first, leaf, records, version); err != nil {
					return err
				}
			}
			seen = append(seen, leaf)
			if leaf.reference {
				seenReferences[leaf.name] = true
			}
			return nil
		}
		if err := walkSchemaGroupLeaves(particle, records, groups, elements, hasLocal, make(map[ComponentID]bool), schemaGroupWalkContext{}, visit); err != nil {
			return err
		}
	}
	return nil
}

func schemaGroupOwnerParticle(body schemaComplexTypeBodyResult) Particle {
	switch body := body.(type) {
	case *schemaComplexTypeDirectBodyResult:
		return body.particle
	case *schemaComplexTypeExtensionBodyResult:
		return body.particle
	case *schemaComplexTypeGroupedExtensionBodyResult:
		return schemaGroupOwnerParticle(body.content)
	}
	return nil
}

func schemaGroupParticleReferencesLocalGroup(particle Particle, records []schemaComponentRecord, groups []schemaModelGroupResult, hasLocal map[ComponentID]bool) bool {
	switch term := particle.(type) {
	case ModelGroupReferenceParticle:
		return schemaGroupParticleHasLocal(term, records, groups, hasLocal)
	case ChoiceParticle:
		return schemaGroupTermsReferenceLocalGroup(term.Alternatives(), records, groups, hasLocal)
	case SequenceParticle:
		return schemaGroupTermsReferenceLocalGroup(term.Particles(), records, groups, hasLocal)
	}
	return false
}

func schemaGroupTermsReferenceLocalGroup(terms []Particle, records []schemaComponentRecord, groups []schemaModelGroupResult, hasLocal map[ComponentID]bool) bool {
	for _, term := range terms {
		if schemaGroupParticleReferencesLocalGroup(term, records, groups, hasLocal) {
			return true
		}
	}
	return false
}

func schemaGroupLeafConflict(first, later schemaGroupLeaf, records []schemaComponentRecord, version XSDVersion) error {
	if !first.local && !later.local {
		return nil
	}
	if first.name == later.name {
		if schemaGroupLeavesHaveInconsistentTypes(first, later) {
			return newSchemaGroupElementConsistencyDiagnostic(later, first, version)
		}
		if first.local && later.local && first.sequence != nil && first.sequence == later.sequence && !first.repeated && !later.repeated && first.position < later.position && first.exactlyOnce {
			return nil
		}
		return newSchemaGroupOverlapDiagnostic(later, first, version)
	}
	if first.local && later.reference && schemaGroupSubstitutionMayMatch(records, later.name, first.name) ||
		later.local && first.reference && schemaGroupSubstitutionMayMatch(records, first.name, later.name) {
		return newSchemaGroupOverlapDiagnostic(later, first, version)
	}
	return nil
}

func schemaGroupLeavesHaveInconsistentTypes(first, later schemaGroupLeaf) bool {
	if !first.declaredType.IsZero() && !later.declaredType.IsZero() && first.declaredType != later.declaredType {
		return true
	}
	if !first.anonymous && !later.anonymous {
		return false
	}
	return !first.anonymous || !later.anonymous || first.anonymousID != later.anonymousID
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

func walkSchemaGroupLeaves(particle Particle, records []schemaComponentRecord, groups []schemaModelGroupResult, elements []schemaElementTypeResult, hasLocal, visitedRefOnly map[ComponentID]bool, context schemaGroupWalkContext, visit func(schemaGroupLeaf) error) error { //nolint:gocognit // Each resolved particle variant contributes its ordered leaf projection.
	switch term := particle.(type) {
	case ElementParticle:
		if term.facts == nil {
			return newSchemaBridgeInvariant(Loc{}, "model-group local element has no facts")
		}
		leaf := schemaGroupLeaf{name: term.Name(), declaredType: term.DeclaredType(), loc: schemaGroupLeafLoc(term.Loc(), context.via), declaration: term.Loc(), local: true, sequence: context.sequence, position: context.position, exactlyOnce: term.Occurrences().String() == "1/1", repeated: context.repeated}
		if reference, ok := term.TypeReference(); ok && reference.IsAnonymous() {
			id, hasID := reference.AnonymousID()
			if !hasID || id.IsZero() {
				return newSchemaBridgeInvariant(term.Loc(), "model-group anonymous local element has no type node identity")
			}
			leaf.anonymousID = id
			leaf.anonymous = true
		}
		return visit(leaf)
	case ElementReferenceParticle:
		if term.facts == nil {
			return newSchemaBridgeInvariant(Loc{}, "model-group element reference has no facts")
		}
		index := schemaGroupRecordByID(records, term.TargetID())
		if index < 0 || records[index].element == nil {
			return newSchemaBridgeInvariant(term.RefLoc(), "model-group element reference target has no element input")
		}
		leaf := schemaGroupLeaf{name: term.Ref(), declaredType: records[index].element.declaredType, loc: schemaGroupLeafLoc(term.RefLoc(), context.via), declaration: term.RefLoc(), reference: true}
		if elements[index].hasTypeReference && elements[index].typeReference.kind == SimpleTypeReferenceAnonymous {
			if !elements[index].typeReference.hasAnonymousID || elements[index].typeReference.anonymousID.IsZero() {
				return newSchemaBridgeInvariant(term.RefLoc(), "model-group referenced anonymous element has no type node identity")
			}
			leaf.anonymous = true
			leaf.anonymousID = elements[index].typeReference.anonymousID
		}
		return visit(leaf)
	case ModelGroupReferenceParticle:
		return walkSchemaGroupReferenceLeaves(term, records, groups, elements, hasLocal, visitedRefOnly, context, visit)
	case ChoiceParticle:
		if term.facts == nil {
			return newSchemaBridgeInvariant(Loc{}, "model-group choice has no facts")
		}
		context.sequence = nil
		context.repeated = context.repeated || schemaGroupOccurrenceMayRepeat(term.facts.occurrences)
		return walkSchemaGroupTerms(term.facts.alternatives, records, groups, elements, hasLocal, visitedRefOnly, context, visit)
	case SequenceParticle:
		if term.facts == nil {
			return newSchemaBridgeInvariant(Loc{}, "model-group sequence has no facts")
		}
		context.sequence = term.facts
		context.repeated = context.repeated || schemaGroupOccurrenceMayRepeat(term.facts.occurrences)
		return walkSchemaGroupTerms(term.facts.particles, records, groups, elements, hasLocal, visitedRefOnly, context, visit)
	}
	return newSchemaBridgeInvariant(particle.Loc(), "model-group has an unknown resolved particle")
}

func walkSchemaGroupReferenceLeaves(term ModelGroupReferenceParticle, records []schemaComponentRecord, groups []schemaModelGroupResult, elements []schemaElementTypeResult, hasLocal, visitedRefOnly map[ComponentID]bool, context schemaGroupWalkContext, visit func(schemaGroupLeaf) error) error {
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
	repeats := schemaGroupOccurrenceMayRepeat(term.facts.occurrences)
	if repeats || !context.repeated || context.via.IsZero() {
		context.via = term.RefLoc()
	}
	context.sequence = nil
	context.position = 0
	context.repeated = context.repeated || repeats
	return walkSchemaGroupLeaves(groups[index].particle, records, groups, elements, hasLocal, visitedRefOnly, context, visit)
}

func walkSchemaGroupTerms(terms []Particle, records []schemaComponentRecord, groups []schemaModelGroupResult, elements []schemaElementTypeResult, hasLocal, visitedRefOnly map[ComponentID]bool, context schemaGroupWalkContext, visit func(schemaGroupLeaf) error) error {
	for position, term := range terms {
		context.position = position
		if err := walkSchemaGroupLeaves(term, records, groups, elements, hasLocal, visitedRefOnly, context, visit); err != nil {
			return err
		}
	}
	return nil
}

func schemaGroupOccurrenceMayRepeat(occurrences particleOccurrenceRange) bool {
	maximum := occurrences.maximum.String()
	return maximum != "0" && maximum != "1"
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
	related := first.loc
	if related == later.loc && !first.declaration.IsZero() {
		related = first.declaration
	}
	diagnostic.related = []Loc{related}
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
