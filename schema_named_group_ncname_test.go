package goxsd9

import (
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func groupNCNameRoot(version, terms, declarations string) string {
	return namedGroupLocalRoot(version, ` elementFormDefault="qualified"`, terms, declarations)
}

func groupNCNameTerm(shape, leaf string) string {
	if shape == "nested choice" {
		return `<xs:choice minOccurs="2" maxOccurs="3">` + leaf + `</xs:choice>`
	}
	return leaf
}

func groupNCNameLeaf(t *testing.T, schema Schema, root, shape, name, occurrence string) ElementParticle {
	t.Helper()
	terms := groupLocalSequence(t, namedSequenceGroup(t, schema, "urn:group-local", "Outer")).Particles()
	if len(terms) != 1 {
		t.Fatalf("terms = %v", terms)
	}
	term := terms[0]
	if shape == "nested choice" {
		choice, ok := term.(ChoiceParticle)
		if !ok || len(choice.Alternatives()) != 1 || choice.Occurrences().String() != "2/3" || choice.Loc() != namedGroupChoiceLoc(t, root, `<xs:choice`) {
			t.Fatalf("nested choice = %T/%v", term, term)
		}
		term = choice.Alternatives()[0]
	}
	return groupLocalElement(t, term, mustTestQName(t, "urn:group-local", name), occurrence, namedGroupChoiceLoc(t, root, `<xs:element name="`+name+`"`))
}

//nolint:gocognit // Exercise identity, authored facets, occurrence copies, and deterministic public walks together.
func TestNamedGroupNCNameLocalPublicFacts(t *testing.T) {
	declarations := `<xs:simpleType name="Child"><xs:restriction base="g:Parent"><xs:enumeration value=" _alpha "/><xs:enumeration value="beta"/></xs:restriction></xs:simpleType><xs:simpleType name="Parent"><xs:restriction base="xs:NCName"><xs:enumeration value="beta"/><xs:enumeration value="_alpha"/></xs:restriction></xs:simpleType>`
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			for _, kind := range []string{"builtin", "named"} {
				t.Run(profile.name+"/"+shape+"/"+kind, func(t *testing.T) {
					lexical := "xs:NCName"
					if kind == "named" {
						lexical = "g:Child"
					}
					leaf := `<xs:element name="kept" type="` + lexical + `" minOccurs="2" maxOccurs="18446744073709551616"/>`
					root := groupNCNameRoot(profile.version, groupNCNameTerm(shape, leaf), declarations)
					var first []Component
					for repeat := 0; repeat < 2; repeat++ {
						schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
						if err != nil {
							t.Fatal(err)
						}
						if repeat == 0 {
							first = schema.Components()
						}
						if !reflect.DeepEqual(first, schema.Components()) {
							t.Fatal("repeated parse changed ordered components")
						}
						walked := make([]ComponentID, 0, len(first))
						if err := schema.Walk(func(c Component) error { walked = append(walked, c.ID()); return nil }); err != nil {
							t.Fatal(err)
						}
						for index, c := range first {
							if c.ID() != walked[index] {
								t.Fatal("walk order changed")
							}
						}
						member := groupNCNameLeaf(t, schema, root, shape, "kept", "2/18446744073709551616")
						reference, hasReference := member.TypeReference()
						if !hasReference || reference.Name() != member.DeclaredType() || reference.Loc() != namedGroupChoiceLoc(t, root, `type="`+lexical+`"`) || reference.Variety() != SimpleTypeVarietyAtomicRestriction {
							t.Fatalf("type reference = %#v/%t", reference, hasReference)
						}
						white, ok := reference.StringWhiteSpaceFacet()
						if !ok || white.Value() != "collapse" || !white.Fixed() || !white.Loc().IsZero() {
							t.Fatalf("NCName whiteSpace = %#v/%t", white, ok)
						}
						if kind == "builtin" {
							id, hasID := member.TypeID()
							if !reference.IsBuiltin() || hasID || !id.IsZero() || reference.StringEnumerationFacets().HasEnumeration() || reference.StringEnumerationFacets().Version() != profile.factVersion {
								t.Fatalf("built-in NCName facts = %#v", reference)
							}
						}
						if kind == "named" {
							id, hasID := member.TypeID()
							refID, hasRefID := reference.ComponentID()
							if !reference.IsNamed() || !hasID || !hasRefID || id != refID || id != componentIDForName(t, schema, mustTestQName(t, "urn:group-local", "Child")) || reference.VarietyLoc() != namedGroupChoiceLoc(t, root, `<xs:restriction base="g:Parent"`) {
								t.Fatalf("named NCName facts = %#v/%v", reference, id)
							}
							values := []string{" _alpha ", "beta"}
							locations := []Loc{namedGroupChoiceLoc(t, root, `value=" _alpha "`), namedGroupChoiceLoc(t, root, `value="beta"`)}
							assertStringEnumerationFacts(t, reference.StringEnumerationFacets(), profile.factVersion, values, locations)
							copies := reference.StringEnumerationFacets()
							copiedValues := copies.Values()
							copiedValues[0] = "changed"
							copiedLocations := copies.Locations()
							copiedLocations[0] = Loc{}
							copiedDeclarations := copies.Declarations()
							copiedDeclarations[0] = StringEnumerationFacet{}
							assertStringEnumerationFacts(t, reference.StringEnumerationFacets(), profile.factVersion, values, locations)
						}
						maximum, finite := member.Occurrences().Maximum().Finite()
						if !finite {
							t.Fatal("finite occurrence lost")
						}
						maximum.value.SetInt64(0)
						if member.Occurrences().String() != "2/18446744073709551616" {
							t.Fatal("occurrence copy mutated group")
						}
					}
				})
			}
		}
	}
}

