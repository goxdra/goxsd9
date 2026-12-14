package goxsd9

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func repeatedGroupSource(version, model string) string {
	return `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:siblings" targetNamespace="urn:siblings" elementFormDefault="qualified" version="` + version + `"><xs:group name="Outer">` + model + `</xs:group><xs:element name="a" type="xs:integer"/><xs:element name="b" type="xs:integer"/><xs:element name="c" type="xs:integer"/><xs:element name="d" type="xs:integer"/></xs:schema>`
}

func TestRepeatedNamedGroupSiblingGraphVisibility(t *testing.T) { //nolint:gocognit // Each graph checks copied public IDs and source locations under every policy.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, edge := range []struct{ name, rootNS, childNS, directive string }{
			{"include", "urn:siblings", ` targetNamespace="urn:siblings"`, `<xs:include schemaLocation="child.xsd"/>`},
			{"import", "urn:root", ` targetNamespace="urn:siblings"`, `<xs:import namespace="urn:siblings" schemaLocation="child.xsd"/>`},
			{"chameleon", "urn:siblings", "", `<xs:include schemaLocation="child.xsd"/>`},
		} {
			for _, shape := range []struct{ outer, inner string }{{"sequence", "choice"}, {"choice", "sequence"}} {
				t.Run(profile.name+"/"+edge.name+"/"+shape.outer, func(t *testing.T) {
					rootText := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="` + edge.rootNS + `" version="` + profile.version + `">` + edge.directive + `</xs:schema>`
					model := `<xs:` + shape.outer + `><xs:` + shape.inner + `><xs:element ref="g:a"/></xs:` + shape.inner + `><xs:` + shape.inner + `><xs:element ref="g:c"/></xs:` + shape.inner + `></xs:` + shape.outer + `>`
					child := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:siblings"` + edge.childNS + ` version="` + profile.version + `"><xs:group name="Outer">` + model + `</xs:group><xs:element name="a" type="xs:integer"/><xs:element name="c" type="xs:integer"/></xs:schema>`
					root, err := NewResolvedSource(context.Background(), "root.xsd", &discoveryReader{data: []byte(rootText)})
					if err != nil {
						t.Fatal(err)
					}
					schema, err := ParseSchemaWithPolicy(root, &discoveryResolver{fixtures: map[string]discoveryFixture{"child.xsd": {id: "child.xsd", contents: child}}}, profile.policy)
					if err != nil {
						t.Fatal(err)
					}
					definition := repeatedGroupDefinition(t, schema)
					if definition.ID().Source() != "child.xsd" {
						t.Fatalf("group source = %s", definition.ID().Source())
					}
					var terms []Particle
					if outer, ok := definition.Particle().(SequenceParticle); ok {
						terms = outer.Particles()
					}
					if outer, ok := definition.Particle().(ChoiceParticle); ok {
						terms = outer.Alternatives()
					}
					if len(terms) != 2 || terms[0].Loc().Source() != "child.xsd" || terms[1].Loc().Source() != "child.xsd" {
						t.Fatalf("graph sibling facts = %v", terms)
					}
				})
			}
		}
	}
}

func repeatedGroupDefinition(t *testing.T, schema Schema) ModelGroupDefinition {
	t.Helper()
	components := schema.FindKind(ComponentKindModelGroupDefinition, mustTestQName(t, "urn:siblings", "Outer"))
	if len(components) != 1 {
		t.Fatalf("Outer components = %d", len(components))
	}
	definition, ok := components[0].ModelGroupDefinition()
	if !ok {
		t.Fatal("Outer has no model-group definition")
	}
	return definition
}

func testRepeatedNestedOpaqueAndOmitted(t *testing.T, inner, namespace string, source func(string, string) string) { //nolint:gocognit // One matrix checks the symmetric named-group placements.
	t.Helper()
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct {
			name                        string
			firstOmitted, secondOmitted bool
		}{
			{"authored", false, false},
			{"first omitted", true, false},
			{"second omitted", false, true},
			{"both omitted", true, true},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				firstBounds := ""
				if test.firstOmitted {
					firstBounds = ` minOccurs="0" maxOccurs="0"`
				}
				secondBounds := ""
				if test.secondOmitted {
					secondBounds = ` minOccurs="0" maxOccurs="0"`
				}
				body := `<xs:` + inner + firstBounds + `><xs:element ref="g:first"/></xs:` + inner + `><xs:` + inner + secondBounds + `><xs:group ref="g:Target"/></xs:` + inner + `>`
				root := source(profile.version, body)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if test.firstOmitted || test.secondOmitted {
					if err != nil || len(schema.FindKind(ComponentKindModelGroupDefinition, mustTestQName(t, namespace, "Outer"))) != 1 {
						t.Fatalf("omitted sibling = %v, %v", schema, err)
					}
					return
				}
				assertZeroSchema(t, schema)
				diagnostic := requireDiagnostic(t, err)
				if diagnostic.Class() != FailureUnsupported || diagnostic.Code() != UnsupportedSchemaSyntaxCode || diagnostic.Loc() != namedGroupChoiceLoc(t, root, `ref="g:Target"`) || !reflect.DeepEqual(diagnostic.Related(), []Loc{namedGroupChoiceLoc(t, root, `ref="g:first"`)}) || diagnostic.SpecRef() != schemaGroupNonAmbiguousSpecRef(profile.factVersion) || !errors.Is(err, ErrUnsupported) {
					t.Fatalf("opaque group diagnostic = %s related %v cause %v", diagnostic, diagnostic.Related(), err)
				}
			})
		}
	}
}

