package goxsd9

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func groupInlineAtomic(name, base, facets, occurrence string) string {
	return `<xs:element name="` + name + `"` + occurrence + `><xs:simpleType><xs:restriction base="` + base + `">` + facets + `</xs:restriction></xs:simpleType></xs:element>`
}

//nolint:gocognit,funlen // All four public anonymous families share the same lexical group boundary.
func TestNamedGroupInlineAtomicFacts(t *testing.T) {
	families := []struct{ name, base, facets, occurrence, wantRange string }{
		{"flag", "xs:boolean", "", ` minOccurs="0" maxOccurs="unbounded"`, "0/unbounded"},
		{"count", "g:Base", `<xs:totalDigits value="1"/>`, ` minOccurs="2" maxOccurs="18446744073709551616"`, "2/18446744073709551616"},
		{"debt", "xs:negativeInteger", `<xs:totalDigits value="2"/>`, "", "1/1"},
		{"price", "xs:decimal", `<xs:totalDigits value="4"/><xs:fractionDigits value="2"/>`, ` minOccurs="3" maxOccurs="5"`, "3/5"},
	}
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			t.Run(profile.name+"/"+shape, func(t *testing.T) {
				terms := make([]string, 0, len(families)+1)
				for _, family := range families {
					terms = append(terms, groupInlineAtomic(family.name, family.base, family.facets, family.occurrence))
				}
				terms = append(terms, groupInlineAtomic("gone", "xs:integer", "", ` minOccurs="0" maxOccurs="0"`))
				content := strings.Join(terms, "")
				if shape == "nested choice" {
					content = `<xs:choice minOccurs="2" maxOccurs="7">` + content + `</xs:choice>`
				}
				declarations := `<xs:simpleType name="Base"><xs:restriction base="xs:integer"><xs:totalDigits value="2"/><xs:minInclusive value="0"/><xs:enumeration value="3"/></xs:restriction></xs:simpleType>`
				root := namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, content, declarations)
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
						t.Fatal("repeated parse changed ordered public components")
					}
					group := namedSequenceGroup(t, schema, "urn:group-local", "Outer")
					particles := groupLocalSequence(t, group).Particles()
					if shape == "nested choice" {
						choice, ok := particles[0].(ChoiceParticle)
						if !ok || len(particles) != 1 || choice.Occurrences().String() != "2/7" || choice.Loc() != namedGroupChoiceLoc(t, root, `<xs:choice minOccurs="2"`) {
							t.Fatalf("nested choice = %T %v", particles[0], particles)
						}
						particles = choice.Alternatives()
					}
					if len(particles) != len(families) {
						t.Fatalf("particles = %d, want %d after omission", len(particles), len(families))
					}
					var previous SimpleTypeID
					for index, family := range families {
						member := groupLocalElement(t, particles[index], mustTestQName(t, "urn:group-local", family.name), family.wantRange, namedGroupChoiceLoc(t, root, `<xs:element name="`+family.name+`"`))
						if !member.DeclaredType().IsZero() {
							t.Fatalf("%s declared type = %s", family.name, member.DeclaredType())
						}
						if id, ok := member.TypeID(); ok || !id.IsZero() {
							t.Fatalf("%s synthetic component ID = %v/%t", family.name, id, ok)
						}
						reference, ok := member.TypeReference()
						anonymous, hasAnonymous := reference.AnonymousType()
						id, hasID := reference.AnonymousID()
						anonID, hasNodeID := anonymous.NodeID()
						if !ok || !hasAnonymous || !reference.IsAnonymous() || !hasID || id.IsZero() || !hasNodeID || id != anonID || !anonymous.ID().IsZero() || reference.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `<xs:simpleType>`, index+1) {
							t.Fatalf("%s anonymous type/reference = %#v/%v", family.name, reference, anonymous)
						}
						if !previous.IsZero() && (id.Source() != previous.Source() || id.Ordinal() <= previous.Ordinal()) {
							t.Fatalf("anonymous IDs lost lexical source order: %v then %v", previous, id)
						}
						previous = id
						base, hasBase := anonymous.BaseReference()
						wantBase := mustTestQName(t, testXSDNamespace, strings.TrimPrefix(family.base, "xs:"))
						if family.name == "count" {
							wantBase = mustTestQName(t, "urn:group-local", "Base")
						}
						if !hasBase || base.Name() != wantBase || base.Loc() != namedGroupChoiceLoc(t, root, `base="`+family.base+`"`) || anonymous.BaseLoc() != base.Loc() || anonymous.VarietyLoc() != namedGroupChoiceLoc(t, root, `<xs:restriction base="`+family.base+`"`) {
							t.Fatalf("%s base/variety = %#v/%s", family.name, base, anonymous.VarietyLoc())
						}
						if family.name == "count" {
							baseID, hasBaseID := base.ComponentID()
							if !base.IsNamed() || !hasBaseID || baseID != componentIDForName(t, schema, wantBase) || anonymous.IntegerEnumerationFacets().Len() != 1 || anonymous.IntegerEnumerationFacets().Values()[0].Canonical() != "3" || anonymous.IntegerEnumerationFacets().Locations()[0] != namedGroupChoiceLoc(t, root, `<xs:enumeration value="3"`) {
								t.Fatalf("inherited base/enumeration = %#v", anonymous)
							}
							bounds, ok := anonymous.IntegerBounds()
							minimum, hasMinimum := bounds.MinInclusiveFacet()
							if !ok || !hasMinimum || minimum.Value().Canonical() != "0" || minimum.Loc() != namedGroupChoiceLoc(t, root, `value="0"`) {
								t.Fatalf("inherited bound = %v/%t", minimum, hasMinimum)
							}
							bounds.lower.value.value.SetInt64(9)
							freshBounds, _ := anonymous.IntegerBounds()
							freshMinimum, _ := freshBounds.MinInclusiveFacet()
							if freshMinimum.Value().Canonical() != "0" {
								t.Fatal("bound copy changed completed schema")
							}
						}
						if family.name == "debt" {
							bounds, ok := anonymous.IntegerBounds()
							maximum, hasMaximum := bounds.MaxInclusiveFacet()
							if !ok || !hasMaximum || maximum.Value().Canonical() != "-1" {
								t.Fatalf("negativeInteger inherited bound = %v/%t", maximum, hasMaximum)
							}
						}
						if family.name != "flag" {
							loc, hasLoc := anonymous.DigitFacets().TotalDigitsLoc()
							if !hasLoc || loc != namedGroupChoiceLoc(t, root, `value="`+[]string{"", "1", "2", "4"}[index]+`"`) {
								t.Fatalf("%s totalDigits location = %s/%t", family.name, loc, hasLoc)
							}
						}
						if family.name == "price" {
							loc, hasLoc := anonymous.DigitFacets().FractionDigitsLoc()
							if !hasLoc || loc != allParticleTestTokenLoc(t, "root.xsd", root, `value="2"`, 2) {
								t.Fatalf("decimal fractionDigits location = %s/%t", loc, hasLoc)
							}
						}
						if index == 1 {
							value, _ := anonymous.DigitFacets().TotalDigits()
							value.value.SetInt64(9)
							if copied, _ := anonymous.DigitFacets().TotalDigits(); copied.Canonical() != "1" {
								t.Fatal("digit copy changed completed schema")
							}
							enumeration := anonymous.IntegerEnumerationFacets().Values()
							enumeration[0].value.SetInt64(9)
							if anonymous.IntegerEnumerationFacets().Values()[0].Canonical() != "3" {
								t.Fatal("enumeration copy changed completed schema")
							}
						}
					}
					particles[0] = nil
					if groupLocalSequence(t, group).Particles()[0] == nil {
						t.Fatal("particle slice mutation changed completed schema")
					}
					terms := groupLocalSequence(t, group).Particles()
					if shape == "nested choice" {
						choice, ok := terms[0].(ChoiceParticle)
						if !ok {
							t.Fatalf("nested group term = %T", terms[0])
						}
						terms = choice.Alternatives()
					}
					count := terms[1]
					maximum, finite := count.Occurrences().Maximum().Finite()
					if !finite {
						t.Fatal("finite large bound became unbounded")
					}
					maximum.value.SetInt64(0)
					if count.Occurrences().String() != families[1].wantRange {
						t.Fatal("occurrence copy changed completed schema")
					}
					if err := schema.Walk(func(component Component) error {
						if component.ID().IsZero() {
							t.Fatal("anonymous simple type entered component walk")
						}
						return nil
					}); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