//nolint:gocognit // Both intended shapes must resolve first and then omit a valid 0/0 term.
func TestNamedGroupNCNameZeroOmissionAndInvalidPrecedence(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			t.Run(profile.name+"/"+shape+"/valid zero", func(t *testing.T) {
				leaf := `<xs:element name="gone" type="g:Child" minOccurs="0" maxOccurs="0"/>`
				root := groupNCNameRoot(profile.version, groupNCNameTerm(shape, leaf), `<xs:simpleType name="Child"><xs:restriction base="xs:NCName"><xs:enumeration value="alpha"/></xs:restriction></xs:simpleType>`)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				terms := groupLocalSequence(t, namedSequenceGroup(t, schema, "urn:group-local", "Outer")).Particles()
				if shape == "direct" && len(terms) != 0 {
					t.Fatalf("omitted direct term = %v", terms)
				}
				if shape == "nested choice" {
					choice, ok := terms[0].(ChoiceParticle)
					if !ok || len(choice.Alternatives()) != 0 {
						t.Fatalf("omitted nested term = %v", terms)
					}
				}
			})
			for _, test := range []struct {
				name, declarations, marker, related, code, spec string
				cause                                           error
			}{
				{"invalid lexical", `<xs:simpleType name="Child"><xs:restriction base="xs:NCName"><xs:enumeration value="bad:name"/></xs:restriction></xs:simpleType>`, `value="bad:name"`, `base="xs:NCName"`, InvalidEnumerationRestrictionCode, enumerationSpecRef(profile.factVersion, enumerationRestrictionRule), errSchemaNCNameValueViolation},
				{"non-narrowing", `<xs:simpleType name="Child"><xs:restriction base="g:Parent"><xs:enumeration value="beta"/></xs:restriction></xs:simpleType><xs:simpleType name="Parent"><xs:restriction base="xs:NCName"><xs:enumeration value="alpha"/></xs:restriction></xs:simpleType>`, `value="beta"`, `value="alpha"`, InvalidEnumerationRestrictionCode, enumerationSpecRef(profile.factVersion, enumerationRestrictionRule), errInvalidEnumerationRestriction},
				{"missing", "", `type="g:Child"`, "", diagnosticSchemaElementTypeUnresolvedCode, schemaElementTypeSpecRef(profile.factVersion), errSchemaElementTypeUnresolved},
				{"wrong kind", `<xs:element name="Child" type="xs:string"/>`, `type="g:Child"`, `<xs:element name="Child"`, diagnosticSchemaElementTypeWrongKindCode, schemaElementTypeSpecRef(profile.factVersion), errSchemaElementTypeWrongKind},
				{"cycle", `<xs:simpleType name="Child"><xs:restriction base="g:Parent"/></xs:simpleType><xs:simpleType name="Parent"><xs:restriction base="g:Child"/></xs:simpleType>`, `base="g:Parent"`, `base="g:Child"`, diagnosticSchemaSimpleTypeCycleCode, schemaSimpleTypeSpecRef(profile.factVersion), errSchemaSimpleTypeBaseCycle},
			} {
				t.Run(profile.name+"/"+shape+"/"+test.name, func(t *testing.T) {
					leaf := `<xs:element name="gone" type="g:Child" minOccurs="0" maxOccurs="0"/>`
					root := groupNCNameRoot(profile.version, groupNCNameTerm(shape, leaf), test.declarations)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					var related []Loc
					if test.related != "" {
						related = []Loc{namedGroupChoiceLoc(t, root, test.related)}
					}
					assertNCNameDiagnostic(t, schema, err, FailureInvalid, test.code, namedGroupChoiceLoc(t, root, test.marker), related, test.spec, test.cause)
				})
			}
		}
	}
}