func TestRepeatedNamedGroupChoiceTrailingGroupReference(t *testing.T) { //nolint:gocognit // Public facts and the reached-FIRST control share one authored model.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, firstBounds := range []struct{ name, bounds string }{{"mandatory", ""}, {"nullable", ` minOccurs="0"`}} {
			t.Run(profile.name+"/"+firstBounds.name, func(t *testing.T) {
				children := `<xs:sequence minOccurs="2" maxOccurs="18446744073709551616"><xs:element ref="g:first"/></xs:sequence>` +
					`<xs:sequence minOccurs="0" maxOccurs="2"><xs:element ref="g:last"` + firstBounds.bounds + `/><xs:group ref="g:Target" minOccurs="1" maxOccurs="2"/></xs:sequence>`
				root := nestedGroupSequenceSchema(profile.version, children)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if firstBounds.bounds != "" {
					assertZeroSchema(t, schema)
					diagnostic := requireDiagnostic(t, err)
					if diagnostic.Class() != FailureUnsupported || diagnostic.Code() != UnsupportedSchemaSyntaxCode || diagnostic.Feature() != FeatureSchemaSyntax || diagnostic.Loc() != namedGroupChoiceLoc(t, root, `ref="g:Target" minOccurs="1"`) || !reflect.DeepEqual(diagnostic.Related(), []Loc{namedGroupChoiceLoc(t, root, `ref="g:first"`)}) || diagnostic.SpecRef() != schemaGroupNonAmbiguousSpecRef(profile.factVersion) || !errors.Is(err, ErrUnsupported) {
						t.Fatalf("reached FIRST = %s related %v cause %v", diagnostic, diagnostic.Related(), err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				outer := namedSequenceGroup(t, schema, "urn:nested-sequence", "Outer")
				target := namedSequenceGroup(t, schema, "urn:nested-sequence", "Target")
				choice, ok := outer.Particle().(ChoiceParticle)
				if !ok || choice.Occurrences().String() != "1/1" || len(choice.Alternatives()) != 2 {
					t.Fatalf("outer choice = %T %s", outer.Particle(), outer.Particle().Occurrences())
				}
				alternatives := choice.Alternatives()
				first, firstOK := alternatives[0].(SequenceParticle)
				second, secondOK := alternatives[1].(SequenceParticle)
				if !firstOK || !secondOK || first.Occurrences().String() != "2/18446744073709551616" || second.Occurrences().String() != "0/2" || first.Loc() != namedGroupChoiceLoc(t, root, `<xs:sequence minOccurs="2"`) || second.Loc() != namedGroupChoiceLoc(t, root, `<xs:sequence minOccurs="0"`) {
					t.Fatalf("nested sequences = %T/%T", alternatives[0], alternatives[1])
				}
				firstTerms := first.Particles()
				secondTerms := second.Particles()
				if len(firstTerms) != 1 || len(secondTerms) != 2 {
					t.Fatalf("child order = %d/%d", len(firstTerms), len(secondTerms))
				}
				firstRef, firstOK := firstTerms[0].(ElementReferenceParticle)
				secondRef, secondOK := secondTerms[0].(ElementReferenceParticle)
				groupRef, groupOK := secondTerms[1].(ModelGroupReferenceParticle)
				if !firstOK || !secondOK || !groupOK || firstRef.Ref() != mustTestQName(t, "urn:nested-sequence", "first") || secondRef.Ref() != mustTestQName(t, "urn:nested-sequence", "last") || firstRef.Occurrences().String() != "1/1" || secondRef.Occurrences().String() != "1/1" || firstRef.RefLoc() != namedGroupChoiceLoc(t, root, `ref="g:first"`) || secondRef.RefLoc() != namedGroupChoiceLoc(t, root, `ref="g:last"`) {
					t.Fatalf("leading refs = %T/%T", firstTerms[0], secondTerms[0])
				}
				if groupRef.Ref() != target.Name() || groupRef.TargetID() != target.ID() || groupRef.Occurrences().String() != "1/2" || groupRef.RefLoc() != namedGroupChoiceLoc(t, root, `ref="g:Target" minOccurs="1"`) {
					t.Fatalf("trailing group ref = %v", groupRef)
				}
				alternatives[0] = nil
				secondTerms[1] = nil
				if choice.Alternatives()[0] == nil || second.Particles()[1] == nil {
					t.Fatal("returned particle slices mutated completed facts")
				}
			})
		}
	}
}

func TestRepeatedNamedGroupSiblingsPublicFacts(t *testing.T) { //nolint:gocognit // The public query checks authored order, identity, exact ranges, locations, and copy isolation.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []struct {
			name, outer, sibling string
			count                int
		}{
			{"sequence zero", "sequence", "choice", 0}, {"sequence one", "sequence", "choice", 1}, {"sequence two", "sequence", "choice", 2}, {"sequence three", "sequence", "choice", 3},
			{"choice zero", "choice", "sequence", 0}, {"choice one", "choice", "sequence", 1}, {"choice two", "choice", "sequence", 2}, {"choice three", "choice", "sequence", 3},
		} {
			t.Run(profile.name+"/"+shape.name, func(t *testing.T) {
				parts := make([]string, 0, 2*shape.count)
				for index := 0; index < shape.count; index++ {
					parts = append(parts, `<xs:`+shape.sibling+` minOccurs="2" maxOccurs="18446744073709551616"><xs:element ref="g:`+[]string{"a", "c", "d"}[index]+`" minOccurs="0" maxOccurs="unbounded"/></xs:`+shape.sibling+`>`)
					if index == 0 && shape.count > 1 {
						parts = append(parts, `<xs:element ref="g:b"/>`)
					}
				}
				model := `<xs:` + shape.outer + `>` + strings.Join(parts, "") + `</xs:` + shape.outer + `>`
				root := repeatedGroupSource(profile.version, model)
				var first []Component
				for repeat := 0; repeat < 2; repeat++ {
					schema, err := parseReferenceChoicePublic(t, root, profile.policy)
					if err != nil {
						t.Fatal(err)
					}
					if repeat == 0 {
						first = schema.Components()
					}
					if !reflect.DeepEqual(first, schema.Components()) {
						t.Fatal("repeated parse changed component identities or order")
					}
					definition := repeatedGroupDefinition(t, schema)
					var terms []Particle
					if sequence, ok := definition.Particle().(SequenceParticle); ok {
						terms = sequence.Particles()
					}
					if choice, ok := definition.Particle().(ChoiceParticle); ok {
						terms = choice.Alternatives()
					}
					wantCount := shape.count
					if shape.count > 1 {
						wantCount++
					}
					if len(terms) != wantCount {
						t.Fatalf("terms = %d, want %d", len(terms), wantCount)
					}
					nestedIndex := 0
					for index, term := range terms {
						if index == 1 && shape.count > 1 {
							ref, ok := term.(ElementReferenceParticle)
							if !ok || ref.TargetID().IsZero() || ref.Ref() != mustTestQName(t, "urn:siblings", "b") || ref.RefLoc() != namedGroupChoiceLoc(t, root, `ref="g:b"`) {
								t.Fatalf("intervening term = %T", term)
							}
							continue
						}
						nestedIndex++
						if term.Occurrences().String() != "2/18446744073709551616" || term.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `<xs:`+shape.sibling+` minOccurs="2"`, nestedIndex) {
							t.Fatalf("nested term %d = %T %s", index, term, term.Occurrences())
						}
						var children []Particle
						if choice, ok := term.(ChoiceParticle); ok {
							children = choice.Alternatives()
						}
						if sequence, ok := term.(SequenceParticle); ok {
							children = sequence.Particles()
						}
						if len(children) != 1 {
							t.Fatalf("nested children = %d", len(children))
						}
						ref, ok := children[0].(ElementReferenceParticle)
						name := []string{"a", "c", "d"}[nestedIndex-1]
						targets := schema.FindKind(ComponentKindElementDeclaration, mustTestQName(t, "urn:siblings", name))
						if !ok || len(targets) != 1 || ref.TargetID() != targets[0].ID() || ref.Ref() != mustTestQName(t, "urn:siblings", name) || ref.Occurrences().String() != "0/unbounded" || ref.RefLoc() != namedGroupChoiceLoc(t, root, `ref="g:`+name+`"`) {
							t.Fatalf("nested ref = %T", children[0])
						}
					}
					if len(terms) > 0 {
						terms[0] = nil
						if definition.Particle() == nil {
							t.Fatal("returned slice changed definition")
						}
					}
				}
			})
		}
	}
}

