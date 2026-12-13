package goxsd9

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func namedGroupLanguageTerm(typeName string, nested bool) string {
	term := `<xs:element name="local" type="` + typeName + `" minOccurs="2" maxOccurs="18446744073709551616"/>`
	if nested {
		return `<xs:choice minOccurs="3" maxOccurs="5">` + term + `</xs:choice>`
	}
	return term
}

func namedGroupLanguageMember(t *testing.T, schema Schema, root string, nested bool) ElementParticle {
	t.Helper()
	sequence := groupLocalSequence(t, namedSequenceGroup(t, schema, "urn:group-local", "Outer"))
	if len(sequence.Particles()) != 1 {
		t.Fatalf("group terms = %d, want one", len(sequence.Particles()))
	}
	term := sequence.Particles()[0]
	if nested {
		choice, ok := term.(ChoiceParticle)
		if !ok || choice.Loc() != namedGroupChoiceLoc(t, root, `<xs:choice`) || choice.Occurrences().String() != "3/5" || len(choice.Alternatives()) != 1 {
			t.Fatalf("nested choice = %T %#v", term, term)
		}
		term = choice.Alternatives()[0]
	}
	return groupLocalElement(t, term, mustTestQName(t, "urn:group-local", "local"), "2/18446744073709551616", namedGroupChoiceLoc(t, root, `<xs:element name="local"`))
}

//nolint:gocognit // The public matrix checks built-in and named references through the same two group paths.
func TestNamedGroupLanguageAnyURIPublicFacts(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, kind := range []string{"language", "anyURI"} {
			for _, nested := range []bool{false, true} {
				for _, named := range []bool{false, true} {
					name := profile.name + "/" + kind
					if named {
						name += "/named"
					}
					if nested {
						name += "/nested"
					}
					t.Run(name, func(t *testing.T) {
						typeName := "xs:" + kind
						declarations := `<xs:element name="root" type="xs:integer"/>`
						if named {
							typeName = "g:Alias"
							declarations += `<xs:simpleType name="Alias"><xs:restriction base="g:Base"/></xs:simpleType><xs:simpleType name="Base"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`
						}
						root := namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, namedGroupLanguageTerm(typeName, nested), declarations)
						var first []Component
						for repeat := 0; repeat < 2; repeat++ {
							schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
							if err != nil {
								t.Fatal(err)
							}
							if schema.LanguagePolicy() != profile.policy {
								t.Fatalf("policy = %s", schema.LanguagePolicy())
							}
							if repeat == 0 {
								first = schema.Components()
								continue
							}
							if !reflect.DeepEqual(first, schema.Components()) {
								t.Fatal("repeated parse changed components")
							}
							member := namedGroupLanguageMember(t, schema, root, nested)
							ref, ok := member.TypeReference()
							if !ok || member.DeclaredType() != mustTestQName(t, testXSDNamespace, kind) && !named || ref.Loc() != namedGroupChoiceLoc(t, root, `type="`+typeName+`"`) || ref.Variety() != SimpleTypeVarietyAtomicRestriction {
								t.Fatalf("type facts = %#v / %#v", member, ref)
							}
							if named {
								want := componentIDForName(t, schema, mustTestQName(t, "urn:group-local", "Alias"))
								id, hasID := member.TypeID()
								refID, hasRefID := ref.ComponentID()
								if !ref.IsNamed() || !hasID || !hasRefID || id != want || refID != want || member.DeclaredType() != ref.Name() || ref.VarietyLoc() != namedGroupChoiceLoc(t, root, `<xs:restriction base="g:Base"`) {
									t.Fatalf("named identity/provenance = %#v %v/%v", ref, id, refID)
								}
							}
							if !named {
								_, hasID := member.TypeID()
								if !ref.IsBuiltin() || hasID || ref.Name() != mustTestQName(t, testXSDNamespace, kind) {
									t.Fatalf("builtin identity = %#v", ref)
								}
							}
							if _, has := ref.StringWhiteSpaceFacet(); has {
								t.Fatal("language/anyURI projected unsupported string facet")
							}
							sequence := groupLocalSequence(t, namedSequenceGroup(t, schema, "urn:group-local", "Outer"))
							terms := sequence.Particles()
							terms[0] = nil
							maximum, finite := member.Occurrences().Maximum().Finite()
							if !finite {
								t.Fatal("authored finite maximum became unbounded")
							}
							maximum.value.SetInt64(0)
							if sequence.Particles()[0] == nil || namedGroupLanguageMember(t, schema, root, nested).Occurrences().String() != "2/18446744073709551616" {
								t.Fatal("public copy changed group")
							}
							walked := make([]ComponentID, 0)
							if err := schema.Walk(func(component Component) error { walked = append(walked, component.ID()); return nil }); err != nil {
								t.Fatal(err)
							}
							for i, component := range schema.Components() {
								if walked[i] != component.ID() {
									t.Fatalf("walk order %d changed", i)
								}
							}
						}
					})
				}
			}
		}
	}
}