func TestNamedGroupNCNameExclusions(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			for _, test := range []struct{ name, leaf, declarations, marker string }{
				{"inline", `<xs:element name="x"><xs:simpleType><xs:restriction base="xs:NCName"><xs:enumeration value="alpha"/></xs:restriction></xs:simpleType></xs:element>`, "", `<xs:simpleType>`},
				{"list", `<xs:element name="x" type="g:List"/>`, `<xs:simpleType name="List"><xs:list itemType="xs:NCName"/></xs:simpleType>`, `type="g:List"`},
				{"union", `<xs:element name="x" type="g:Union"/>`, `<xs:simpleType name="Union"><xs:union memberTypes="xs:NCName xs:string"/></xs:simpleType>`, `type="g:Union"`},
				{"ID", `<xs:element name="x" type="xs:ID"/>`, "", `type="xs:ID"`},
				{"QName", `<xs:element name="x" type="xs:QName"/>`, "", `type="xs:QName"`},
			} {
				t.Run(profile.name+"/"+shape+"/"+test.name, func(t *testing.T) {
					root := groupNCNameRoot(profile.version, groupNCNameTerm(shape, test.leaf), test.declarations)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertNCNameDiagnostic(t, schema, err, FailureUnsupported, UnsupportedSchemaSyntaxCode, namedGroupChoiceLoc(t, root, test.marker), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), ErrUnsupported)
				})
			}
		}
	}
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct{ name, body, marker string }{
			{"choice-side", `<xs:group name="Outer"><xs:choice><xs:element name="x" type="xs:NCName"/></xs:choice></xs:group>`, `<xs:element name="x"`},
			{"direct all", `<xs:complexType name="Box"><xs:all><xs:element name="x" type="xs:NCName"/></xs:all></xs:complexType>`, `type="xs:NCName"`},
			{"direct sequence", `<xs:complexType name="Box"><xs:sequence><xs:element name="x" type="xs:NCName"/></xs:sequence></xs:complexType>`, `type="xs:NCName"`},
			{"direct choice", `<xs:complexType name="Box"><xs:choice><xs:element name="x" type="xs:NCName"/></xs:choice></xs:complexType>`, `type="xs:NCName"`},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:group-local" targetNamespace="urn:group-local" version="` + profile.version + `">` + test.body + `</xs:schema>`
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNCNameDiagnostic(t, schema, err, FailureUnsupported, UnsupportedSchemaSyntaxCode, namedGroupChoiceLoc(t, root, test.marker), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), ErrUnsupported)
			})
		}
	}
}

