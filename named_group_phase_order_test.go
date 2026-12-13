package goxsd9

import (
	"strconv"
	"strings"
	"testing"
)

func TestNamedGroupConsistencyAcrossExcludedInlineAndUntyped(t *testing.T) {
	inline := `<xs:element name="v"><xs:simpleType><xs:restriction base="xs:boolean"/></xs:simpleType></xs:element>`
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct {
			name, terms, declarations, later, first string
		}{
			{"inline gate after conflict", `<xs:element name="v" type="xs:boolean"/><xs:element name="v" type="xs:decimal"/><xs:element name="x"><xs:simpleType><xs:restriction base="xs:boolean"/></xs:simpleType></xs:element>`, "", `<xs:element name="v" type="xs:decimal"`, `<xs:element name="v" type="xs:boolean"`},
			{"inline list gate after conflict", `<xs:element name="v" type="xs:boolean"/><xs:element name="v" type="xs:decimal"/><xs:element name="x"><xs:simpleType><xs:list itemType="xs:boolean"/></xs:simpleType></xs:element>`, "", `<xs:element name="v" type="xs:decimal"`, `<xs:element name="v" type="xs:boolean"`},
			{"inline union gate after conflict", `<xs:element name="v" type="xs:boolean"/><xs:element name="v" type="xs:decimal"/><xs:element name="x"><xs:simpleType><xs:union memberTypes="xs:boolean xs:decimal"/></xs:simpleType></xs:element>`, "", `<xs:element name="v" type="xs:decimal"`, `<xs:element name="v" type="xs:boolean"`},
			{"inline versus named", inline + `<xs:element name="v" type="xs:boolean"/>`, "", `<xs:element name="v" type="xs:boolean"`, `<xs:element name="v"><xs:simpleType>`},
			{"two inline declarations", inline + inline, "", "", `<xs:element name="v"><xs:simpleType>`},
			{"untyped versus named", `<xs:element name="v"/><xs:element name="v" type="xs:boolean"/>`, "", `<xs:element name="v" type="xs:boolean"`, `<xs:element name="v"/>`},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedGroupLocalRoot(profile.version, "", test.terms, test.declarations)
				later := namedGroupChoiceLoc(t, root, test.later)
				if test.name == "two inline declarations" {
					later = namedGroupLocAt(t, root, strings.LastIndex(root, inline))
				}
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaGroupElementConsistencyCode, FailureInvalid,
					later, []Loc{namedGroupChoiceLoc(t, root, test.first)}, schemaGroupElementConsistencySpecRef(profile.factVersion), errSchemaGroupElementConsistency)
			})
		}
		t.Run(profile.name+"/repeated anonymous group ref", func(t *testing.T) {
			terms := `<xs:group ref="g:Inner"/><xs:group ref="g:Inner"/>`
			root := namedGroupLocalRoot(profile.version, "", terms, `<xs:group name="Inner"><xs:sequence>`+inline+`</xs:sequence></xs:group>`)
			firstIndex := strings.Index(root, `ref="g:Inner"`)
			laterIndex := strings.LastIndex(root, `ref="g:Inner"`)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaGroupElementConsistencyCode, FailureInvalid,
				namedGroupLocAt(t, root, laterIndex), []Loc{namedGroupLocAt(t, root, firstIndex)},
				schemaGroupElementConsistencySpecRef(profile.factVersion), errSchemaGroupElementConsistency)
		})
		t.Run(profile.name+"/single inline remains excluded", func(t *testing.T) {
			root := namedGroupLocalRoot(profile.version, "", inline, "")
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported,
				namedGroupChoiceLoc(t, root, `<xs:simpleType>`), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
		})
		t.Run(profile.name+"/omitted inline duplicate has no particle", func(t *testing.T) {
			omitted := `<xs:element name="v" minOccurs="0" maxOccurs="0"><xs:simpleType><xs:restriction base="xs:boolean"/></xs:simpleType></xs:element>`
			root := namedGroupLocalRoot(profile.version, "", omitted+`<xs:element name="v" type="xs:decimal"/>`, "")
			if _, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestNamedGroupConsistencyBeforeInlineComplexGate(t *testing.T) {
	complexLocal := `<xs:element name="x"><xs:complexType/></xs:element>`
	boolean := `<xs:element name="v" type="xs:boolean"/>`
	decimal := `<xs:element name="v" type="xs:decimal"/>`
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct {
			name, terms, declarations, later, first string
		}{
			{"direct after", boolean + decimal + complexLocal, "", decimal, boolean},
			{"direct before", complexLocal + boolean + decimal, "", decimal, boolean},
			{"nested after", `<xs:choice>` + boolean + decimal + `</xs:choice>` + complexLocal, "", decimal, boolean},
			{"nested before", complexLocal + `<xs:choice>` + boolean + decimal + `</xs:choice>`, "", decimal, boolean},
			{"reference after", boolean + `<xs:group ref="g:Inner"/>` + complexLocal, `<xs:group name="Inner"><xs:sequence>` + decimal + `</xs:sequence></xs:group>`, `ref="g:Inner"`, boolean},
			{"reference before", complexLocal + boolean + `<xs:group ref="g:Inner"/>`, `<xs:group name="Inner"><xs:sequence>` + decimal + `</xs:sequence></xs:group>`, `ref="g:Inner"`, boolean},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedGroupLocalRoot(profile.version, "", test.terms, test.declarations)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaGroupElementConsistencyCode, FailureInvalid,
					namedGroupChoiceLoc(t, root, test.later), []Loc{namedGroupChoiceLoc(t, root, test.first)},
					schemaGroupElementConsistencySpecRef(profile.factVersion), errSchemaGroupElementConsistency)
			})
		}
		for _, test := range []struct{ name, terms string }{
			{"single", complexLocal},
			{"omitted", `<xs:element name="x" minOccurs="0" maxOccurs="0"><xs:complexType/></xs:element>`},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedGroupLocalRoot(profile.version, "", test.terms, "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported,
					namedGroupChoiceLoc(t, root, `<xs:complexType/>`), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
			})
		}
		for _, test := range []struct{ name, particle string }{
			{"direct choice excluded", `<xs:choice>` + complexLocal + `</xs:choice>`},
			{"nested sequence excluded", `<xs:choice><xs:sequence>` + complexLocal + `</xs:sequence></xs:choice>`},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:group-local" targetNamespace="urn:group-local" version="` + profile.version + `"><xs:group name="Outer">` + test.particle + `</xs:group></xs:schema>`
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported,
					namedGroupChoiceLoc(t, root, `<xs:complexType/>`), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
			})
		}
		t.Run(profile.name+"/invalid inline syntax precedes consistency", func(t *testing.T) {
			root := namedGroupLocalRoot(profile.version, "", boolean+decimal+`<xs:element name="x"><xs:complexType name="Bad"/></xs:element>`, "")
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, invalidSchemaCompositionCode, FailureInvalid,
				namedGroupChoiceLoc(t, root, `name="Bad"`), nil, "", nil)
		})
		t.Run(profile.name+"/invalid occurrence precedes consistency", func(t *testing.T) {
			root := namedGroupLocalRoot(profile.version, "", boolean+decimal+`<xs:element name="x" minOccurs="2" maxOccurs="1"><xs:complexType/></xs:element>`, "")
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, invalidSchemaCompositionCode, FailureInvalid,
				namedGroupChoiceLoc(t, root, `<xs:element name="x"`), []Loc{namedGroupChoiceLoc(t, root, `minOccurs="2"`), namedGroupChoiceLoc(t, root, `maxOccurs="1"`)},
				schemaParticleCorrectSpecRef(profile.factVersion), errParticleOccurrenceMinimumExceedsMaximum)
		})
	}
}