func TestRepeatedNamedGroupSiblingAmbiguity(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct{ name, model, first, later string }{
			{"choice first", `<xs:choice><xs:sequence><xs:element ref="g:a"/><xs:element ref="g:b"/></xs:sequence><xs:sequence><xs:element ref="g:a"/><xs:element ref="g:c"/></xs:sequence></xs:choice>`, `ref="g:a"`, `ref="g:a"`},
			{"sequence optional", `<xs:sequence><xs:choice minOccurs="0"><xs:element ref="g:a"/></xs:choice><xs:choice><xs:element ref="g:a"/></xs:choice></xs:sequence>`, `ref="g:a"`, `ref="g:a"`},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := repeatedGroupSource(profile.version, test.model)
				schema, err := parseReferenceChoicePublic(t, root, profile.policy)
				assertZeroSchema(t, schema)
				diagnostic := requireDiagnostic(t, err)
				wantLater := allParticleTestTokenLoc(t, "root.xsd", root, test.later, 2)
				wantFirst := allParticleTestTokenLoc(t, "root.xsd", root, test.first, 1)
				if diagnostic.Class() != FailureInvalid || diagnostic.Code() != diagnosticSchemaGroupReferenceChoiceUPACode || diagnostic.Loc() != wantLater || len(diagnostic.Related()) == 0 || diagnostic.Related()[0] != wantFirst || diagnostic.SpecRef() != schemaGroupNonAmbiguousSpecRef(profile.factVersion) || !errors.Is(err, errSchemaGroupReferenceChoiceUPA) {
					t.Fatalf("ambiguity = %s related %v cause %v", diagnostic, diagnostic.Related(), err)
				}
			})
		}
	}
}

func TestRepeatedNamedGroupSequenceAlternativesSharedSubstitution(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		model := `<xs:choice><xs:sequence><xs:element ref="g:a"/></xs:sequence><xs:sequence><xs:element ref="g:c"/></xs:sequence></xs:choice>`
		root := repeatedGroupSource(profile.version, model)
		root = strings.Replace(root, `<xs:element name="c" type="xs:integer"/>`, `<xs:element name="c" type="xs:integer" substitutionGroup="g:a"/>`, 1)
		schema, err := parseReferenceChoicePublic(t, root, profile.policy)
		assertZeroSchema(t, schema)
		diagnostic := requireDiagnostic(t, err)
		wantRelated := []Loc{
			namedGroupChoiceLoc(t, root, `ref="g:a"`),
			namedGroupChoiceLoc(t, root, `<xs:element name="a"`),
			namedGroupChoiceLoc(t, root, `<xs:element name="c"`),
			namedGroupChoiceLoc(t, root, `substitutionGroup="g:a"`),
		}
		if diagnostic.Class() != FailureInvalid || diagnostic.Code() != diagnosticSchemaGroupReferenceChoiceUPACode || diagnostic.Loc() != namedGroupChoiceLoc(t, root, `ref="g:c"`) || !reflect.DeepEqual(diagnostic.Related(), wantRelated) || diagnostic.SpecRef() != schemaGroupNonAmbiguousSpecRef(profile.factVersion) || !errors.Is(err, errSchemaGroupReferenceChoiceUPA) {
			t.Fatalf("shared substitution = %s related %v cause %v", diagnostic, diagnostic.Related(), err)
		}
	}
}

func TestRepeatedNamedGroupChoicesEnforceElementConsistency(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		model := `<xs:choice><xs:element name="same" type="xs:string"/></xs:choice><xs:choice><xs:element name="same" type="xs:integer"/></xs:choice>`
		root := namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, model, "")
		schema, err := parseReferenceChoicePublic(t, root, profile.policy)
		assertZeroSchema(t, schema)
		diagnostic := requireDiagnostic(t, err)
		wantFirst := allParticleTestTokenLoc(t, "root.xsd", root, `<xs:element name="same"`, 1)
		wantLater := allParticleTestTokenLoc(t, "root.xsd", root, `<xs:element name="same"`, 2)
		if diagnostic.Class() != FailureInvalid || diagnostic.Code() != diagnosticSchemaGroupElementConsistencyCode || diagnostic.Loc() != wantLater || !reflect.DeepEqual(diagnostic.Related(), []Loc{wantFirst}) || diagnostic.SpecRef() != schemaGroupElementConsistencySpecRef(profile.factVersion) || !errors.Is(err, errSchemaGroupElementConsistency) {
			t.Fatalf("inconsistent sibling types = %s related %v cause %v", diagnostic, diagnostic.Related(), err)
		}
	}
}

func TestRepeatedNamedGroupSequenceBoundaryProof(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct{ name, middle string }{
			{"mandatory same token", ""},
			{"required separator", `<xs:element ref="g:b"/>`},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				model := `<xs:sequence><xs:choice><xs:element ref="g:a"/></xs:choice>` + test.middle + `<xs:choice><xs:element ref="g:a"/></xs:choice></xs:sequence>`
				root := repeatedGroupSource(profile.version, model)
				schema, err := parseReferenceChoicePublic(t, root, profile.policy)
				if err != nil {
					t.Fatalf("deterministic mandatory siblings: %v", err)
				}
				outer, ok := repeatedGroupDefinition(t, schema).Particle().(SequenceParticle)
				want := 2 + strings.Count(test.middle, "<xs:element")
				if !ok || len(outer.Particles()) != want {
					t.Fatalf("deterministic sequence = %v", outer)
				}
			})
		}
	}
}