func TestNamedGroupInlineAtomicConsumers(t *testing.T) {
	for _, shape := range []string{"direct", "nested choice"} {
		t.Run(shape, func(t *testing.T) {
			term := groupInlineAtomic("value", "xs:integer", "", "")
			if shape == "nested choice" {
				term = `<xs:choice>` + term + `</xs:choice>`
			}
			declarations := `<xs:complexType name="Owner"><xs:group ref="g:Outer"/></xs:complexType><xs:element name="root" type="g:Owner"/><xs:element name="control" type="xs:integer"/>`
			root := namedGroupLocalRoot("1.1", "", term, declarations)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, Strict11)
			if err != nil {
				t.Fatal(err)
			}
			if err := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<control xmlns="urn:group-local">3</control>`))); err != nil {
				t.Fatalf("unrelated supported root: %v", err)
			}
			validationErr := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<root xmlns="urn:group-local"><value>3</value></root>`)))
			validation := requireDiagnostic(t, validationErr)
			output, generationErr := GenerateGo(schema, "generated")
			generation := requireDiagnostic(t, generationErr)
			want := namedGroupChoiceLoc(t, root, `ref="g:Outer"`)
			if validation.Class() != FailureUnsupported || validation.Code() != UnsupportedInstanceValidationCode || validation.Loc() != want || !errors.Is(validationErr, errInstanceModelGroupReference) || generation.Class() != FailureUnsupported || generation.Code() != diagnosticCodegenUnsupported || generation.Loc() != want || !errors.Is(generationErr, errCodegenDirectModelGroupReference) || output != nil {
				t.Fatalf("consumer diagnostics = %s / %s, output %q", validation, generation, output)
			}
		})
	}
}