//nolint:gocognit // Every excluded local shape is checked at its public diagnostic boundary.
func TestNamedGroupLanguageAnyURIExclusions(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, kind := range []string{"language", "anyURI"} {
			for _, nested := range []bool{false, true} {
				shape := "direct"
				if nested {
					shape = "nested"
				}
				for _, test := range []struct{ name, term, declarations, marker, code string }{
					{"inline atomic", `<xs:element name="v"><xs:simpleType><xs:restriction base="xs:` + kind + `"/></xs:simpleType></xs:element>`, "", `<xs:simpleType>`, UnsupportedSchemaSyntaxCode},
					{"named list", `<xs:element name="v" type="g:Alias"/>`, `<xs:simpleType name="Alias"><xs:list itemType="xs:` + kind + `"/></xs:simpleType>`, `type="g:Alias"`, UnsupportedSchemaSyntaxCode},
					{"named union", `<xs:element name="v" type="g:Alias"/>`, `<xs:simpleType name="Alias"><xs:union memberTypes="xs:` + kind + ` xs:string"/></xs:simpleType>`, `type="g:Alias"`, UnsupportedSchemaSyntaxCode},
					{"nontrivial facet", `<xs:element name="v" type="g:Alias"/>`, `<xs:simpleType name="Alias"><xs:restriction base="xs:` + kind + `"><xs:pattern value=".*"/></xs:restriction></xs:simpleType>`, `<xs:pattern`, UnsupportedDatatypeFacetCode},
				} {
					t.Run(profile.name+"/"+kind+"/"+shape+"/"+test.name, func(t *testing.T) {
						term := test.term
						if nested {
							term = `<xs:choice>` + term + `</xs:choice>`
						}
						root := namedGroupLocalRoot(profile.version, "", term, test.declarations)
						schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
						spec := schemaSyntaxSpecRefForVersion(profile.factVersion)
						if test.code == UnsupportedDatatypeFacetCode {
							spec = tokenDiagnosticSpecRef(profile.factVersion, "decimal")
						}
						assertNamedGroupLocalFailure(t, schema, err, test.code, FailureUnsupported, namedGroupChoiceLoc(t, root, test.marker), nil, spec, nil)
					})
				}
			}
			for _, test := range []struct{ name, body, marker string }{
				{"choice side", `<xs:group name="Outer"><xs:choice><xs:element name="v" type="xs:` + kind + `"/></xs:choice></xs:group>`, `<xs:element name="v"`},
				{"choice nested sequence", `<xs:group name="Outer"><xs:choice><xs:sequence><xs:element name="v" type="xs:` + kind + `"/></xs:sequence></xs:choice></xs:group>`, `<xs:element name="v"`},
				{"all group", `<xs:group name="Outer"><xs:all><xs:element name="v" type="xs:` + kind + `"/></xs:all></xs:group>`, `<xs:all>`},
			} {
				t.Run(profile.name+"/"+kind+"/"+test.name, func(t *testing.T) {
					root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:group-local" version="` + profile.version + `">` + test.body + `</xs:schema>`
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, namedGroupChoiceLoc(t, root, test.marker), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
				})
			}
		}
	}
}