//nolint:gocognit // Parse, validation, and generation have separate public boundaries.
func TestNamedGroupNCNameConsumers(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			for _, kind := range []string{"builtin", "named"} {
				t.Run(profile.name+"/"+shape+"/"+kind, func(t *testing.T) {
					lexical := "xs:NCName"
					declarations := `<xs:complexType name="Owner"><xs:group ref="g:Outer"/></xs:complexType><xs:element name="root" type="g:Owner"/>`
					if kind == "named" {
						lexical = "g:Names"
						declarations += `<xs:simpleType name="Names"><xs:restriction base="xs:NCName"><xs:enumeration value="alpha"/></xs:restriction></xs:simpleType>`
					}
					leaf := `<xs:element name="x" type="` + lexical + `"/>`
					root := groupNCNameRoot(profile.version, groupNCNameTerm(shape, leaf), declarations)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					if err != nil {
						t.Fatal(err)
					}
					want := namedGroupChoiceLoc(t, root, `ref="g:Outer"`)
					rootLoc := namedGroupChoiceLoc(t, root, `<xs:element name="root"`)
					ownerLoc := namedGroupChoiceLoc(t, root, `<xs:complexType name="Owner"`)
					groupUseLoc := namedGroupChoiceLoc(t, root, `<xs:group ref="g:Outer"`)
					groupDefinitionLoc := namedGroupChoiceLoc(t, root, `<xs:group name="Outer"`)
					validationSpec := instanceValidationXSD11SpecRef
					generationSpec := codegenDirectSequenceXSD11ParticlesSpecRef
					if profile.factVersion == XSDVersion10 {
						validationSpec = instanceValidationXSD10SpecRef
						generationSpec = codegenDirectSequenceXSD10ParticlesSpecRef
					}
					validationErr := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<root xmlns="urn:group-local"><x>alpha</x></root>`)))
					validation := requireDiagnostic(t, validationErr)
					if validation.Class() != FailureUnsupported || validation.Code() != UnsupportedInstanceValidationCode || validation.Loc() != want || validation.SpecRef() != validationSpec || !reflect.DeepEqual(validation.Related(), []Loc{rootLoc, ownerLoc, groupUseLoc}) || !errors.Is(validationErr, errInstanceModelGroupReference) {
						t.Fatalf("validation = %s / %v", validation, validationErr)
					}
					output, generationErr := GenerateGo(schema, "generated")
					generation := requireDiagnostic(t, generationErr)
					if output != nil || generation.Class() != FailureUnsupported || generation.Code() != diagnosticCodegenUnsupported || generation.Loc() != want || generation.SpecRef() != generationSpec || !reflect.DeepEqual(generation.Related(), []Loc{ownerLoc, groupUseLoc, want, groupDefinitionLoc}) || !errors.Is(generationErr, errCodegenDirectModelGroupReference) {
						t.Fatalf("generation = %q / %s / %v", output, generation, generationErr)
					}
				})
			}
		}
	}
}

//nolint:gocognit // One graph checks forward, included, adopted, and imported effective type provenance in lexical order.
func TestNamedGroupNCNameGraphProvenance(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		t.Run(profile.name, func(t *testing.T) {
			terms := `<xs:element name="forward" type="g:Child"/><xs:choice><xs:element name="included" type="g:Included"/><xs:element name="adopted" type="g:Adopted"/></xs:choice><xs:element name="foreign" type="o:Foreign"/>`
			declarations := `<xs:simpleType name="Child"><xs:restriction base="g:Parent"><xs:enumeration value=" one "/></xs:restriction></xs:simpleType><xs:simpleType name="Parent"><xs:restriction base="xs:NCName"><xs:enumeration value="one"/><xs:enumeration value="two"/></xs:restriction></xs:simpleType>`
			root := strings.Replace(groupNCNameRoot(profile.version, terms, declarations), `xmlns:g="urn:group-local"`, `xmlns:g="urn:group-local" xmlns:o="urn:other"`, 1)
			root = strings.Replace(root, `<xs:group name="Outer"`, `<xs:include schemaLocation="part.xsd"/><xs:include schemaLocation="part.xsd"/><xs:include schemaLocation="chameleon.xsd"/><xs:import namespace="urn:other" schemaLocation="other.xsd"/><xs:group name="Outer"`, 1)
			part := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:group-local" version="` + profile.version + `"><xs:simpleType name="Included"><xs:restriction base="xs:NCName"><xs:enumeration value="inc"/></xs:restriction></xs:simpleType></xs:schema>`
			chameleon := `<xs:schema xmlns:xs="` + testXSDNamespace + `" version="` + profile.version + `"><xs:simpleType name="Adopted"><xs:restriction base="xs:NCName"><xs:enumeration value="adopt"/></xs:restriction></xs:simpleType></xs:schema>`
			other := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:other" version="` + profile.version + `"><xs:simpleType name="Foreign"><xs:restriction base="xs:NCName"><xs:enumeration value="remote"/></xs:restriction></xs:simpleType></xs:schema>`
			fixtures := map[string]discoveryFixture{"part.xsd": {id: "part.xsd", contents: part}, "chameleon.xsd": {id: "chameleon.xsd", contents: chameleon}, "other.xsd": {id: "other.xsd", contents: other}}
			schema, err := discoverTestSchemaWithPolicy(t, root, fixtures, profile.policy)
			if err != nil {
				t.Fatal(err)
			}
			if len(schema.Documents()) != 4 {
				t.Fatalf("discovery documents = %v", schema.Documents())
			}
			particles := groupLocalSequence(t, namedSequenceGroup(t, schema, "urn:group-local", "Outer")).Particles()
			if len(particles) != 3 {
				t.Fatalf("ordered terms = %v", particles)
			}
			choice, ok := particles[1].(ChoiceParticle)
			if !ok || len(choice.Alternatives()) != 2 {
				t.Fatalf("choice = %T/%v", particles[1], particles[1])
			}
			members := []Particle{particles[0], choice.Alternatives()[0], choice.Alternatives()[1], particles[2]}
			for index, expected := range []struct {
				name, lexical, namespace, source, document, value string
			}{
				{"forward", "g:Child", "urn:group-local", "root.xsd", root, " one "},
				{"included", "g:Included", "urn:group-local", "part.xsd", part, "inc"},
				{"adopted", "g:Adopted", "urn:group-local", "chameleon.xsd", chameleon, "adopt"},
				{"foreign", "o:Foreign", "urn:other", "other.xsd", other, "remote"},
			} {
				member, ok := members[index].(ElementParticle)
				if !ok || member.Name() != mustTestQName(t, "urn:group-local", expected.name) {
					t.Fatalf("member %d = %T/%v", index, members[index], members[index])
				}
				reference, hasReference := member.TypeReference()
				id, hasID := member.TypeID()
				if !hasReference || !hasID || !reference.IsNamed() || id.Source() != SourceID(expected.source) || reference.Loc() != namedGroupChoiceLoc(t, root, `type="`+expected.lexical+`"`) {
					t.Fatalf("member %d reference = %#v/%v", index, reference, id)
				}
				typeName := strings.TrimPrefix(strings.TrimPrefix(expected.lexical, "g:"), "o:")
				if reference.Name() != mustTestQName(t, expected.namespace, typeName) {
					t.Fatalf("member %d QName = %s", index, reference.Name())
				}
				if reference.VarietyLoc() != allParticleTestTokenLoc(t, SourceID(expected.source), expected.document, `<xs:restriction`, 1) {
					t.Fatalf("member %d variety Loc = %s", index, reference.VarietyLoc())
				}
				assertStringEnumerationFacts(t, reference.StringEnumerationFacets(), profile.factVersion, []string{expected.value}, []Loc{allParticleTestTokenLoc(t, SourceID(expected.source), expected.document, `value="`+expected.value+`"`, 1)})
			}
		})
	}
}