//nolint:gocognit // Resolved graph bases must retain declaration identity and facet provenance.
func TestNamedGroupInlineAtomicGraphBases(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		t.Run(profile.name, func(t *testing.T) {
			root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:group-local" xmlns:o="urn:other" targetNamespace="urn:group-local" version="` + profile.version + `"><xs:include schemaLocation="included.xsd"/><xs:include schemaLocation="chameleon.xsd"/><xs:import namespace="urn:other" schemaLocation="other.xsd"/><xs:group name="Outer"><xs:sequence>` + groupInlineAtomic("forward", "g:Forward", "", "") + `<xs:choice>` + groupInlineAtomic("included", "g:Included", "", "") + groupInlineAtomic("adopted", "g:Adopted", "", "") + groupInlineAtomic("imported", "o:Imported", "", "") + `</xs:choice></xs:sequence></xs:group><xs:simpleType name="Forward"><xs:restriction base="xs:boolean"/></xs:simpleType></xs:schema>`
			included := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:group-local"><xs:include schemaLocation="root.xsd"/><xs:simpleType name="Included"><xs:restriction base="xs:integer"><xs:totalDigits value="2"/></xs:restriction></xs:simpleType></xs:schema>`
			chameleon := `<xs:schema xmlns:xs="` + testXSDNamespace + `"><xs:simpleType name="Adopted"><xs:restriction base="xs:negativeInteger"/></xs:simpleType></xs:schema>`
			imported := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:other"><xs:simpleType name="Imported"><xs:restriction base="xs:decimal"/></xs:simpleType></xs:schema>`
			fixtures := map[string]discoveryFixture{
				"root.xsd":      {id: "root.xsd", contents: root},
				"included.xsd":  {id: "included.xsd", contents: included},
				"chameleon.xsd": {id: "chameleon.xsd", contents: chameleon},
				"other.xsd":     {id: "other.xsd", contents: imported},
			}
			schema, err := discoverTestSchemaWithPolicy(t, root, fixtures, profile.policy)
			if err != nil {
				t.Fatal(err)
			}
			again, err := discoverTestSchemaWithPolicy(t, root, fixtures, profile.policy)
			if err != nil || !reflect.DeepEqual(schema.Components(), again.Components()) {
				t.Fatalf("graph parse changed public order: %v", err)
			}
			group := namedSequenceGroup(t, schema, "urn:group-local", "Outer")
			sequence := groupLocalSequence(t, group)
			choice, ok := sequence.Particles()[1].(ChoiceParticle)
			if !ok || len(sequence.Particles()) != 2 || len(choice.Alternatives()) != 3 {
				t.Fatalf("group graph shape = %v", sequence.Particles())
			}
			members := append([]Particle{sequence.Particles()[0]}, choice.Alternatives()...)
			for index, want := range []struct{ name, namespace, source, lexical string }{
				{"Forward", "urn:group-local", "root.xsd", "g:Forward"},
				{"Included", "urn:group-local", "included.xsd", "g:Included"},
				{"Adopted", "urn:group-local", "chameleon.xsd", "g:Adopted"},
				{"Imported", "urn:other", "other.xsd", "o:Imported"},
			} {
				member := requireInlineElementParticle(t, members[index])
				reference, anonymous := requireInlineAnonymousReference(t, member)
				base, hasBase := anonymous.BaseReference()
				name := mustTestQName(t, want.namespace, want.name)
				declaration := schema.FindKind(ComponentKindSimpleTypeDefinition, name)
				id, hasID := base.ComponentID()
				if len(declaration) != 1 || !hasBase || !base.IsNamed() || base.Name() != name || base.Loc() != namedGroupChoiceLoc(t, root, `base="`+want.lexical+`"`) || !hasID || id != declaration[0].ID() || id.Source() != SourceID(want.source) || reference.Loc().Source() != "root.xsd" {
					t.Fatalf("%s graph base = %#v / %v", want.name, base, declaration)
				}
				if want.name == "Included" {
					loc, hasLoc := anonymous.DigitFacets().TotalDigitsLoc()
					if !hasLoc || loc != allParticleTestTokenLoc(t, "included.xsd", included, `value="2"`, 1) {
						t.Fatalf("included inherited digit provenance = %s/%t", loc, hasLoc)
					}
				}
			}
		})
	}
}