func TestRepeatedNamedGroupPositionSpecificBounds(t *testing.T) { //nolint:gocognit // Public parses distinguish fixed, variable, and disjoint alternative ranges under each policy.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct {
			name, first, later, firstRange, laterRange string
			invalid                                    bool
		}{
			{"disjoint variable alternative", `<xs:choice><xs:element ref="g:a"/><xs:element ref="g:b" minOccurs="1" maxOccurs="2"/></xs:choice>`, `<xs:choice><xs:element ref="g:a"/></xs:choice>`, "1/1", "1/1", false},
			{"fixed leaf", `<xs:choice><xs:element ref="g:a" minOccurs="2" maxOccurs="2"/></xs:choice>`, `<xs:choice><xs:element ref="g:a"/></xs:choice>`, "2/2", "1/1", false},
			{"fixed outer", `<xs:choice minOccurs="2" maxOccurs="2"><xs:element ref="g:a"/></xs:choice>`, `<xs:choice><xs:element ref="g:a"/></xs:choice>`, "1/1", "1/1", false},
			{"huge fixed leaf", `<xs:choice><xs:element ref="g:a" minOccurs="18446744073709551616" maxOccurs="18446744073709551616"/></xs:choice>`, `<xs:choice><xs:element ref="g:a"/></xs:choice>`, "18446744073709551616/18446744073709551616", "1/1", false},
			{"variable matching leaf", `<xs:choice><xs:element ref="g:a" minOccurs="1" maxOccurs="2"/></xs:choice>`, `<xs:choice><xs:element ref="g:a"/></xs:choice>`, "", "", true},
			{"variable outer", `<xs:choice minOccurs="1" maxOccurs="2"><xs:element ref="g:a"/></xs:choice>`, `<xs:choice><xs:element ref="g:a"/></xs:choice>`, "", "", true},
			{"nullable other alternative", `<xs:choice><xs:element ref="g:a"/><xs:element ref="g:b" minOccurs="0"/></xs:choice>`, `<xs:choice><xs:element ref="g:a"/></xs:choice>`, "", "", true},
			{"fixed outer variable leaf", `<xs:choice minOccurs="2" maxOccurs="2"><xs:element ref="g:a" minOccurs="1" maxOccurs="2"/></xs:choice>`, `<xs:choice><xs:element ref="g:a"/></xs:choice>`, "", "", true},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := repeatedGroupSource(profile.version, `<xs:sequence>`+test.first+test.later+`</xs:sequence>`)
				schema, err := parseReferenceChoicePublic(t, root, profile.policy)
				if test.invalid {
					assertZeroSchema(t, schema)
					assertRepeatedSiblingDiagnostic(t, root, err, profile.factVersion, FailureInvalid, diagnosticSchemaGroupReferenceChoiceUPACode, `ref="g:a"`, 2, `ref="g:a"`, 1, errSchemaGroupReferenceChoiceUPA)
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				sequence, ok := repeatedGroupDefinition(t, schema).Particle().(SequenceParticle)
				if !ok || len(sequence.Particles()) != 2 {
					t.Fatalf("sequence = %v", sequence)
				}
				firstChoice, firstOK := sequence.Particles()[0].(ChoiceParticle)
				laterChoice, laterOK := sequence.Particles()[1].(ChoiceParticle)
				if !firstOK || !laterOK || len(firstChoice.Alternatives()) == 0 || len(laterChoice.Alternatives()) != 1 {
					t.Fatalf("nested choices = %v", sequence.Particles())
				}
				first, firstOK := firstChoice.Alternatives()[0].(ElementReferenceParticle)
				later, laterOK := laterChoice.Alternatives()[0].(ElementReferenceParticle)
				if !firstOK || !laterOK {
					t.Fatalf("nested references = %v, %v", firstChoice.Alternatives(), laterChoice.Alternatives())
				}
				if first.Occurrences().String() != test.firstRange || later.Occurrences().String() != test.laterRange || first.RefLoc() != allParticleTestTokenLoc(t, "root.xsd", root, `ref="g:a"`, 1) || later.RefLoc() != allParticleTestTokenLoc(t, "root.xsd", root, `ref="g:a"`, 2) || first.Ref() != later.Ref() || first.TargetID() != later.TargetID() {
					t.Fatalf("public references = %v, %v", first, later)
				}
				if test.name == "fixed outer" && sequence.Particles()[0].Occurrences().String() != "2/2" {
					t.Fatalf("fixed outer range = %s", sequence.Particles()[0].Occurrences())
				}
				if test.name == "disjoint variable alternative" {
					if len(firstChoice.Alternatives()) != 2 {
						t.Fatalf("first alternatives = %v", firstChoice.Alternatives())
					}
					alternative, ok := firstChoice.Alternatives()[1].(ElementReferenceParticle)
					if !ok {
						t.Fatalf("disjoint alternative = %T", firstChoice.Alternatives()[1])
					}
					if alternative.Occurrences().String() != "1/2" || alternative.Ref() != mustTestQName(t, "urn:siblings", "b") || alternative.RefLoc() != namedGroupChoiceLoc(t, root, `ref="g:b"`) {
						t.Fatalf("disjoint alternative = %v", alternative)
					}
				}
			})
		}
	}
}

func assertRepeatedSiblingDiagnostic(t *testing.T, root string, err error, version XSDVersion, class FailureClass, code, later string, laterN int, first string, firstN int, cause error) {
	t.Helper()
	diagnostic := requireDiagnostic(t, err)
	wantLater := allParticleTestTokenLoc(t, "root.xsd", root, later, laterN)
	wantFirst := allParticleTestTokenLoc(t, "root.xsd", root, first, firstN)
	wantRelated := []Loc{wantFirst}
	if strings.Contains(first, `ref="g:a"`) && strings.Contains(later, `ref="g:a"`) {
		wantRelated = append(wantRelated, namedGroupChoiceLoc(t, root, `<xs:element name="a"`))
	}
	if diagnostic.Class() != class || diagnostic.Code() != code || diagnostic.Loc() != wantLater || !reflect.DeepEqual(diagnostic.Related(), wantRelated) || diagnostic.SpecRef() != schemaGroupNonAmbiguousSpecRef(version) || !errors.Is(err, cause) {
		t.Fatalf("diagnostic = %s, related %v, cause %v", diagnostic, diagnostic.Related(), err)
	}
}