//nolint:gocognit // Both consumers are checked for each newly queryable group shape.
func TestNamedGroupLanguageAnyURIConsumers(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, kind := range []string{"language", "anyURI"} {
			for _, nested := range []bool{false, true} {
				for _, named := range []bool{false, true} {
					typeName := "xs:" + kind
					declarations := `<xs:complexType name="Owner"><xs:group ref="g:Outer"/></xs:complexType><xs:element name="root" type="g:Owner"/>`
					if named {
						typeName = "g:Alias"
						declarations = `<xs:simpleType name="Alias"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>` + declarations
					}
					root := namedGroupLocalRoot(profile.version, "", namedGroupLanguageTerm(typeName, nested), declarations)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					if err != nil {
						t.Fatal(err)
					}
					want := namedGroupChoiceLoc(t, root, `ref="g:Outer"`)
					validationErr := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<root xmlns="urn:group-local"/>`)))
					validation := requireDiagnostic(t, validationErr)
					generated, generationErr := GenerateGo(schema, "generated")
					generation := requireDiagnostic(t, generationErr)
					if generated != nil || validation.Code() != UnsupportedInstanceValidationCode || validation.Class() != FailureUnsupported || validation.Loc() != want || validation.SpecRef() != instanceValidationSpecRef(profile.factVersion) || !errors.Is(validationErr, ErrUnsupported) || !errors.Is(validationErr, errInstanceModelGroupReference) || generation.Code() != diagnosticCodegenUnsupported || generation.Class() != FailureUnsupported || generation.Loc() != want || !errors.Is(generationErr, ErrUnsupported) || !errors.Is(generationErr, errCodegenDirectModelGroupReference) {
						t.Fatalf("consumer diagnostics = %s / %s", validation, generation)
					}
				}
			}
		}
	}
}

//nolint:gocognit // Four graph routes exercise the same type identity and location contract.
func TestNamedGroupLanguageAnyURITypeGraphs(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, kind := range []string{"language", "anyURI"} {
			for _, nested := range []bool{false, true} {
				for _, graph := range []string{"forward", "include", "import", "chameleon"} {
					t.Run(profile.name+"/"+kind+"/"+graph, func(t *testing.T) {
						typeName := "g:Alias"
						ownerSource, typeSource, namespace := SourceID("root.xsd"), SourceID("root.xsd"), "urn:group-local"
						term := namedGroupLanguageTerm(typeName, nested)
						declaration := `<xs:simpleType name="Alias"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`
						root := namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, term, declaration)
						ownerDocument, typeDocument := root, root
						var fixtures map[string]discoveryFixture
						switch graph {
						case "include":
							root = namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, term, "")
							root = strings.Replace(root, "\n  <xs:group", "\n  <xs:include schemaLocation=\"child.xsd\"/><xs:group", 1)
							ownerDocument = root
							typeSource = "child.xsd"
							typeDocument = `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:group-local" version="` + profile.version + `">` + declaration + `</xs:schema>`
							fixtures = map[string]discoveryFixture{"child.xsd": {id: "child.xsd", contents: typeDocument}}
						case "import":
							typeName = "o:Alias"
							namespace = "urn:other"
							term = namedGroupLanguageTerm(typeName, nested)
							root = namedGroupLocalRoot(profile.version, ` xmlns:o="urn:other" elementFormDefault="qualified"`, term, "")
							root = strings.Replace(root, "\n  <xs:group", "\n  <xs:import namespace=\"urn:other\" schemaLocation=\"other.xsd\"/><xs:group", 1)
							ownerDocument = root
							typeSource = "other.xsd"
							typeDocument = `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:other" version="` + profile.version + `">` + declaration + `</xs:schema>`
							fixtures = map[string]discoveryFixture{"other.xsd": {id: "other.xsd", contents: typeDocument}}
						case "chameleon":
							typeName = "Alias"
							term = namedGroupLanguageTerm(typeName, nested)
							ownerSource = "child.xsd"
							root = `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:group-local" version="` + profile.version + `"><xs:include schemaLocation="child.xsd"/>` + declaration + `</xs:schema>`
							ownerDocument = `<xs:schema xmlns:xs="` + testXSDNamespace + `" elementFormDefault="qualified" version="` + profile.version + `"><xs:group name="Outer"><xs:sequence>` + term + `</xs:sequence></xs:group></xs:schema>`
							typeDocument = root
							fixtures = map[string]discoveryFixture{"child.xsd": {id: "child.xsd", contents: ownerDocument}}
						}
						schema, err := discoverTestSchemaWithPolicy(t, root, fixtures, profile.policy)
						if err != nil {
							t.Fatal(err)
						}
						group := namedSequenceGroup(t, schema, "urn:group-local", "Outer")
						if group.ID().Source() != ownerSource {
							t.Fatalf("group source = %s", group.ID().Source())
						}
						sequence := groupLocalSequence(t, group)
						particle := sequence.Particles()[0]
						if nested {
							choice, ok := particle.(ChoiceParticle)
							if !ok || len(choice.Alternatives()) != 1 {
								t.Fatalf("nested graph = %T", particle)
							}
							particle = choice.Alternatives()[0]
						}
						member, ok := particle.(ElementParticle)
						if !ok {
							t.Fatalf("member = %T", particle)
						}
						ref, hasRef := member.TypeReference()
						id, hasID := member.TypeID()
						wantID := componentIDForName(t, schema, mustTestQName(t, namespace, "Alias"))
						wantTypeLoc := allParticleTestTokenLoc(t, ownerSource, ownerDocument, `type="`+typeName+`"`, 1)
						wantBaseLoc := allParticleTestTokenLoc(t, typeSource, typeDocument, `<xs:restriction base="xs:`+kind+`"`, 1)
						if !hasRef || !hasID || !ref.IsNamed() || id != wantID || ref.Name() != mustTestQName(t, namespace, "Alias") || ref.Loc() != wantTypeLoc || ref.VarietyLoc() != wantBaseLoc || member.Loc() != allParticleTestTokenLoc(t, ownerSource, ownerDocument, `<xs:element name="local"`, 1) || member.Occurrences().String() != "2/18446744073709551616" {
							t.Fatalf("graph facts = %#v / %#v / %v", member, ref, id)
						}
					})
				}
			}
		}
	}
}