func TestNamedGroupNCNameAlternateExits(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			for _, test := range []struct {
				name, declarations, marker, related, code, spec string
				class                                           FailureClass
				cause                                           error
			}{
				{"invalid derived enumeration", `<xs:simpleType name="Child"><xs:restriction base="xs:NCName"><xs:enumeration value="bad:name"/></xs:restriction></xs:simpleType>`, `value="bad:name"`, `base="xs:NCName"`, InvalidEnumerationRestrictionCode, enumerationSpecRef(profile.factVersion, enumerationRestrictionRule), FailureInvalid, errSchemaNCNameValueViolation},
				{"non-narrowing inherited enumeration", `<xs:simpleType name="Child"><xs:restriction base="g:Parent"><xs:enumeration value="beta"/></xs:restriction></xs:simpleType><xs:simpleType name="Parent"><xs:restriction base="xs:NCName"><xs:enumeration value="alpha"/></xs:restriction></xs:simpleType>`, `value="beta"`, `value="alpha"`, InvalidEnumerationRestrictionCode, enumerationSpecRef(profile.factVersion, enumerationRestrictionRule), FailureInvalid, errInvalidEnumerationRestriction},
				{"final base", `<xs:simpleType name="Parent" final="restriction"><xs:restriction base="xs:NCName"/></xs:simpleType><xs:simpleType name="Child"><xs:restriction base="g:Parent"/></xs:simpleType>`, `base="g:Parent"`, `final="restriction"`, diagnosticSchemaSimpleTypeBaseCode, schemaSimpleTypeRestrictionSpecRef(profile.factVersion), FailureInvalid, errSchemaSimpleTypeInvalidDerivation},
				{"unsupported pattern", `<xs:simpleType name="Child"><xs:restriction base="xs:NCName"><xs:pattern value=".*"/></xs:restriction></xs:simpleType>`, `<xs:pattern`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.factVersion, "decimal"), FailureUnsupported, ErrUnsupported},
				{"unsupported whiteSpace", `<xs:simpleType name="Child"><xs:restriction base="xs:NCName"><xs:whiteSpace value="collapse"/></xs:restriction></xs:simpleType>`, `<xs:whiteSpace`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.factVersion, "decimal"), FailureUnsupported, ErrUnsupported},
				{"unsupported length", `<xs:simpleType name="Child"><xs:restriction base="xs:NCName"><xs:length value="2"/></xs:restriction></xs:simpleType>`, `<xs:length`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.factVersion, "decimal"), FailureUnsupported, ErrUnsupported},
			} {
				t.Run(profile.name+"/"+shape+"/"+test.name, func(t *testing.T) {
					root := groupNCNameRoot(profile.version, groupNCNameTerm(shape, `<xs:element name="x" type="g:Child"/>`), test.declarations)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					var related []Loc
					if test.related != "" {
						related = []Loc{namedGroupChoiceLoc(t, root, test.related)}
					}
					assertNCNameDiagnostic(t, schema, err, test.class, test.code, namedGroupChoiceLoc(t, root, test.marker), related, test.spec, test.cause)
				})
			}
		}
	}
}