func TestRepeatedNamedGroupLocalPositionProof(t *testing.T) { //nolint:gocognit // Same-type locals reach bounded attribution; differing types still fail consistency first.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct {
			name, first, later, code string
			class                    FailureClass
			cause                    error
		}{
			{"mandatory local", `<xs:choice><xs:element name="x" type="xs:integer"/></xs:choice>`, `<xs:choice><xs:element name="x" type="xs:integer"/></xs:choice>`, "", "", nil},
			{"optional local", `<xs:choice minOccurs="0"><xs:element name="x" type="xs:integer"/></xs:choice>`, `<xs:choice><xs:element name="x" type="xs:integer"/></xs:choice>`, diagnosticSchemaGroupReferenceChoiceUPACode, FailureInvalid, errSchemaGroupReferenceChoiceUPA},
			{"different local type", `<xs:choice><xs:element name="x" type="xs:string"/></xs:choice>`, `<xs:choice><xs:element name="x" type="xs:integer"/></xs:choice>`, diagnosticSchemaGroupElementConsistencyCode, FailureInvalid, errSchemaGroupElementConsistency},
			{"mandatory local and reference", `<xs:choice><xs:element name="a" type="xs:integer"/></xs:choice>`, `<xs:choice><xs:element ref="g:a"/></xs:choice>`, "", "", nil},
			{"optional local and reference", `<xs:choice minOccurs="0"><xs:element name="a" type="xs:integer"/></xs:choice>`, `<xs:choice><xs:element ref="g:a"/></xs:choice>`, diagnosticSchemaGroupReferenceChoiceUPACode, FailureInvalid, errSchemaGroupReferenceChoiceUPA},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := repeatedGroupSource(profile.version, `<xs:sequence>`+test.first+test.later+`</xs:sequence>`)
				schema, err := parseReferenceChoicePublic(t, root, profile.policy)
				if test.code == "" {
					if err != nil {
						t.Fatal(err)
					}
					sequence, ok := repeatedGroupDefinition(t, schema).Particle().(SequenceParticle)
					if !ok || len(sequence.Particles()) != 2 {
						t.Fatalf("lost sibling: %v", sequence)
					}
					return
				}
				assertZeroSchema(t, schema)
				firstMarker := `<xs:element name="x"`
				laterMarker := firstMarker
				laterN := 2
				if strings.Contains(test.later, `ref="g:a"`) {
					firstMarker = `<xs:element name="a"`
					laterMarker = `ref="g:a"`
					laterN = 1
				}
				diagnostic := requireDiagnostic(t, err)
				specRef := schemaGroupNonAmbiguousSpecRef(profile.factVersion)
				if test.code == diagnosticSchemaGroupElementConsistencyCode {
					specRef = schemaGroupElementConsistencySpecRef(profile.factVersion)
				}
				if diagnostic.Class() != test.class || diagnostic.Code() != test.code || diagnostic.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, laterMarker, laterN) || !reflect.DeepEqual(diagnostic.Related(), []Loc{allParticleTestTokenLoc(t, "root.xsd", root, firstMarker, 1)}) || diagnostic.SpecRef() != specRef || !errors.Is(err, test.cause) {
					t.Fatalf("local diagnostic = %s related %v cause %v", diagnostic, diagnostic.Related(), err)
				}
			})
		}
	}
}

func TestRepeatedNamedGroupEffectiveTypeConsistency(t *testing.T) { //nolint:gocognit // Each public profile distinguishes effective identity, lexical order, and omission.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, target := range []struct {
			name, global, localType, extra string
			matches                        bool
		}{
			{"anonymous simple", `<xs:element name="a"><xs:simpleType><xs:restriction base="xs:boolean"/></xs:simpleType></xs:element>`, "xs:integer", "", false},
			{"anonymous complex", `<xs:element name="a"><xs:complexType><xs:sequence><xs:element name="z" type="xs:integer"/></xs:sequence></xs:complexType></xs:element>`, "xs:integer", "", false},
			{"default anyType", `<xs:element name="a"/>`, "xs:integer", "", false},
			{"matching builtin", `<xs:element name="a" type="xs:integer"/>`, "xs:integer", "", true},
			{"matching named", `<xs:element name="a" type="g:Count"/>`, "g:Count", `<xs:simpleType name="Count"><xs:restriction base="xs:integer"/></xs:simpleType>`, true},
		} {
			for _, localFirst := range []bool{true, false} {
				order := "reference first"
				if localFirst {
					order = "local first"
				}
				for _, bounds := range []struct{ name, attrs string }{
					{"mandatory", ""},
					{"optional", ` minOccurs="0"`},
					{"omitted", ` minOccurs="0" maxOccurs="0"`},
				} {
					t.Run(profile.name+"/"+target.name+"/"+order+"/"+bounds.name, func(t *testing.T) {
						local := `<xs:choice><xs:element name="a" type="` + target.localType + `"/></xs:choice>`
						ref := `<xs:choice><xs:element ref="g:a"/></xs:choice>`
						first, later := local, ref
						if !localFirst {
							first, later = ref, local
						}
						first = strings.Replace(first, `<xs:choice>`, `<xs:choice`+bounds.attrs+`>`, 1)
						root := repeatedGroupSource(profile.version, `<xs:sequence>`+first+later+`</xs:sequence>`)
						root = strings.Replace(root, `<xs:element name="a" type="xs:integer"/><xs:element name="b"`, target.global+`<xs:element name="b"`, 1)
						root = strings.Replace(root, `</xs:schema>`, target.extra+`</xs:schema>`, 1)
						schema, err := parseReferenceChoicePublic(t, root, profile.policy)
						if bounds.name == "omitted" {
							if err != nil {
								t.Fatalf("omitted particle: %v", err)
							}
							sequence, ok := repeatedGroupDefinition(t, schema).Particle().(SequenceParticle)
							if !ok || len(sequence.Particles()) != 1 || sequence.Particles()[0].Loc() != namedGroupChoiceLoc(t, root, later[:strings.Index(later, `>`)+1]) {
								t.Fatalf("omitted projection = %v", sequence)
							}
							return
						}
						if !target.matches {
							assertZeroSchema(t, schema)
							assertRepeatedGroupTypeConsistencyDiagnostic(t, root, err, profile.factVersion, localFirst, target.localType)
							return
						}
						if bounds.name == "optional" {
							assertZeroSchema(t, schema)
							assertRepeatedGroupMatchingTypeUPA(t, root, err, profile.factVersion, localFirst, target.localType)
							return
						}
						if err != nil {
							t.Fatal(err)
						}
						sequence, ok := repeatedGroupDefinition(t, schema).Particle().(SequenceParticle)
						if !ok || len(sequence.Particles()) != 2 {
							t.Fatalf("matching type sequence = %v", sequence)
						}
						assertRepeatedGroupMatchingTypeFacts(t, schema, sequence, root, localFirst, target.localType)
					})
				}
			}
		}
	}
}