//nolint:gocognit // Alternate exits share the newly admitted group boundary under all policies.
func TestNamedGroupLanguageAnyURIAlternateExits(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, kind := range []string{"language", "anyURI"} {
			for _, nested := range []bool{false, true} {
				for _, test := range []struct {
					name, leaf, declarations, primary, related, code, spec string
					class                                                  FailureClass
					cause                                                  error
				}{
					{"missing", `<xs:element name="v" type="g:Missing" minOccurs="0" maxOccurs="0"/>`, "", `type="g:Missing"`, "", diagnosticSchemaElementTypeUnresolvedCode, schemaElementTypeSpecRef(profile.factVersion), FailureInvalid, errSchemaElementTypeUnresolved},
					{"wrong kind", `<xs:element name="v" type="g:Wrong"/>`, `<xs:element name="Wrong" type="xs:` + kind + `"/>`, `type="g:Wrong"`, `<xs:element name="Wrong"`, diagnosticSchemaElementTypeWrongKindCode, schemaElementTypeSpecRef(profile.factVersion), FailureInvalid, errSchemaElementTypeWrongKind},
					{"malformed maximum", `<xs:element name="v" type="xs:` + kind + `" maxOccurs="many"/>`, "", `maxOccurs="many"`, "", invalidSchemaCompositionCode, schemaParticleOccurrenceDatatypeSpecRef(profile.factVersion), FailureInvalid, nil},
					{"reversed range", `<xs:element name="v" type="xs:` + kind + `" minOccurs="2" maxOccurs="1"/>`, "", `<xs:element name="v"`, `minOccurs="2"`, invalidSchemaCompositionCode, schemaParticleCorrectSpecRef(profile.factVersion), FailureInvalid, errParticleOccurrenceMinimumExceedsMaximum},
					{"final", `<xs:element name="v" type="g:Child"/>`, `<xs:simpleType name="Child"><xs:restriction base="g:Parent"/></xs:simpleType><xs:simpleType name="Parent" final="restriction"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`, `base="g:Parent"`, `final="restriction"`, diagnosticSchemaSimpleTypeBaseCode, schemaSimpleTypeRestrictionSpecRef(profile.factVersion), FailureInvalid, errSchemaSimpleTypeInvalidDerivation},
					{"cycle", `<xs:element name="v" type="g:One" minOccurs="0" maxOccurs="0"/>`, `<xs:simpleType name="One"><xs:restriction base="g:Two"/></xs:simpleType><xs:simpleType name="Two"><xs:restriction base="g:One"/></xs:simpleType>`, `base="g:Two"`, `base="g:One"`, diagnosticSchemaSimpleTypeCycleCode, schemaSimpleTypeSpecRef(profile.factVersion), FailureInvalid, errSchemaSimpleTypeBaseCycle},
				} {
					t.Run(profile.name+"/"+kind+"/"+test.name, func(t *testing.T) {
						leaf := test.leaf
						if nested {
							leaf = `<xs:choice>` + leaf + `</xs:choice>`
						}
						root := namedGroupLocalRoot(profile.version, "", leaf, test.declarations)
						schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
						var related []Loc
						if test.related != "" {
							related = []Loc{namedGroupChoiceLoc(t, root, test.related)}
							if test.name == "reversed range" {
								related = append(related, namedGroupChoiceLoc(t, root, `maxOccurs="1"`))
							}
						}
						assertNamedGroupLocalFailure(t, schema, err, test.code, test.class, namedGroupChoiceLoc(t, root, test.primary), related, test.spec, test.cause)
					})
				}
			}
		}
	}
}

