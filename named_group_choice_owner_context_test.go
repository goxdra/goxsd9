package goxsd9

import (
	"strings"
	"testing"
)

const ownerRepeatedInner = `<xs:group name="Inner"><xs:choice><xs:sequence><xs:element name="v" type="xs:integer"/><xs:element name="v" type="xs:integer" minOccurs="0"/></xs:sequence></xs:choice></xs:group>`

func namedGroupOwnerContextRoot(version, owner, middle string) string {
	return `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:choice-local" targetNamespace="urn:choice-local" version="` + version + `" elementFormDefault="qualified">` + ownerRepeatedInner + middle + owner + `</xs:schema>`
}

func namedGroupOwnerContextShape(shape, reference, bounds string) string {
	group := `<xs:group ref="g:` + reference + `"` + bounds + `/>`
	base := `<xs:complexType name="Base"/>`
	switch shape {
	case "named direct":
		return `<xs:complexType name="Owner">` + group + `</xs:complexType>`
	case "named extension":
		return base + `<xs:complexType name="Owner"><xs:complexContent><xs:extension base="g:Base">` + group + `</xs:extension></xs:complexContent></xs:complexType>`
	case "inline extension":
		return base + `<xs:element name="root"><xs:complexType><xs:complexContent><xs:extension base="g:Base">` + group + `</xs:extension></xs:complexContent></xs:complexType></xs:element>`
	case "named grouped extension":
		return base + `<xs:complexType name="Owner"><xs:complexContent><xs:extension base="g:Base">` + group + `<xs:attribute name="flag" type="xs:boolean"/></xs:extension></xs:complexContent></xs:complexType>`
	case "inline grouped extension":
		return base + `<xs:element name="root"><xs:complexType><xs:complexContent><xs:extension base="g:Base">` + group + `<xs:attribute name="flag" type="xs:boolean"/></xs:extension></xs:complexContent></xs:complexType></xs:element>`
	case "inline nested sequence":
		return namedGroupOwnerNestedSequence(group, "")
	case "inline nested sequence repeat":
		return namedGroupOwnerNestedSequence(`<xs:group ref="g:`+reference+`"/>`, ` maxOccurs="2"`)
	}
	panic("unknown owner shape")
}

func namedGroupOwnerNestedSequence(group, nestedBounds string) string {
	base := `<xs:complexType name="Base"><xs:complexContent><xs:restriction base="xs:anyType"><xs:anyAttribute namespace="##other" processContents="lax"/></xs:restriction></xs:complexContent></xs:complexType>`
	return base + `<xs:element name="first" type="xs:integer"/><xs:element name="last" type="xs:integer"/><xs:element name="tail" type="xs:integer"/>` +
		`<xs:element name="root"><xs:complexType><xs:complexContent><xs:extension base="g:Base"><xs:sequence><xs:element ref="g:first"/><xs:sequence` + nestedBounds + `>` + group + `<xs:element ref="g:tail"/></xs:sequence><xs:element ref="g:last"/></xs:sequence></xs:extension></xs:complexContent></xs:complexType></xs:element>`
}

func namedGroupOwnerContextParticle(t *testing.T, schema Schema, shape string) Particle {
	t.Helper()
	if shape == "named direct" || shape == "named extension" || shape == "named grouped extension" {
		return modelGroupReferenceTestComplexTypeNamed(t, schema, "urn:choice-local", "Owner").Particle()
	}
	components := schema.FindKind(ComponentKindElementDeclaration, mustTestQName(t, "urn:choice-local", "root"))
	if len(components) != 1 {
		t.Fatalf("root declarations = %d", len(components))
	}
	declaration, ok := components[0].Element()
	if !ok {
		t.Fatal("root declaration is missing")
	}
	inline, ok := declaration.InlineComplexType()
	if !ok {
		t.Fatal("inline complex type is missing")
	}
	return inline.Particle()
}

