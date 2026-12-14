package goxsd9

import (
	"errors"
	"fmt"
)

// validateRepeatedNamedGroupSiblings proves attribution for the bounded repeated
// nested compositor placements after references and types have completed.
func validateRepeatedNamedGroupSiblings(records []schemaComponentRecord, groups []schemaModelGroupResult, elements []schemaElementTypeResult, version XSDVersion) error { //nolint:gocognit // Ordered group traversal and the two bounded sibling placements share one gate.
	for index, record := range records {
		if record.modelGroup == nil || !groups[index].present || groups[index].particle == nil {
			continue
		}
		switch outer := groups[index].particle.(type) {
		case ChoiceParticle:
			if countNestedSequences(outer.Alternatives()) < 2 {
				continue
			}
			if err := checkRepeatedChoiceSequences(outer.Alternatives(), records, elements, version); err != nil {
				return err
			}
		case SequenceParticle:
			if countNestedChoices(outer.Particles()) < 2 {
				continue
			}
			if err := checkRepeatedSequenceChoices(outer.Particles(), records, elements, version); err != nil {
				return err
			}
		}
	}
	return nil
}

func countNestedSequences(terms []Particle) int {
	count := 0
	for _, term := range terms {
		if _, ok := term.(SequenceParticle); ok {
			count++
		}
	}
	return count
}

func countNestedChoices(terms []Particle) int {
	count := 0
	for _, term := range terms {
		if _, ok := term.(ChoiceParticle); ok {
			count++
		}
	}
	return count
}

func checkRepeatedChoiceSequences(terms []Particle, records []schemaComponentRecord, elements []schemaElementTypeResult, version XSDVersion) error { //nolint:gocognit // Ordered FIRST references preserve independently provable conflicts after opaque terms.
	previous := make([]ElementReferenceParticle, 0)
	var unsupported error
	for _, term := range terms {
		first, opaque, err := namedGroupFirstReferences(term)
		if err != nil {
			return err
		}
		if !opaque.IsZero() {
			stageRepeatedUnsupported(&unsupported, unsupportedRepeatedGroupAttribution(opaque, previousReferenceLoc(previous), version))
		}
		for _, later := range first {
			for _, earlier := range previous {
				if err := checkRepeatedReferenceOverlap(earlier, later, records, elements, version); err != nil {
					if stageRepeatedUnsupported(&unsupported, err) {
						continue
					}
					return err
				}
			}
		}
		previous = append(previous, first...)
	}
	return unsupported
}

func namedGroupFirstReferences(term Particle) ([]ElementReferenceParticle, Loc, error) {
	switch value := term.(type) {
	case ElementReferenceParticle:
		return []ElementReferenceParticle{value}, Loc{}, nil
	case ModelGroupReferenceParticle:
		return nil, value.RefLoc(), nil
	case SequenceParticle:
		first := make([]ElementReferenceParticle, 0)
		var firstOpaque Loc
		for _, child := range value.Particles() {
			refs, opaque, err := namedGroupFirstReferences(child)
			if err != nil {
				return nil, Loc{}, err
			}
			if firstOpaque.IsZero() {
				firstOpaque = opaque
			}
			first = append(first, refs...)
			if !child.Occurrences().Minimum().IsZero() {
				break
			}
		}
		return first, firstOpaque, nil
	default:
		return nil, Loc{}, newSchemaBridgeInvariant(term.Loc(), "repeated named-group choice has an unexpected term")
	}
}

func previousReferenceLoc(refs []ElementReferenceParticle) Loc {
	if len(refs) == 0 {
		return Loc{}
	}
	return refs[0].RefLoc()
}

func checkRepeatedReferenceOverlap(first, later ElementReferenceParticle, records []schemaComponentRecord, elements []schemaElementTypeResult, version XSDVersion) error {
	for memberIndex, member := range records {
		if member.element == nil || !elements[memberIndex].present {
			continue
		}
		firstPath, firstMatch := schemaReferenceChoiceMatches(first.TargetID(), memberIndex, records, elements)
		if !firstMatch {
			continue
		}
		laterPath, laterMatch := schemaReferenceChoiceMatches(later.TargetID(), memberIndex, records, elements)
		if !laterMatch {
			continue
		}
		if schemaReferenceChoiceNeedsDerivationProof(memberIndex, firstPath, records, elements) || schemaReferenceChoiceNeedsDerivationProof(memberIndex, laterPath, records, elements) {
			diagnostic := unsupportedRepeatedGroupAttribution(later.RefLoc(), first.RefLoc(), version)
			diagnostic.cause = errors.Join(diagnostic.cause, errSchemaGroupReferenceChoiceDerivationProof)
			return diagnostic
		}
		return newSchemaGroupReferenceChoiceUPADiagnostic(first, later, member, firstPath, laterPath, records, elements, version)
	}
	return nil
}