//nolint:gocognit // Every unrelated owner keeps its direct and named NCName local gate.
func TestNamedGroupNCNameOtherOwnersStayExcluded(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, owner := range []struct{ name, open, close, marker string }{
			{"group choice", `<xs:group name="Outer"><xs:choice>`, `</xs:choice></xs:group>`, `<xs:element name="x"`},
			{"complex choice", `<xs:complexType name="Box"><xs:choice>`, `</xs:choice></xs:complexType>`, `type="`},
			{"complex sequence", `<xs:complexType name="Box"><xs:sequence>`, `</xs:sequence></xs:complexType>`, `type="`},
			{"complex all", `<xs:complexType name="Box"><xs:all>`, `</xs:all></xs:complexType>`, `type="`},
		} {
			for _, kind := range []string{"builtin", "named"} {
				t.Run(profile.name+"/"+owner.name+"/"+kind, func(t *testing.T) {
					lexical := "xs:NCName"
					declaration := ""
					if kind == "named" {
						lexical = "g:Names"
						declaration = `<xs:simpleType name="Names"><xs:restriction base="xs:NCName"><xs:enumeration value="alpha"/></xs:restriction></xs:simpleType>`
					}
					root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:group-local" targetNamespace="urn:group-local" version="` + profile.version + `">` + owner.open + `<xs:element name="x" type="` + lexical + `"/>` + owner.close + declaration + `</xs:schema>`
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					marker := owner.marker
					if marker == `type="` {
						marker += lexical + `"`
					}
					assertNCNameDiagnostic(t, schema, err, FailureUnsupported, UnsupportedSchemaSyntaxCode, namedGroupChoiceLoc(t, root, marker), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), ErrUnsupported)
				})
			}
		}
	}
}