func repeatedGroupTypeLocs(t *testing.T, root string, localFirst bool, localType string) (Loc, Loc) {
	t.Helper()
	localMarker := `<xs:element name="a" type="` + localType + `"`
	localLoc := namedGroupChoiceLoc(t, root, localMarker)
	refLoc := namedGroupChoiceLoc(t, root, `ref="g:a"`)
	if localFirst {
		return localLoc, refLoc
	}
	return refLoc, localLoc
}

func assertRepeatedGroupTypeConsistencyDiagnostic(t *testing.T, root string, err error, version XSDVersion, localFirst bool, localType string) {
	t.Helper()
	first, later := repeatedGroupTypeLocs(t, root, localFirst, localType)
	diagnostic := requireDiagnostic(t, err)
	if diagnostic.Class() != FailureInvalid || diagnostic.Code() != diagnosticSchemaGroupElementConsistencyCode || diagnostic.Loc() != later || !reflect.DeepEqual(diagnostic.Related(), []Loc{first}) || diagnostic.SpecRef() != schemaGroupElementConsistencySpecRef(version) || !errors.Is(err, errSchemaGroupElementConsistency) {
		t.Fatalf("effective type diagnostic = %s related %v cause %v", diagnostic, diagnostic.Related(), err)
	}
}

func assertRepeatedGroupMatchingTypeUPA(t *testing.T, root string, err error, version XSDVersion, localFirst bool, localType string) {
	t.Helper()
	first, later := repeatedGroupTypeLocs(t, root, localFirst, localType)
	diagnostic := requireDiagnostic(t, err)
	if diagnostic.Class() != FailureInvalid || diagnostic.Code() != diagnosticSchemaGroupReferenceChoiceUPACode || diagnostic.Loc() != later || !reflect.DeepEqual(diagnostic.Related(), []Loc{first}) || diagnostic.SpecRef() != schemaGroupNonAmbiguousSpecRef(version) || !errors.Is(err, errSchemaGroupReferenceChoiceUPA) {
		t.Fatalf("matching type UPA = %s related %v cause %v", diagnostic, diagnostic.Related(), err)
	}
}

func assertRepeatedGroupMatchingTypeFacts(t *testing.T, schema Schema, sequence SequenceParticle, root string, localFirst bool, localType string) {
	t.Helper()
	first, later := repeatedGroupTypeLocs(t, root, localFirst, localType)
	firstChoice, firstOK := sequence.Particles()[0].(ChoiceParticle)
	laterChoice, laterOK := sequence.Particles()[1].(ChoiceParticle)
	if !firstOK || !laterOK || firstChoice.Loc() == laterChoice.Loc() || len(firstChoice.Alternatives()) != 1 || len(laterChoice.Alternatives()) != 1 {
		t.Fatalf("matching choices = %v", sequence.Particles())
	}
	var local ElementParticle
	var ref ElementReferenceParticle
	var localOK, refOK bool
	if localFirst {
		local, localOK = firstChoice.Alternatives()[0].(ElementParticle)
		ref, refOK = laterChoice.Alternatives()[0].(ElementReferenceParticle)
	}
	if !localFirst {
		ref, refOK = firstChoice.Alternatives()[0].(ElementReferenceParticle)
		local, localOK = laterChoice.Alternatives()[0].(ElementParticle)
	}
	wantType := mustTestQName(t, testXSDNamespace, "integer")
	if localType == "g:Count" {
		wantType = mustTestQName(t, "urn:siblings", "Count")
	}
	if !localOK || !refOK || local.Name() != mustTestQName(t, "urn:siblings", "a") || local.DeclaredType() != wantType || ref.Ref() != local.Name() || ref.TargetID().IsZero() || local.Occurrences().String() != "1/1" || ref.Occurrences().String() != "1/1" || local.Loc() != namedGroupChoiceLoc(t, root, `<xs:element name="a" type="`+localType+`"`) || ref.RefLoc() != namedGroupChoiceLoc(t, root, `ref="g:a"`) || first.IsZero() || later.IsZero() {
		t.Fatalf("matching facts local=%v ref=%v", local, ref)
	}
	if len(schema.FindKind(ComponentKindElementDeclaration, mustTestQName(t, "urn:siblings", "a"))) != 1 {
		t.Fatal("global target not retained")
	}
}

func TestRepeatedNamedGroupDistinctAnonymousTypeIdentity(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		t.Run(profile.name, func(t *testing.T) {
			anonymous := `<xs:element name="a"><xs:simpleType><xs:restriction base="xs:boolean"/></xs:simpleType></xs:element>`
			root := repeatedGroupSource(profile.version, `<xs:sequence><xs:choice>`+anonymous+`</xs:choice><xs:choice><xs:element ref="g:a"/></xs:choice></xs:sequence>`)
			root = strings.Replace(root, `<xs:element name="a" type="xs:integer"/><xs:element name="b"`, anonymous+`<xs:element name="b"`, 1)
			schema, err := parseReferenceChoicePublic(t, root, profile.policy)
			assertZeroSchema(t, schema)
			diagnostic := requireDiagnostic(t, err)
			first := allParticleTestTokenLoc(t, "root.xsd", root, anonymous, 1)
			later := namedGroupChoiceLoc(t, root, `ref="g:a"`)
			if diagnostic.Class() != FailureInvalid || diagnostic.Code() != diagnosticSchemaGroupElementConsistencyCode || diagnostic.Loc() != later || !reflect.DeepEqual(diagnostic.Related(), []Loc{first}) || diagnostic.SpecRef() != schemaGroupElementConsistencySpecRef(profile.factVersion) || !errors.Is(err, errSchemaGroupElementConsistency) {
				t.Fatalf("distinct anonymous definitions = %s related %v cause %v", diagnostic, diagnostic.Related(), err)
			}
		})
	}
}