type repeatedGroupToken struct {
	name        QName
	loc         Loc
	ref         ElementReferenceParticle
	referenced  bool
	nested      bool
	occurrences ParticleOccurrenceRange
}

func checkRepeatedSequenceChoices(terms []Particle, records []schemaComponentRecord, elements []schemaElementTypeResult, version XSDVersion) error { //nolint:gocognit // Check ordered sibling boundaries with exact occurrence ranges.
	prior := make([]repeatedGroupToken, 0)
	priorIndex := make([]int, 0)
	var unsupported error
	for index, term := range terms {
		tokens, opaque, err := repeatedSequenceTokens(term)
		if err != nil {
			return err
		}
		if !opaque.IsZero() {
			stageRepeatedUnsupported(&unsupported, unsupportedRepeatedGroupAttribution(opaque, firstRepeatedTokenLoc(prior), version))
		}
		for _, later := range tokens {
			for offset, first := range prior {
				if !first.nested && !later.nested {
					continue
				}
				if !repeatedGroupTokensOverlap(first, later, records, elements) {
					continue
				}
				if !repeatedSequenceBoundaryOpen(terms, priorIndex[offset], index) {
					continue
				}
				if first.name != later.name && (!first.referenced || !later.referenced) {
					stageRepeatedUnsupported(&unsupported, unsupportedRepeatedGroupAttribution(later.loc, first.loc, version))
					continue
				}
				if repeatedTokensNeedDerivationProof(first, later, records, elements) {
					diagnostic := unsupportedRepeatedGroupAttribution(later.loc, first.loc, version)
					diagnostic.cause = errors.Join(diagnostic.cause, errSchemaGroupReferenceChoiceDerivationProof)
					stageRepeatedUnsupported(&unsupported, diagnostic)
					continue
				}
				if repeatedSequenceBoundaryAmbiguous(terms[priorIndex[offset]], first) {
					if err := repeatedSequenceUPADiagnostic(first, later, records, elements, version); err != nil {
						if stageRepeatedUnsupported(&unsupported, err) {
							continue
						}
						return err
					}
				}
			}
		}
		for _, token := range tokens {
			prior = append(prior, token)
			priorIndex = append(priorIndex, index)
		}
	}
	return unsupported
}

func repeatedSequenceTokens(term Particle) ([]repeatedGroupToken, Loc, error) {
	switch value := term.(type) {
	case ElementParticle:
		return []repeatedGroupToken{{name: value.Name(), loc: value.Loc(), occurrences: value.Occurrences()}}, Loc{}, nil
	case ElementReferenceParticle:
		return []repeatedGroupToken{{name: value.Ref(), loc: value.RefLoc(), ref: value, referenced: true, occurrences: value.Occurrences()}}, Loc{}, nil
	case ModelGroupReferenceParticle:
		return nil, value.RefLoc(), nil
	case ChoiceParticle:
		all := make([]repeatedGroupToken, 0)
		var firstOpaque Loc
		for _, alternative := range value.Alternatives() {
			tokens, opaque, err := repeatedSequenceTokens(alternative)
			if err != nil {
				return nil, Loc{}, err
			}
			if firstOpaque.IsZero() {
				firstOpaque = opaque
			}
			for _, token := range tokens {
				token.nested = true
				all = append(all, token)
			}
		}
		return all, firstOpaque, nil
	default:
		return nil, Loc{}, newSchemaBridgeInvariant(term.Loc(), "repeated named-group sequence has an unexpected term")
	}
}

func firstRepeatedTokenLoc(tokens []repeatedGroupToken) Loc {
	if len(tokens) == 0 {
		return Loc{}
	}
	return tokens[0].loc
}