//nolint:gocognit // Alternate exits share the same inline restriction boundary and omission precedence.
func TestNamedGroupInlineAtomicBoundaryDiagnostics(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			for _, test := range []struct {
				name, base, facets, extra, primary, related, code, spec, occurrence string
				class                                                               FailureClass
				cause                                                               error
			}{
				{"missing", "g:Missing", "", "", `base="g:Missing"`, "", diagnosticSchemaSimpleTypeUnresolvedCode, schemaSimpleTypeSpecRef(profile.factVersion), ` minOccurs="0" maxOccurs="0"`, FailureInvalid, errSchemaSimpleTypeBaseUnresolved},
				{"wrong kind", "g:Wrong", "", `<xs:complexType name="Wrong"/>`, `base="g:Wrong"`, `<xs:complexType name="Wrong"`, diagnosticSchemaSimpleTypeWrongKindCode, schemaSimpleTypeSpecRef(profile.factVersion), ` minOccurs="0" maxOccurs="0"`, FailureInvalid, errSchemaSimpleTypeBaseWrongKind},
				{"final", "g:Final", "", `<xs:simpleType name="Final" final="restriction"><xs:restriction base="xs:integer"/></xs:simpleType>`, `base="g:Final"`, `final="restriction"`, diagnosticSchemaSimpleTypeBaseCode, schemaSimpleTypeRestrictionSpecRef(profile.factVersion), ` minOccurs="0" maxOccurs="0"`, FailureInvalid, errSchemaSimpleTypeInvalidDerivation},
				{"cycle", "g:One", "", `<xs:simpleType name="One"><xs:restriction base="g:Two"/></xs:simpleType><xs:simpleType name="Two"><xs:restriction base="g:One"/></xs:simpleType>`, `base="g:Two"`, `base="g:One"`, diagnosticSchemaSimpleTypeCycleCode, schemaSimpleTypeSpecRef(profile.factVersion), ` minOccurs="0" maxOccurs="0"`, FailureInvalid, errSchemaSimpleTypeBaseCycle},
				{"malformed digit", "xs:integer", `<xs:totalDigits value="0"/>`, "", `value="0"`, "", InvalidTotalDigitsCode, digitFacetSpecRef(profile.factVersion, totalDigitsKind, digitFacetDefinitionRule), ` minOccurs="0" maxOccurs="0"`, FailureInvalid, errInvalidTotalDigitsValue},
				{"unfinished numeric bound", "xs:integer", `<xs:minInclusive value="0"/>`, "", `<xs:minInclusive`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.factVersion, "decimal"), "", FailureUnsupported, ErrUnsupported},
				{"integer enumeration", "xs:integer", `<xs:enumeration value="3"/>`, "", `<xs:enumeration`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.factVersion, "decimal"), "", FailureUnsupported, ErrUnsupported},
				{"negativeInteger enumeration", "xs:negativeInteger", `<xs:enumeration value="-3"/>`, "", `<xs:enumeration`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.factVersion, "decimal"), "", FailureUnsupported, ErrUnsupported},
				{"decimal enumeration", "xs:decimal", `<xs:enumeration value="3.2"/>`, "", `<xs:enumeration`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.factVersion, "decimal"), "", FailureUnsupported, ErrUnsupported},
				{"decimal whiteSpace", "xs:decimal", `<xs:whiteSpace value="collapse"/>`, "", `<xs:whiteSpace`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.factVersion, "decimal"), "", FailureUnsupported, ErrUnsupported},
				{"boolean enumeration", "xs:boolean", `<xs:enumeration value="true"/>`, "", `<xs:enumeration`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.factVersion, "boolean"), ` minOccurs="0" maxOccurs="0"`, FailureUnsupported, ErrUnsupported},
			} {
				t.Run(profile.name+"/"+shape+"/"+test.name, func(t *testing.T) {
					term := groupInlineAtomic("v", test.base, test.facets, test.occurrence)
					if shape == "nested choice" {
						term = `<xs:choice minOccurs="0" maxOccurs="0">` + term + `</xs:choice>`
					}
					root := namedGroupLocalRoot(profile.version, "", term, test.extra)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					var related []Loc
					if test.related != "" {
						occurrence := 1
						if test.name == "cycle" {
							occurrence = 2
						}
						related = []Loc{allParticleTestTokenLoc(t, "root.xsd", root, test.related, occurrence)}
					}
					assertNamedGroupLocalFailure(t, schema, err, test.code, test.class, namedGroupChoiceLoc(t, root, test.primary), related, test.spec, test.cause)
				})
			}
		}
	}
}