func TestRepeatedNamedGroupEffectiveTypeGraphVisibility(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, edge := range []struct {
			name, rootNamespace, childNamespace, directive string
		}{
			{"include", "urn:siblings", ` targetNamespace="urn:siblings"`, `<xs:include schemaLocation="child.xsd"/>`},
			{"import", "urn:root", ` targetNamespace="urn:siblings"`, `<xs:import namespace="urn:siblings" schemaLocation="child.xsd"/>`},
			{"chameleon", "urn:siblings", "", `<xs:include schemaLocation="child.xsd"/>`},
		} {
			t.Run(profile.name+"/"+edge.name, func(t *testing.T) {
				rootText := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="` + edge.rootNamespace + `" version="` + profile.version + `">` + edge.directive + `</xs:schema>`
				child := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:siblings"` + edge.childNamespace + ` elementFormDefault="qualified" version="` + profile.version + `"><xs:group name="Outer"><xs:sequence><xs:choice><xs:element name="a" type="xs:integer"/></xs:choice><xs:choice><xs:element ref="g:a"/></xs:choice></xs:sequence></xs:group><xs:element name="a"><xs:simpleType><xs:restriction base="xs:boolean"/></xs:simpleType></xs:element></xs:schema>`
				root, err := NewResolvedSource(context.Background(), "root.xsd", &discoveryReader{data: []byte(rootText)})
				if err != nil {
					t.Fatal(err)
				}
				schema, err := ParseSchemaWithPolicy(root, &discoveryResolver{fixtures: map[string]discoveryFixture{"child.xsd": {id: "child.xsd", contents: child}}}, profile.policy)
				assertZeroSchema(t, schema)
				diagnostic := requireDiagnostic(t, err)
				first := allParticleTestTokenLoc(t, "child.xsd", child, `<xs:element name="a" type="xs:integer"`, 1)
				later := allParticleTestTokenLoc(t, "child.xsd", child, `ref="g:a"`, 1)
				if diagnostic.Class() != FailureInvalid || diagnostic.Code() != diagnosticSchemaGroupElementConsistencyCode || diagnostic.Loc() != later || !reflect.DeepEqual(diagnostic.Related(), []Loc{first}) || diagnostic.SpecRef() != schemaGroupElementConsistencySpecRef(profile.factVersion) || !errors.Is(err, errSchemaGroupElementConsistency) {
					t.Fatalf("graph effective type = %s related %v cause %v", diagnostic, diagnostic.Related(), err)
				}
			})
		}
	}
}

func TestRepeatedNamedGroupTypelessSubstitutionPriorGate(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		t.Run(profile.name, func(t *testing.T) {
			model := `<xs:sequence><xs:choice><xs:element name="a" type="xs:integer"/></xs:choice><xs:choice><xs:element ref="g:a"/></xs:choice></xs:sequence>`
			root := repeatedGroupSource(profile.version, model)
			root = strings.Replace(root, `<xs:element name="a" type="xs:integer"/><xs:element name="b"`, `<xs:element name="a" substitutionGroup="g:b"/><xs:element name="b"`, 1)
			schema, err := parseReferenceChoicePublic(t, root, profile.policy)
			assertZeroSchema(t, schema)
			diagnostic := requireDiagnostic(t, err)
			if diagnostic.Class() != FailureUnsupported || diagnostic.Code() != UnsupportedSchemaSyntaxCode || diagnostic.Feature() != FeatureSchemaSyntax || diagnostic.Loc() != namedGroupChoiceLoc(t, root, `substitutionGroup="g:b"`) || len(diagnostic.Related()) != 0 || diagnostic.SpecRef() != schemaSyntaxSpecRefForVersion(profile.factVersion) || !errors.Is(err, ErrUnsupported) {
				t.Fatalf("typeless substitution prior gate = %s related %v cause %v", diagnostic, diagnostic.Related(), err)
			}
		})
	}
}

func TestRepeatedNamedGroupOpaqueDoesNotHideIndependentUPA(t *testing.T) { //nolint:gocognit // Opaque projection stays unsupported unless later known positions independently compete.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct {
			name, model, opaque, first, later string
			invalid                           bool
		}{
			{"choice opaque before", `<xs:choice><xs:sequence><xs:group ref="g:Target"/></xs:sequence><xs:sequence><xs:element ref="g:a"/></xs:sequence><xs:sequence><xs:element ref="g:a"/></xs:sequence></xs:choice>`, `ref="g:Target"`, `ref="g:a"`, `ref="g:a"`, true},
			{"choice opaque between", `<xs:choice><xs:sequence><xs:element ref="g:a"/></xs:sequence><xs:sequence><xs:group ref="g:Target"/></xs:sequence><xs:sequence><xs:element ref="g:a"/></xs:sequence></xs:choice>`, `ref="g:Target"`, `ref="g:a"`, `ref="g:a"`, true},
			{"choice opaque control", `<xs:choice><xs:sequence><xs:group ref="g:Target"/></xs:sequence><xs:sequence><xs:element ref="g:a"/></xs:sequence><xs:sequence><xs:element ref="g:b"/></xs:sequence></xs:choice>`, `ref="g:Target"`, "", "", false},
			{"sequence opaque before", `<xs:sequence><xs:choice><xs:group ref="g:Target"/></xs:choice><xs:choice minOccurs="0"><xs:element ref="g:a"/></xs:choice><xs:choice><xs:element ref="g:a"/></xs:choice></xs:sequence>`, `ref="g:Target"`, `ref="g:a"`, `ref="g:a"`, true},
			{"sequence nullable opaque between", `<xs:sequence><xs:choice minOccurs="0"><xs:element ref="g:a"/></xs:choice><xs:choice minOccurs="0"><xs:group ref="g:Target"/></xs:choice><xs:choice><xs:element ref="g:a"/></xs:choice></xs:sequence>`, `ref="g:Target"`, `ref="g:a"`, `ref="g:a"`, true},
			{"sequence required opaque between", `<xs:sequence><xs:choice minOccurs="0"><xs:element ref="g:a"/></xs:choice><xs:choice><xs:group ref="g:Target"/></xs:choice><xs:choice><xs:element ref="g:a"/></xs:choice></xs:sequence>`, `ref="g:Target"`, "", "", false},
			{"sequence opaque control", `<xs:sequence><xs:choice><xs:group ref="g:Target"/></xs:choice><xs:choice><xs:element ref="g:a"/></xs:choice><xs:choice><xs:element ref="g:b"/></xs:choice></xs:sequence>`, `ref="g:Target"`, "", "", false},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := repeatedGroupSource(profile.version, test.model)
				root = strings.Replace(root, `<xs:element name="a"`, `<xs:group name="Target"><xs:sequence><xs:element ref="g:d"/></xs:sequence></xs:group><xs:element name="a"`, 1)
				schema, err := parseReferenceChoicePublic(t, root, profile.policy)
				assertZeroSchema(t, schema)
				if test.invalid {
					assertRepeatedSiblingDiagnostic(t, root, err, profile.factVersion, FailureInvalid, diagnosticSchemaGroupReferenceChoiceUPACode, test.later, 2, test.first, 1, errSchemaGroupReferenceChoiceUPA)
					return
				}
				diagnostic := requireDiagnostic(t, err)
				var wantRelated []Loc
				if test.name == "sequence required opaque between" {
					wantRelated = []Loc{namedGroupChoiceLoc(t, root, `ref="g:a"`)}
				}
				if diagnostic.Class() != FailureUnsupported || diagnostic.Code() != UnsupportedSchemaSyntaxCode || diagnostic.Feature() != FeatureSchemaSyntax || diagnostic.Loc() != namedGroupChoiceLoc(t, root, test.opaque) || !reflect.DeepEqual(diagnostic.Related(), wantRelated) || diagnostic.SpecRef() != schemaGroupNonAmbiguousSpecRef(profile.factVersion) || !errors.Is(err, ErrUnsupported) {
					t.Fatalf("opaque diagnostic = %s related %v cause %v", diagnostic, diagnostic.Related(), err)
				}
			})
		}
	}
}