func TestNamedGroupChoiceOwnerOccurrenceContext(t *testing.T) { //nolint:gocognit // All supported owner bodies and occurrence contexts share one public attribution contract.
	shapes := []string{"named direct", "named extension", "inline extension", "named grouped extension", "inline grouped extension", "inline nested sequence repeat"}
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range shapes {
			for _, test := range []struct {
				name, bounds, middle, reference string
			}{
				{"two", ` maxOccurs="2"`, "", "Inner"},
				{"exact two", ` minOccurs="2" maxOccurs="2"`, "", "Inner"},
				{"optional two", ` minOccurs="0" maxOccurs="2"`, "", "Inner"},
				{"unbounded", ` maxOccurs="unbounded"`, "", "Inner"},
				{"indirect two", ` maxOccurs="2"`, `<xs:group name="Middle"><xs:choice><xs:group ref="g:Inner"/></xs:choice></xs:group>`, "Middle"},
			} {
				if shape == "inline nested sequence repeat" && test.name != "two" {
					continue
				}
				t.Run(profile.name+"/"+shape+"/"+test.name, func(t *testing.T) {
					bounds := test.bounds
					if shape == "inline nested sequence repeat" {
						bounds = ""
					}
					root := namedGroupOwnerContextRoot(profile.version, namedGroupOwnerContextShape(shape, test.reference, bounds), test.middle)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported,
						namedGroupChoiceLoc(t, root, `ref="g:`+test.reference+`"`),
						[]Loc{namedGroupChoiceLoc(t, root, `<xs:element name="v" type="xs:integer"/>`)},
						schemaGroupNonAmbiguousSpecRef(profile.factVersion), ErrUnsupported)
				})
			}
		}
	}
}

func TestNamedGroupChoiceOwnerOccurrenceControls(t *testing.T) { //nolint:gocognit // Public owner and group facts must survive every admitted body variant.
	shapes := []string{"named direct", "named extension", "inline extension", "named grouped extension", "inline grouped extension", "inline nested sequence"}
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range shapes {
			for _, test := range []struct {
				name, bounds, want string
			}{
				{"default", "", "1/1"},
				{"optional once", ` minOccurs="0" maxOccurs="1"`, "0/1"},
				{"omitted", ` minOccurs="0" maxOccurs="0"`, ""},
			} {
				if shape == "inline nested sequence" && test.name != "default" {
					continue
				}
				t.Run(profile.name+"/"+shape+"/"+test.name, func(t *testing.T) {
					root := namedGroupOwnerContextRoot(profile.version, namedGroupOwnerContextShape(shape, "Inner", test.bounds), "")
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					if err != nil {
						t.Fatal(err)
					}
					particle := namedGroupOwnerContextParticle(t, schema, shape)
					if shape == "inline nested sequence" {
						outer, ok := particle.(SequenceParticle)
						if !ok {
							t.Fatalf("owner particle = %T", particle)
						}
						outerTerms := outer.Particles()
						if len(outerTerms) != 3 {
							t.Fatalf("outer terms = %d", len(outerTerms))
						}
						sequence, ok := outerTerms[1].(SequenceParticle)
						if !ok {
							t.Fatalf("nested term = %T", outerTerms[1])
						}
						terms := sequence.Particles()
						if test.want == "" && len(terms) == 1 {
							return
						}
						if len(terms) != 2 {
							t.Fatalf("nested terms = %d", len(terms))
						}
						particle = terms[0]
					}
					if test.want == "" {
						if particle != nil {
							t.Fatalf("omitted owner particle = %T", particle)
						}
						return
					}
					ref, ok := particle.(ModelGroupReferenceParticle)
					if !ok || ref.Occurrences().String() != test.want || ref.RefLoc() != namedGroupChoiceLoc(t, root, `ref="g:Inner"`) {
						t.Fatalf("owner reference = %T/%v", particle, particle)
					}
					group := schema.FindKind(ComponentKindModelGroupDefinition, mustTestQName(t, "urn:choice-local", "Inner"))
					if len(group) != 1 || ref.TargetID() != group[0].ID() {
						t.Fatalf("owner target = %v, group = %v", ref.TargetID(), group)
					}
				})
			}
		}
	}
}