//nolint:gocognit // A narrow anonymous gate must not inherit the named/built-in group allowlist.
func TestNamedGroupInlineAtomicKindAndVarietyExclusions(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			for _, test := range []struct{ name, model string }{
				{"string", `<xs:restriction base="xs:string"/>`},
				{"normalizedString", `<xs:restriction base="xs:normalizedString"/>`},
				{"token", `<xs:restriction base="xs:token"/>`},
				{"NMTOKEN", `<xs:restriction base="xs:NMTOKEN"/>`},
				{"NCName", `<xs:restriction base="xs:NCName"/>`},
				{"language", `<xs:restriction base="xs:language"/>`},
				{"anyURI", `<xs:restriction base="xs:anyURI"/>`},
				{"long", `<xs:restriction base="xs:long"/>`},
				{"int", `<xs:restriction base="xs:int"/>`},
				{"short", `<xs:restriction base="xs:short"/>`},
				{"byte", `<xs:restriction base="xs:byte"/>`},
				{"unsignedLong", `<xs:restriction base="xs:unsignedLong"/>`},
				{"nonNegativeInteger", `<xs:restriction base="xs:nonNegativeInteger"/>`},
				{"positiveInteger", `<xs:restriction base="xs:positiveInteger"/>`},
				{"nonPositiveInteger", `<xs:restriction base="xs:nonPositiveInteger"/>`},
				{"list", `<xs:list itemType="xs:integer"/>`},
				{"union", `<xs:union memberTypes="xs:integer xs:decimal"/>`},
			} {
				t.Run(profile.name+"/"+shape+"/"+test.name, func(t *testing.T) {
					term := `<xs:element name="v"><xs:simpleType>` + test.model + `</xs:simpleType></xs:element>`
					if shape == "nested choice" {
						term = `<xs:choice>` + term + `</xs:choice>`
					}
					root := namedGroupLocalRoot(profile.version, "", term, "")
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, namedGroupChoiceLoc(t, root, `<xs:simpleType>`), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), ErrUnsupported)
				})
			}
			for _, test := range []struct{ name, term, marker string }{
				{"untyped", `<xs:element name="v"/>`, `<xs:element name="v"`},
				{"inline complex", `<xs:element name="v"><xs:complexType/></xs:element>`, `<xs:complexType/>`},
			} {
				t.Run(profile.name+"/"+shape+"/"+test.name, func(t *testing.T) {
					term := test.term
					if shape == "nested choice" {
						term = `<xs:choice>` + term + `</xs:choice>`
					}
					root := namedGroupLocalRoot(profile.version, "", term, "")
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, namedGroupChoiceLoc(t, root, test.marker), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), ErrUnsupported)
				})
			}
		}
	}
}