func TestRepeatedNamedGroupChoicesKeepLocalTypeFacts(t *testing.T) { //nolint:gocognit // Public local type facts and anonymous identity are checked in order.
	for _, profile := range nestedGroupChoiceProfiles {
		model := `<xs:choice><xs:element name="one" type="g:Narrow" minOccurs="2" maxOccurs="3"/></xs:choice><xs:element ref="g:global"/><xs:choice><xs:element name="two"><xs:simpleType><xs:restriction base="xs:boolean"/></xs:simpleType></xs:element></xs:choice>`
		declarations := `<xs:simpleType name="Narrow"><xs:restriction base="xs:integer"><xs:minInclusive value="2"/></xs:restriction></xs:simpleType><xs:element name="global" type="xs:integer"/>`
		root := namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, model, declarations)
		schema, err := parseReferenceChoicePublic(t, root, profile.policy)
		if err != nil {
			t.Fatal(err)
		}
		outer := groupLocalSequence(t, namedSequenceGroup(t, schema, "urn:group-local", "Outer"))
		terms := outer.Particles()
		if len(terms) != 3 {
			t.Fatalf("terms = %d", len(terms))
		}
		first, firstOK := terms[0].(ChoiceParticle)
		last, lastOK := terms[2].(ChoiceParticle)
		if !firstOK || !lastOK || len(first.Alternatives()) != 1 || len(last.Alternatives()) != 1 {
			t.Fatalf("nested local choices = %T/%T", terms[0], terms[2])
		}
		one := groupLocalElement(t, first.Alternatives()[0], mustTestQName(t, "urn:group-local", "one"), "2/3", namedGroupChoiceLoc(t, root, `<xs:element name="one"`))
		oneRef, oneOK := one.TypeReference()
		oneID, hasOneID := one.TypeID()
		if !oneOK || !oneRef.IsNamed() || !hasOneID || oneID != componentIDForName(t, schema, mustTestQName(t, "urn:group-local", "Narrow")) || oneRef.Loc() != namedGroupChoiceLoc(t, root, `type="g:Narrow"`) {
			t.Fatalf("first local type = %v", oneRef)
		}
		two := groupLocalElement(t, last.Alternatives()[0], mustTestQName(t, "urn:group-local", "two"), "1/1", namedGroupChoiceLoc(t, root, `<xs:element name="two"`))
		twoRef, twoOK := two.TypeReference()
		anonymousID, hasAnonymousID := twoRef.AnonymousID()
		if !twoOK || !twoRef.IsAnonymous() || !hasAnonymousID || anonymousID.IsZero() || twoRef.Loc() != namedGroupChoiceLoc(t, root, `<xs:simpleType>`) {
			t.Fatalf("second local anonymous type = %v", twoRef)
		}
		if _, ok := terms[1].(ElementReferenceParticle); !ok {
			t.Fatalf("intervening term = %T", terms[1])
		}
	}
}

func TestRepeatedNamedGroupSiblingDependencyBeforeOmission(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []struct{ name, outer, inner string }{
			{"sequence choices", "sequence", "choice"},
			{"choice sequences", "choice", "sequence"},
		} {
			t.Run(profile.name+"/"+shape.name, func(t *testing.T) {
				model := `<xs:` + shape.outer + `><xs:` + shape.inner + `><xs:element ref="g:a"/></xs:` + shape.inner + `><xs:` + shape.inner + ` minOccurs="0" maxOccurs="0"><xs:element ref="g:missing"/></xs:` + shape.inner + `></xs:` + shape.outer + `>`
				root := repeatedGroupSource(profile.version, model)
				schema, err := parseReferenceChoicePublic(t, root, profile.policy)
				assertZeroSchema(t, schema)
				diagnostic := requireDiagnostic(t, err)
				if diagnostic.Class() != FailureInvalid || diagnostic.Code() != diagnosticSchemaElementReferenceUnresolvedCode || diagnostic.Loc() != namedGroupChoiceLoc(t, root, `ref="g:missing"`) || len(diagnostic.Related()) != 0 || diagnostic.SpecRef() != schemaElementReferenceSpecRef(profile.factVersion) || !errors.Is(err, errSchemaElementReferenceUnresolved) {
					t.Fatalf("omitted sibling dependency = %s related %v cause %v", diagnostic, diagnostic.Related(), err)
				}
			})
		}
	}
}

func TestRepeatedNamedGroupTopOccurrenceForbidden(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, outer := range []string{"sequence", "choice"} {
			t.Run(profile.name+"/"+outer, func(t *testing.T) {
				root := repeatedGroupSource(profile.version, `<xs:`+outer+` minOccurs="1"><xs:element ref="g:a"/></xs:`+outer+`>`)
				schema, err := parseReferenceChoicePublic(t, root, profile.policy)
				assertZeroSchema(t, schema)
				diagnostic := requireDiagnostic(t, err)
				if diagnostic.Class() != FailureInvalid || diagnostic.Code() != invalidSchemaCompositionCode || diagnostic.Loc() != namedGroupChoiceLoc(t, root, `minOccurs="1"`) || len(diagnostic.Related()) != 0 || errors.Is(err, ErrUnsupported) || diagnostic.SpecRef() != schemaGroupParticleSpecRef(profile.factVersion) {
					t.Fatalf("top occurrence diagnostic = %s, related %v", diagnostic, diagnostic.Related())
				}
			})
		}
	}
}