func TestNamedGroupInterruptedProofAndLaterFallback(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		t.Run(profile.name+"/inline gate before local global ref conflict", func(t *testing.T) {
			terms := `<xs:element name="x" type="xs:anyURI"/><xs:element name="y"><xs:simpleType><xs:restriction base="xs:boolean"/></xs:simpleType></xs:element><xs:element name="v" type="xs:boolean"/><xs:element ref="g:v"/>`
			root := namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, terms, `<xs:element name="v" type="xs:decimal"/>`)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaGroupElementConsistencyCode, FailureInvalid,
				namedGroupChoiceLoc(t, root, `ref="g:v"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:element name="v" type="xs:boolean"`)},
				schemaGroupElementConsistencySpecRef(profile.factVersion), errSchemaGroupElementConsistency)
		})
		for _, test := range []struct{ name, global string }{
			{"anonymous global reference", `<xs:element name="v"><xs:simpleType><xs:restriction base="xs:boolean"/></xs:simpleType></xs:element>`},
			{"untyped global reference", `<xs:element name="v"/>`},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, `<xs:element name="v" type="xs:decimal"/><xs:element ref="g:v"/>`, test.global)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaGroupElementConsistencyCode, FailureInvalid,
					namedGroupChoiceLoc(t, root, `ref="g:v"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:element name="v" type="xs:decimal"`)},
					schemaGroupElementConsistencySpecRef(profile.factVersion), errSchemaGroupElementConsistency)
			})
		}
		t.Run(profile.name+"/excluded named scalar still witnesses consistency", func(t *testing.T) {
			root := namedGroupLocalRoot(profile.version, "", `<xs:element name="v" type="xs:boolean"/><xs:element name="v" type="g:Language"/>`, `<xs:simpleType name="Language"><xs:restriction base="xs:language"/></xs:simpleType>`)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaGroupElementConsistencyCode, FailureInvalid,
				namedGroupChoiceLoc(t, root, `<xs:element name="v" type="g:Language"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:element name="v" type="xs:boolean"`)},
				schemaGroupElementConsistencySpecRef(profile.factVersion), errSchemaGroupElementConsistency)
		})
		for _, test := range []struct{ name, declarations string }{
			{"missing global type", `<xs:element name="root" type="g:Missing"/>`},
			{"missing substitution head", `<xs:element name="member" type="xs:boolean" substitutionGroup="g:Missing"/>`},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedGroupLocalRoot(profile.version, "", `<xs:element name="x" type="xs:anyURI"/>`, test.declarations)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported,
					namedGroupChoiceLoc(t, root, `type="xs:anyURI"`), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
			})
		}
		for _, test := range []struct{ name, terms string }{
			{"inline before missing global", `<xs:element name="x"><xs:simpleType><xs:restriction base="xs:boolean"/></xs:simpleType></xs:element>`},
			{"untyped before missing global", `<xs:element name="x"/>`},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedGroupLocalRoot(profile.version, "", test.terms, `<xs:element name="root" type="g:Missing"/>`)
				marker := `<xs:simpleType>`
				if test.name == "untyped before missing global" {
					marker = `<xs:element name="x"`
				}
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported,
					namedGroupChoiceLoc(t, root, marker), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
			})
		}
		t.Run(profile.name+"/unvalidated global target cannot prove conflict", func(t *testing.T) {
			root := namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, `<xs:element name="x" type="xs:anyURI"/><xs:element name="v" type="xs:boolean"/><xs:element ref="g:v"/>`, `<xs:element name="v" type="g:Missing"/>`)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported,
				namedGroupChoiceLoc(t, root, `type="xs:anyURI"`), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
		})
		t.Run(profile.name+"/completed attribution before scalar gate", func(t *testing.T) {
			root := namedGroupLocalRoot(profile.version, "", `<xs:element name="v" type="xs:boolean"/><xs:element name="v" type="xs:boolean"/><xs:element name="x" type="xs:anyURI"/>`, "")
			first := namedGroupChoiceLoc(t, root, `<xs:element name="v" type="xs:boolean"`)
			second := namedGroupLocAt(t, root, strings.LastIndex(root, `<xs:element name="v" type="xs:boolean"`))
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported,
				second, []Loc{first}, schemaGroupNonAmbiguousSpecRef(profile.factVersion), nil)
		})
		t.Run(profile.name+"/hard error before unsupported", func(t *testing.T) {
			root := namedGroupLocalRoot(profile.version, "", `<xs:element name="v" type="g:Missing"/><xs:element name="x" type="xs:anyURI"/>`, "")
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaElementTypeUnresolvedCode, FailureInvalid,
				namedGroupChoiceLoc(t, root, `type="g:Missing"`), nil, schemaElementTypeSpecRef(profile.factVersion), errSchemaElementTypeUnresolved)
		})
	}
}