//nolint:gocognit // Existing global-ref semantics are independent of newly admitted local declarations.
func TestNamedGroupNCNameGlobalRefsKeepTheirBoundary(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, kind := range []string{"builtin", "named", "inline"} {
			t.Run(profile.name+"/"+kind, func(t *testing.T) {
				lexical := "xs:NCName"
				declarations := `<xs:complexType name="Owner"><xs:group ref="g:Outer"/></xs:complexType><xs:element name="root" type="g:Owner"/>`
				if kind == "named" {
					lexical = "g:Names"
					declarations += `<xs:simpleType name="Names"><xs:restriction base="xs:NCName"><xs:enumeration value="alpha"/></xs:restriction></xs:simpleType>`
				}
				target := `<xs:element name="target" type="` + lexical + `"/>`
				if kind == "inline" {
					target = `<xs:element name="target"><xs:simpleType><xs:restriction base="xs:NCName"><xs:enumeration value="alpha"/></xs:restriction></xs:simpleType></xs:element>`
				}
				declarations += target
				root := groupNCNameRoot(profile.version, `<xs:element ref="g:target" minOccurs="2" maxOccurs="3"/>`, declarations)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				terms := groupLocalSequence(t, namedSequenceGroup(t, schema, "urn:group-local", "Outer")).Particles()
				if len(terms) != 1 {
					t.Fatalf("group terms = %v", terms)
				}
				targetName := mustTestQName(t, "urn:group-local", "target")
				targets := schema.FindKind(ComponentKindElementDeclaration, targetName)
				if len(targets) != 1 {
					t.Fatalf("global target = %v", targets)
				}
				reference, ok := terms[0].(ElementReferenceParticle)
				if !ok || reference.Ref() != targetName || reference.RefLoc() != namedGroupChoiceLoc(t, root, `ref="g:target"`) || reference.Occurrences().String() != "2/3" || reference.TargetID() != targets[0].ID() {
					t.Fatalf("global reference = %T/%v", terms[0], terms[0])
				}
				wantConsumerLoc := namedGroupChoiceLoc(t, root, `ref="g:Outer"`)
				validationErr := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<root xmlns="urn:group-local"><target>alpha</target></root>`)))
				validation := requireDiagnostic(t, validationErr)
				if validation.Class() != FailureUnsupported || validation.Code() != UnsupportedInstanceValidationCode || validation.Loc() != wantConsumerLoc || !errors.Is(validationErr, errInstanceModelGroupReference) {
					t.Fatalf("ref validation = %s / %v", validation, validationErr)
				}
				output, generationErr := GenerateGo(schema, "generated")
				generation := requireDiagnostic(t, generationErr)
				if output != nil || generation.Class() != FailureUnsupported || generation.Code() != diagnosticCodegenUnsupported || generation.Loc() != wantConsumerLoc || !errors.Is(generationErr, errCodegenDirectModelGroupReference) {
					t.Fatalf("ref generation = %q / %s / %v", output, generation, generationErr)
				}
			})
		}
	}
}

func TestNamedGroupNCNameStandaloneCannotSelectInstanceRoot(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		root := groupNCNameRoot(profile.version, `<xs:element name="local" type="xs:NCName"/>`, `<xs:element name="root" type="xs:string"/>`)
		schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
		if err != nil {
			t.Fatal(err)
		}
		if err := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<root xmlns="urn:group-local">ok</root>`))); err != nil {
			t.Fatalf("unrelated supported root: %v", err)
		}
	}
}