//nolint:gocognit // Zero omission and reference identity are checked across every admitted type and shape.
func TestNamedGroupLanguageAnyURIZeroAndReference(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, kind := range []string{"language", "anyURI"} {
			for _, nested := range []bool{false, true} {
				for _, named := range []bool{false, true} {
					typeName := "xs:" + kind
					declaration := `<xs:element name="global" type="xs:` + kind + `"/>`
					if named {
						typeName = "g:Alias"
						declaration += `<xs:simpleType name="Alias"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`
					}
					leaf := `<xs:element name="gone" type="` + typeName + `" minOccurs="0" maxOccurs="0"/>`
					if nested {
						leaf = `<xs:choice>` + leaf + `</xs:choice>`
					}
					root := namedGroupLocalRoot(profile.version, "", leaf+`<xs:element ref="g:global" minOccurs="0" maxOccurs="2"/>`, declaration)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					if err != nil {
						t.Fatal(err)
					}
					sequence := groupLocalSequence(t, namedSequenceGroup(t, schema, "urn:group-local", "Outer"))
					if !nested && len(sequence.Particles()) != 1 {
						t.Fatalf("zero local retained: %v", sequence.Particles())
					}
					if nested {
						choice, ok := sequence.Particles()[0].(ChoiceParticle)
						if !ok || len(choice.Alternatives()) != 0 {
							t.Fatalf("nested zero choice = %T %#v", sequence.Particles()[0], sequence.Particles()[0])
						}
					}
					last := sequence.Particles()[len(sequence.Particles())-1]
					ref, ok := last.(ElementReferenceParticle)
					if !ok || ref.Ref() != mustTestQName(t, "urn:group-local", "global") || ref.RefLoc() != namedGroupChoiceLoc(t, root, `ref="g:global"`) || ref.Occurrences().String() != "0/2" {
						t.Fatalf("global ref = %T %#v", last, last)
					}
				}
			}
		}
	}
}

func TestNamedGroupLanguageAnyURIUnrelatedOwners(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, kind := range []string{"language", "anyURI"} {
			for _, named := range []bool{false, true} {
				typeName := "xs:" + kind
				declaration := ""
				if named {
					typeName = "g:Alias"
					declaration = `<xs:simpleType name="Alias"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`
				}
				for _, owner := range []struct{ name, body, marker string }{
					{"direct choice", `<xs:complexType name="Owner"><xs:choice><xs:element name="v" type="` + typeName + `"/></xs:choice></xs:complexType>`, `type="` + typeName + `"`},
					{"direct sequence", `<xs:complexType name="Owner"><xs:sequence><xs:element name="v" type="` + typeName + `"/></xs:sequence></xs:complexType>`, `type="` + typeName + `"`},
					{"inline complex owner", `<xs:element name="root"><xs:complexType><xs:sequence><xs:element name="v" type="` + typeName + `"/></xs:sequence></xs:complexType></xs:element>`, `type="` + typeName + `"`},
				} {
					root := namedGroupLocalRoot(profile.version, "", "", declaration+owner.body)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, namedGroupChoiceLoc(t, root, owner.marker), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
				}
			}
		}
	}
}