func repeatedGroupTokensOverlap(first, later repeatedGroupToken, records []schemaComponentRecord, elements []schemaElementTypeResult) bool {
	if first.name == later.name {
		return true
	}
	for index, member := range records {
		if member.element == nil || !elements[index].present {
			continue
		}
		firstMatch := first.name == member.name
		if first.referenced {
			_, firstMatch = schemaReferenceChoiceMatches(first.ref.TargetID(), index, records, elements)
		}
		laterMatch := later.name == member.name
		if later.referenced {
			_, laterMatch = schemaReferenceChoiceMatches(later.ref.TargetID(), index, records, elements)
		}
		if firstMatch && laterMatch {
			return true
		}
	}
	return false
}

func repeatedTokensNeedDerivationProof(first, later repeatedGroupToken, records []schemaComponentRecord, elements []schemaElementTypeResult) bool {
	if !first.referenced || !later.referenced {
		return false
	}
	for index, member := range records {
		if member.element == nil || !elements[index].present {
			continue
		}
		firstPath, firstMatch := schemaReferenceChoiceMatches(first.ref.TargetID(), index, records, elements)
		if !firstMatch {
			continue
		}
		laterPath, laterMatch := schemaReferenceChoiceMatches(later.ref.TargetID(), index, records, elements)
		if !laterMatch {
			continue
		}
		if schemaReferenceChoiceNeedsDerivationProof(index, firstPath, records, elements) || schemaReferenceChoiceNeedsDerivationProof(index, laterPath, records, elements) {
			return true
		}
	}
	return false
}

func repeatedSequenceBoundaryOpen(terms []Particle, first, later int) bool {
	for index := first + 1; index < later; index++ {
		if !repeatedNamedGroupTermNullable(terms[index]) {
			return false
		}
	}
	return true
}

func repeatedNamedGroupTermNullable(term Particle) bool {
	if term.Occurrences().Minimum().IsZero() {
		return true
	}
	choice, ok := term.(ChoiceParticle)
	if !ok {
		return false
	}
	for _, alternative := range choice.Alternatives() {
		if repeatedNamedGroupTermNullable(alternative) {
			return true
		}
	}
	return false
}

func repeatedSequenceBoundaryAmbiguous(first Particle, token repeatedGroupToken) bool {
	if repeatedOccurrenceVariable(token.occurrences) || token.occurrences.Minimum().IsZero() ||
		first.Occurrences().Minimum().IsZero() || repeatedOccurrenceVariable(first.Occurrences()) {
		return true
	}
	choice, ok := first.(ChoiceParticle)
	if !ok {
		return false
	}
	for _, alternative := range choice.Alternatives() {
		if alternative.Occurrences().Minimum().IsZero() {
			return true
		}
	}
	return false
}

func repeatedOccurrenceVariable(occurrences ParticleOccurrenceRange) bool {
	maximum, finite := occurrences.Maximum().Finite()
	return !finite || maximum.Compare(occurrences.Minimum()) > 0
}

func stageRepeatedUnsupported(staged *error, candidate error) bool {
	var diagnostic Diagnostic
	if !errors.As(candidate, &diagnostic) || diagnostic.Class() != FailureUnsupported {
		return false
	}
	if *staged == nil {
		*staged = candidate
	}
	return true
}

func repeatedSequenceUPADiagnostic(first, later repeatedGroupToken, records []schemaComponentRecord, elements []schemaElementTypeResult, version XSDVersion) error {
	if first.referenced && later.referenced {
		return checkRepeatedReferenceOverlap(first.ref, later.ref, records, elements, version)
	}
	return Diagnostic{
		class: FailureInvalid, code: diagnosticSchemaGroupReferenceChoiceUPACode,
		loc: later.loc, related: []Loc{first.loc},
		message: fmt.Sprintf("named model-group sibling particles both match %q", later.name),
		specRef: schemaGroupNonAmbiguousSpecRef(version), cause: errSchemaGroupReferenceChoiceUPA,
	}
}

func unsupportedRepeatedGroupAttribution(later, first Loc, version XSDVersion) Diagnostic {
	diagnostic := newSchemaSyntaxUnsupportedForVersion(later, "named model-group sibling attribution through an opaque or overlapping term is not implemented", version)
	if !first.IsZero() {
		diagnostic.related = []Loc{first}
	}
	diagnostic.specRef = schemaGroupNonAmbiguousSpecRef(version)
	return diagnostic
}