func TestNamedGroupNCNameGraphAlternateExits(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		t.Run(profile.name+"/resolver failure", func(t *testing.T) {
			root := groupNCNameRoot(profile.version, `<xs:element name="v" type="xs:NCName"/>`, "")
			root = strings.Replace(root, `<xs:group name="Outer"`, `<xs:include schemaLocation="missing.xsd"/><xs:group name="Outer"`, 1)
			source, err := NewResolvedSource(context.Background(), "root.xsd", io.NopCloser(strings.NewReader(root)))
			if err != nil {
				t.Fatal(err)
			}
			cause := errors.New("named-group NCName dependency unavailable")
			schema, err := ParseSchemaWithPolicy(source, &discoveryResolver{failures: map[string]error{"missing.xsd": cause}}, profile.policy)
			assertNCNameDiagnostic(t, schema, err, FailureResolution, SourceResolveCode, namedGroupChoiceLoc(t, root, `<xs:include`), nil, "", cause)
		})
		t.Run(profile.name+"/invisible", func(t *testing.T) {
			root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:h="urn:hidden" targetNamespace="urn:group-local" version="` + profile.version + `"><xs:import namespace="urn:bridge" schemaLocation="bridge.xsd"/><xs:group name="Outer"><xs:sequence><xs:element name="v" type="h:Hidden" minOccurs="0" maxOccurs="0"/></xs:sequence></xs:group></xs:schema>`
			hidden := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:hidden" version="` + profile.version + `"><xs:simpleType name="Hidden"><xs:restriction base="xs:NCName"><xs:enumeration value="alpha"/></xs:restriction></xs:simpleType></xs:schema>`
			bridge := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:bridge" version="` + profile.version + `"><xs:import namespace="urn:hidden" schemaLocation="hidden.xsd"/></xs:schema>`
			fixtures := map[string]discoveryFixture{"bridge.xsd": {id: "bridge.xsd", contents: bridge}, "hidden.xsd": {id: "hidden.xsd", contents: hidden}}
			schema, err := discoverTestSchemaWithPolicy(t, root, fixtures, profile.policy)
			assertNCNameDiagnostic(t, schema, err, FailureInvalid, diagnosticSchemaElementTypeUnresolvedCode, namedGroupChoiceLoc(t, root, `type="h:Hidden"`), []Loc{allParticleTestTokenLoc(t, "hidden.xsd", hidden, `<xs:simpleType name="Hidden"`, 1)}, schemaElementTypeSpecRef(profile.factVersion), errSchemaElementTypeUnresolved)
		})
		t.Run(profile.name+"/duplicate before ambiguous use", func(t *testing.T) {
			declaration := `<xs:simpleType name="Child"><xs:restriction base="xs:NCName"/></xs:simpleType>`
			root := groupNCNameRoot(profile.version, `<xs:element name="v" type="g:Child" minOccurs="0" maxOccurs="0"/>`, declaration+declaration)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNCNameDiagnostic(t, schema, err, FailureInvalid, diagnosticSchemaGlobalDuplicateCode, namedGroupLastLoc(t, root, `<xs:simpleType name="Child"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:simpleType name="Child"`)}, schemaGlobalDuplicateSpecRef(profile.factVersion), errSchemaGlobalDeclarationDuplicate)
		})
		t.Run(profile.name+"/group cycle", func(t *testing.T) {
			root := groupNCNameRoot(profile.version, `<xs:element name="v" type="xs:NCName"/><xs:group ref="g:Other"/>`, `<xs:group name="Other"><xs:sequence><xs:group ref="g:Outer"/></xs:sequence></xs:group>`)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			spec := "xsd11-structures#mg-props-correct"
			if profile.factVersion == XSDVersion10 {
				spec = "xsd10-structures#mg-props-correct"
			}
			assertNCNameDiagnostic(t, schema, err, FailureInvalid, diagnosticSchemaModelGroupReferenceCycleCode, namedGroupChoiceLoc(t, root, `ref="g:Outer"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:group name="Outer"`), namedGroupChoiceLoc(t, root, `<xs:group name="Other"`), namedGroupChoiceLoc(t, root, `ref="g:Other"`)}, spec, errSchemaModelGroupReferenceCycle)
		})
	}
}