func TestNamedGroupLanguageAnyURIInvisibleAndDuplicateTypes(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, kind := range []string{"language", "anyURI"} {
			for _, nested := range []bool{false, true} {
				leaf := `<xs:element name="v" type="h:Hidden" minOccurs="0" maxOccurs="0"/>`
				if nested {
					leaf = `<xs:choice>` + leaf + `</xs:choice>`
				}
				root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:h="urn:hidden" targetNamespace="urn:group-local" version="` + profile.version + `"><xs:import namespace="urn:bridge" schemaLocation="bridge.xsd"/><xs:group name="Outer"><xs:sequence>` + leaf + `</xs:sequence></xs:group></xs:schema>`
				hidden := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:hidden" version="` + profile.version + `"><xs:simpleType name="Hidden"><xs:restriction base="xs:` + kind + `"/></xs:simpleType></xs:schema>`
				fixtures := map[string]discoveryFixture{
					"bridge.xsd": {id: "bridge.xsd", contents: `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:bridge" version="` + profile.version + `"><xs:import namespace="urn:hidden" schemaLocation="hidden.xsd"/></xs:schema>`},
					"hidden.xsd": {id: "hidden.xsd", contents: hidden},
				}
				schema, err := discoverTestSchemaWithPolicy(t, root, fixtures, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaElementTypeUnresolvedCode, FailureInvalid, namedGroupChoiceLoc(t, root, `type="h:Hidden"`), []Loc{allParticleTestTokenLoc(t, "hidden.xsd", hidden, `<xs:simpleType name="Hidden"`, 1)}, schemaElementTypeSpecRef(profile.factVersion), errSchemaElementTypeUnresolved)

				duplicate := namedGroupLocalRoot(profile.version, "", `<xs:element name="v" type="g:Alias"/>`, `<xs:simpleType name="Alias"><xs:restriction base="xs:`+kind+`"/></xs:simpleType><xs:simpleType name="Alias"><xs:restriction base="xs:`+kind+`"/></xs:simpleType>`)
				schema, err = discoverTestSchemaWithPolicy(t, duplicate, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaGlobalDuplicateCode, FailureInvalid, namedGroupLastLoc(t, duplicate, `<xs:simpleType name="Alias"`), []Loc{namedGroupChoiceLoc(t, duplicate, `<xs:simpleType name="Alias"`)}, schemaGlobalDuplicateSpecRef(profile.factVersion), errSchemaGlobalDeclarationDuplicate)
			}
		}
	}
}

func TestNamedGroupLanguageAnyURIStandaloneHasNoInstanceSelector(t *testing.T) {
	root := namedGroupLocalRoot("1.1", "", namedGroupLanguageTerm("xs:language", false), "")
	schema, err := discoverTestSchemaWithPolicy(t, root, nil, Strict11)
	if err != nil {
		t.Fatal(err)
	}
	for _, component := range schema.Components() {
		if component.Kind() == ComponentKindElementDeclaration {
			t.Fatal("standalone group unexpectedly exposes a global instance element")
		}
	}
	control := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:group-local" version="1.1"><xs:element name="root" type="xs:int"/></xs:schema>`
	supported, err := discoverTestSchemaWithPolicy(t, control, nil, Strict11)
	if err != nil {
		t.Fatal(err)
	}
	validationErr := ValidateInstance(supported, "instance.xml", io.NopCloser(strings.NewReader(`<root xmlns="urn:group-local">2</root>`)))
	if validationErr != nil {
		t.Fatalf("supported-root validation: %v", validationErr)
	}
	generated, err := GenerateGo(supported, "generated")
	if err != nil || len(generated) == 0 {
		t.Fatalf("supported-root generation: %v (%d bytes)", err, len(generated))
	}
}