func TestNamedGroupInlinePrecisionDecimalPolicyExclusion(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			t.Run(profile.name+"/"+shape, func(t *testing.T) {
				term := groupInlineAtomic("v", "xs:precisionDecimal", "", "")
				if shape == "nested choice" {
					term = `<xs:choice>` + term + `</xs:choice>`
				}
				root := namedGroupLocalRoot(profile.version, "", term, "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if profile.policy == Strict10 {
					assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaPrecisionDecimalVersionCode, FailureUnsupported, namedGroupChoiceLoc(t, root, `<xs:restriction base="xs:precisionDecimal"`), nil, "xsd11-datatypes#dt-primitive", errLanguagePolicyMismatch)
					return
				}
				assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, namedGroupChoiceLoc(t, root, `<xs:simpleType>`), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), ErrUnsupported)
			})
		}
	}
}

func TestNamedGroupInlineAtomicPlacementExclusions(t *testing.T) {
	inline := groupInlineAtomic("v", "xs:integer", "", "")
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct{ name, model, marker string }{
			{"direct choice", `<xs:choice>` + inline + `</xs:choice>`, `<xs:simpleType>`},
			{"nested sequence choice", `<xs:choice><xs:sequence>` + inline + `</xs:sequence></xs:choice>`, `<xs:simpleType>`},
			{"nested sequence", `<xs:sequence><xs:sequence>` + inline + `</xs:sequence></xs:sequence>`, `<xs:sequence><xs:element name="v"`},
			{"all group", `<xs:all>` + inline + `</xs:all>`, `<xs:all>`},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:group-local" version="` + profile.version + `"><xs:group name="Outer">` + test.model + `</xs:group></xs:schema>`
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				diagnostic := requireDiagnostic(t, err)
				if diagnostic.Loc() != namedGroupChoiceLoc(t, root, test.marker) {
					t.Fatalf("placement diagnostic = %s", diagnostic)
				}
				if diagnostic.Class() != FailureUnsupported || diagnostic.Code() != UnsupportedSchemaSyntaxCode || !errors.Is(err, ErrUnsupported) || diagnostic.SpecRef() != schemaSyntaxSpecRefForVersion(profile.factVersion) {
					t.Fatalf("placement diagnostic = %s, cause %v", diagnostic, err)
				}
			})
		}
	}
}