func TestNamedGroupChoiceOwnerGraphProvenance(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, graph := range []struct {
			name, rootNamespace, childNamespace, edge string
		}{
			{"include", "urn:choice-local", "urn:choice-local", `<xs:include schemaLocation="child.xsd"/>`},
			{"chameleon", "urn:choice-local", "", `<xs:include schemaLocation="child.xsd"/>`},
			{"import", "urn:owner", "urn:choice-local", `<xs:import namespace="urn:choice-local" schemaLocation="child.xsd"/>`},
		} {
			t.Run(profile.name+"/"+graph.name, func(t *testing.T) {
				root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:choice-local" targetNamespace="` + graph.rootNamespace + `" version="` + profile.version + `">` + graph.edge + namedGroupOwnerContextShape("named direct", "Inner", ` maxOccurs="2"`) + `</xs:schema>`
				child := `<xs:schema xmlns:xs="` + testXSDNamespace + `" version="` + profile.version + `"`
				if graph.childNamespace != "" {
					child += ` targetNamespace="` + graph.childNamespace + `"`
				}
				child += `>` + ownerRepeatedInner + `</xs:schema>`
				schema, err := discoverTestSchemaWithPolicy(t, root, map[string]discoveryFixture{"child.xsd": {id: "child.xsd", contents: child}}, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported,
					namedGroupChoiceLoc(t, root, `ref="g:Inner"`),
					[]Loc{allParticleTestTokenLoc(t, "child.xsd", child, `<xs:element name="v" type="xs:integer"/>`, 1)},
					schemaGroupNonAmbiguousSpecRef(profile.factVersion), ErrUnsupported)
			})
		}
	}
}

func TestNamedGroupSequenceOwnerOccurrenceContext(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		root := namedGroupOwnerContextRoot(profile.version, namedGroupOwnerContextShape("named direct", "Inner", ` maxOccurs="2"`), "")
		root = strings.Replace(root, `<xs:choice><xs:sequence><xs:element name="v"`, `<xs:sequence><xs:element name="v"`, 1)
		root = strings.Replace(root, `</xs:sequence></xs:choice></xs:group>`, `</xs:sequence></xs:group>`, 1)
		t.Run(profile.name, func(t *testing.T) {
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported,
				namedGroupChoiceLoc(t, root, `ref="g:Inner"`),
				[]Loc{namedGroupChoiceLoc(t, root, `<xs:element name="v" type="xs:integer"/>`)},
				schemaGroupNonAmbiguousSpecRef(profile.factVersion), ErrUnsupported)
		})
	}
}

func TestNamedGroupChoiceOwnerReferenceExitsBeforeOverlap(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct {
			name, reference, declaration, bounds, marker, related string
			code, spec                                            string
			cause                                                 error
		}{
			{"missing under zero", "Missing", "", ` minOccurs="0" maxOccurs="0"`, `ref="g:Missing"`, "", diagnosticSchemaModelGroupReferenceUnresolvedCode, schemaModelGroupReferenceSpecRef(profile.factVersion), errSchemaModelGroupReferenceUnresolved},
			{"wrong kind under zero", "Wrong", `<xs:simpleType name="Wrong"><xs:restriction base="xs:integer"/></xs:simpleType>`, ` minOccurs="0" maxOccurs="0"`, `ref="g:Wrong"`, `<xs:simpleType name="Wrong"`, diagnosticSchemaModelGroupReferenceWrongKindCode, schemaModelGroupReferenceSpecRef(profile.factVersion), errSchemaModelGroupReferenceWrongKind},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedGroupOwnerContextRoot(profile.version, namedGroupOwnerContextShape("named direct", test.reference, test.bounds)+test.declaration, "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				var related []Loc
				if test.related != "" {
					related = []Loc{namedGroupChoiceLoc(t, root, test.related)}
				}
				assertNamedGroupLocalFailure(t, schema, err, test.code, FailureInvalid, namedGroupChoiceLoc(t, root, test.marker), related, test.spec, test.cause)
			})
		}
		t.Run(profile.name+"/invalid bounds", func(t *testing.T) {
			root := namedGroupOwnerContextRoot(profile.version, namedGroupOwnerContextShape("named direct", "Inner", ` minOccurs="3" maxOccurs="2"`), "")
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, invalidSchemaCompositionCode, FailureInvalid,
				namedGroupChoiceLoc(t, root, `<xs:group ref="g:Inner"`),
				[]Loc{namedGroupChoiceLoc(t, root, `minOccurs="3"`), namedGroupChoiceLoc(t, root, `maxOccurs="2"`)},
				schemaParticleCorrectSpecRef(profile.factVersion), errParticleOccurrenceMinimumExceedsMaximum)
		})
	}
}