func namedGroupDAG(version string, local bool, depth int) string {
	var document strings.Builder
	document.WriteString(`<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:g="urn:group-local" targetNamespace="urn:group-local" version="` + version + `">`)
	first := `<xs:element name="e" type="xs:int"/><xs:group name="G0"><xs:sequence><xs:element ref="g:e"/></xs:sequence></xs:group>`
	if local {
		first = `<xs:group name="G0"><xs:sequence><xs:element name="v" type="xs:boolean"/></xs:sequence></xs:group>`
	}
	document.WriteString(first)
	for index := 1; index <= depth; index++ {
		previous := "G" + strconv.Itoa(index-1)
		document.WriteString(`<xs:group name="G` + strconv.Itoa(index) + `"><xs:sequence><xs:group ref="g:` + previous + `"/><xs:group ref="g:` + previous + `"/></xs:sequence></xs:group>`)
	}
	document.WriteString(`</xs:schema>`)
	return document.String()
}

func TestNamedGroupSharedDAGBoundedWitnesses(t *testing.T) { //nolint:gocognit // Each DAG variant proves a distinct bounded witness path.
	for _, profile := range nestedGroupChoiceProfiles {
		t.Run(profile.name+"/reference only", func(t *testing.T) {
			root := namedGroupDAG(profile.version, false, 18)
			for repeat := 0; repeat < 2; repeat++ {
				if _, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy); err != nil {
					t.Fatal(err)
				}
			}
		})
		t.Run(profile.name+"/local multiplicity", func(t *testing.T) {
			root := namedGroupDAG(profile.version, true, 18)
			marker := `<xs:group name="G1">`
			start := strings.Index(root, marker)
			first := start + strings.Index(root[start:], `ref="g:G0"`)
			later := first + len(`ref="g:G0"`) + strings.Index(root[first+len(`ref="g:G0"`):], `ref="g:G0"`)
			for repeat := 0; repeat < 2; repeat++ {
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported,
					namedGroupLocAt(t, root, later), []Loc{namedGroupLocAt(t, root, first)}, schemaGroupNonAmbiguousSpecRef(profile.factVersion), nil)
			}
		})
		t.Run(profile.name+"/reference DAG inside local owner", func(t *testing.T) {
			var declarations strings.Builder
			declarations.WriteString(`<xs:element name="v" type="xs:decimal"/><xs:group name="G0"><xs:sequence><xs:element ref="g:v"/></xs:sequence></xs:group>`)
			for index := 1; index <= 18; index++ {
				previous := "G" + strconv.Itoa(index-1)
				declarations.WriteString(`<xs:group name="G` + strconv.Itoa(index) + `"><xs:sequence><xs:group ref="g:` + previous + `"/><xs:group ref="g:` + previous + `"/></xs:sequence></xs:group>`)
			}
			root := namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, `<xs:element name="v" type="xs:boolean"/><xs:group ref="g:G18"/>`, declarations.String())
			for repeat := 0; repeat < 2; repeat++ {
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaGroupElementConsistencyCode, FailureInvalid,
					namedGroupChoiceLoc(t, root, `ref="g:G0"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:element name="v" type="xs:boolean"`)},
					schemaGroupElementConsistencySpecRef(profile.factVersion), errSchemaGroupElementConsistency)
			}
		})
	}
	var summary schemaGroupLeafSummary
	leaf := schemaGroupLeaf{name: QName{local: "v"}, declaredType: QName{namespace: xsdNamespaceURI, local: "boolean"}, local: true}
	for index := 0; index < 1<<18; index++ {
		summary.append(leaf)
	}
	if len(summary.leaves) != 2 {
		t.Fatalf("compact summary retained %d repeated local witnesses, want 2", len(summary.leaves))
	}
}