func TestNamedGroupInlineAtomicSameNameConsistency(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			t.Run(profile.name+"/"+shape, func(t *testing.T) {
				first := groupInlineAtomic("v", "xs:integer", "", "")
				second := groupInlineAtomic("v", "xs:integer", "", ` minOccurs="0"`)
				if shape == "nested choice" {
					second = `<xs:choice>` + second + `</xs:choice>`
				}
				root := namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, first+second, "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaGroupElementConsistencyCode, FailureInvalid, namedGroupLastLoc(t, root, `<xs:element name="v"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:element name="v"`)}, schemaGroupElementConsistencySpecRef(profile.factVersion), errSchemaGroupElementConsistency)
			})
		}
	}
}

func TestNamedGroupInlineAtomicInvisibleBase(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			t.Run(profile.name+"/"+shape, func(t *testing.T) {
				term := groupInlineAtomic("v", "h:Hidden", "", ` minOccurs="0" maxOccurs="0"`)
				if shape == "nested choice" {
					term = `<xs:choice minOccurs="0" maxOccurs="0">` + term + `</xs:choice>`
				}
				root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:h="urn:hidden" targetNamespace="urn:group-local" version="` + profile.version + `"><xs:import namespace="urn:bridge" schemaLocation="bridge.xsd"/><xs:group name="Outer"><xs:sequence>` + term + `</xs:sequence></xs:group></xs:schema>`
				hidden := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:hidden"><xs:simpleType name="Hidden"><xs:restriction base="xs:integer"/></xs:simpleType></xs:schema>`
				bridge := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:bridge"><xs:import namespace="urn:hidden" schemaLocation="hidden.xsd"/></xs:schema>`
				fixtures := map[string]discoveryFixture{
					"bridge.xsd": {id: "bridge.xsd", contents: bridge},
					"hidden.xsd": {id: "hidden.xsd", contents: hidden},
				}
				schema, err := discoverTestSchemaWithPolicy(t, root, fixtures, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaSimpleTypeUnresolvedCode, FailureInvalid, namedGroupChoiceLoc(t, root, `base="h:Hidden"`), nil, schemaSimpleTypeSpecRef(profile.factVersion), errSchemaSimpleTypeBaseUnresolved)
			})
		}
	}
}

func TestNamedGroupInlineAtomicRepeatedGroupReferenceNeedsAttribution(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		t.Run(profile.name, func(t *testing.T) {
			root := namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, `<xs:group ref="g:Target"/><xs:group ref="g:Target" minOccurs="0"/>`, `<xs:group name="Target"><xs:sequence>`+groupInlineAtomic("v", "xs:integer", "", "")+`</xs:sequence></xs:group>`)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, namedGroupChoiceLoc(t, root, `ref="g:Target" minOccurs="0"`), []Loc{namedGroupChoiceLoc(t, root, `ref="g:Target"/>`)}, schemaGroupNonAmbiguousSpecRef(profile.factVersion), ErrUnsupported)
		})
	}
}

func TestNamedGroupInlineAtomicGroupCycleBeforeOmission(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			t.Run(profile.name+"/"+shape, func(t *testing.T) {
				term := `<xs:group ref="g:Outer" minOccurs="0" maxOccurs="0"/>`
				if shape == "nested choice" {
					term = `<xs:choice minOccurs="0" maxOccurs="0">` + term + `</xs:choice>`
				}
				root := namedGroupLocalRoot(profile.version, "", groupInlineAtomic("v", "xs:integer", "", "")+term, "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				spec := "xsd11-structures#mg-props-correct"
				if profile.factVersion == XSDVersion10 {
					spec = "xsd10-structures#mg-props-correct"
				}
				assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaModelGroupReferenceCycleCode, FailureInvalid, namedGroupChoiceLoc(t, root, `ref="g:Outer"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:group name="Outer"`)}, spec, errSchemaModelGroupReferenceCycle)
			})
		}
	}
}
