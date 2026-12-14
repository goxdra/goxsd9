package goxsd9

import (
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

// This is the named-group sequence allowlist at c429240. Later inline-local
// packets do not extend the choice-side admission covered here.
var namedGroupChoiceLocalKinds = []string{
	"string", "normalizedString", "token", "NMTOKEN",
	"integer", "long", "int", "short", "byte", "unsignedLong",
	"negativeInteger", "nonNegativeInteger", "nonPositiveInteger", "positiveInteger",
}

func FuzzNamedGroupChoiceTypedLocal(f *testing.F) {
	for _, seed := range []struct{ placement, leaf string }{
		{"direct", `<xs:element name="v" type="xs:int"/>`},
		{"nested", `<xs:element name="v" type="xs:string" minOccurs="0" maxOccurs="0"/>`},
		{"direct", `<xs:element name="v" type="xs:decimal"/>`},
		{"nested", `<xs:element name="v" type="g:Missing"/>`},
	} {
		f.Add(seed.placement, seed.leaf)
	}
	f.Fuzz(func(t *testing.T, placement, leaf string) {
		if len(leaf) > 4096 {
			t.Skip()
		}
		root := namedGroupChoiceLocalRoot("1.1", placement, leaf, "")
		parse := func() (Schema, error) {
			source, err := NewResolvedSource(context.Background(), "root.xsd", io.NopCloser(strings.NewReader(root)))
			if err != nil {
				return Schema{}, err
			}
			return ParseSchemaWithPolicy(source, nil, Strict11)
		}
		first, firstErr := parse()
		second, secondErr := parse()
		if firstErr != nil || secondErr != nil {
			assertZeroSchema(t, first)
			assertZeroSchema(t, second)
			if firstErr == nil || secondErr == nil || firstErr.Error() != secondErr.Error() {
				t.Fatalf("nondeterministic parse errors: %v / %v", firstErr, secondErr)
			}
			return
		}
		if !reflect.DeepEqual(first.Components(), second.Components()) {
			t.Fatal("nondeterministic completed components")
		}
	})
}

func namedGroupChoiceLocalSchema(version, direct, nested, declarations string) string {
	return `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:choice-local" targetNamespace="urn:choice-local" version="` + version + `" elementFormDefault="qualified">` +
		`<xs:group name="Direct"><xs:choice>` + direct + `</xs:choice></xs:group>` +
		`<xs:group name="Nested"><xs:choice><xs:sequence minOccurs="2" maxOccurs="18446744073709551616">` + nested + `</xs:sequence></xs:choice></xs:group>` +
		declarations + `</xs:schema>`
}

func namedGroupChoiceLocalRoot(version, placement, leaf, declarations string) string {
	model := `<xs:choice>` + leaf + `</xs:choice>`
	if placement == "nested" {
		model = `<xs:choice><xs:sequence>` + leaf + `</xs:sequence></xs:choice>`
	}
	return `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:choice-local" targetNamespace="urn:choice-local" version="` + version + `" elementFormDefault="qualified">` +
		`<xs:group name="Outer">` + model + `</xs:group>` + declarations + `</xs:schema>`
}

func namedGroupChoiceLocal(t *testing.T, schema Schema, group string) ChoiceParticle {
	t.Helper()
	choice, ok := namedSequenceGroup(t, schema, "urn:choice-local", group).Particle().(ChoiceParticle)
	if !ok {
		t.Fatalf("group %s particle is not a choice", group)
	}
	return choice
}

func namedGroupChoiceLocalTypeLoc(t *testing.T, root, name, typeName string) Loc {
	t.Helper()
	anchor := `<xs:element name="` + name + `"`
	start := strings.Index(root, anchor)
	if start < 0 {
		t.Fatalf("missing local %s", name)
	}
	offset := strings.Index(root[start:], `type="`+typeName+`"`)
	if offset < 0 {
		t.Fatalf("missing type %s for local %s", typeName, name)
	}
	return namedGroupLocAt(t, root, start+offset)
}

func TestNamedGroupChoiceTypedLocalAllowlistAndPublicCopies(t *testing.T) { //nolint:gocognit,funlen // One pinned family matrix checks both new placements through the public query API.
	var direct, nested, declarations strings.Builder
	for _, kind := range namedGroupChoiceLocalKinds {
		name := strings.ToLower(kind)
		named := "Named" + kind
		declarations.WriteString(`<xs:simpleType name="` + named + `"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`)
		for _, spec := range []struct{ suffix, typeName string }{{"Builtin", "xs:" + kind}, {"Named", "g:" + named}} {
			direct.WriteString(`<xs:element name="direct` + name + spec.suffix + `" type="` + spec.typeName + `" minOccurs="0" maxOccurs="unbounded"/>`)
			nested.WriteString(`<xs:element name="nested` + name + spec.suffix + `" type="` + spec.typeName + `" minOccurs="3" maxOccurs="5"/>`)
		}
	}
	for _, profile := range nestedGroupChoiceProfiles {
		t.Run(profile.name, func(t *testing.T) {
			root := namedGroupChoiceLocalSchema(profile.version, direct.String(), nested.String(), declarations.String())
			var first []Component
			for repeat := 0; repeat < 3; repeat++ {
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				if repeat == 0 {
					first = schema.Components()
				}
				if !reflect.DeepEqual(first, schema.Components()) {
					t.Fatal("component discovery order changed")
				}
				if len(schema.Components()) != 2+len(namedGroupChoiceLocalKinds) {
					t.Fatalf("component count = %d", len(schema.Components()))
				}
				walked := make([]ComponentID, 0, len(first))
				if err := schema.Walk(func(component Component) error {
					walked = append(walked, component.ID())
					return nil
				}); err != nil {
					t.Fatal(err)
				}
				for index, component := range schema.Components() {
					if walked[index] != component.ID() {
						t.Fatalf("walk %d = %v, component %v", index, walked[index], component.ID())
					}
				}
				directChoice := namedGroupChoiceLocal(t, schema, "Direct")
				nestedChoice := namedGroupChoiceLocal(t, schema, "Nested")
				if len(nestedChoice.Alternatives()) != 1 {
					t.Fatalf("nested alternatives = %d", len(nestedChoice.Alternatives()))
				}
				sequence, ok := nestedChoice.Alternatives()[0].(SequenceParticle)
				if !ok || sequence.Occurrences().String() != "2/18446744073709551616" || sequence.Loc() != namedGroupChoiceLoc(t, root, `<xs:sequence minOccurs="2"`) {
					t.Fatalf("nested sequence = %T", nestedChoice.Alternatives()[0])
				}
				for _, placement := range []struct {
					terms        []Particle
					name, bounds string
				}{
					{directChoice.Alternatives(), "direct", "0/unbounded"},
					{sequence.Particles(), "nested", "3/5"},
				} {
					if len(placement.terms) != 2*len(namedGroupChoiceLocalKinds) {
						t.Fatalf("%s terms = %d", placement.name, len(placement.terms))
					}
					for index, kind := range namedGroupChoiceLocalKinds {
						for offset, spec := range []struct {
							suffix, typeName string
							named            bool
						}{{"Builtin", kind, false}, {"Named", "Named" + kind, true}} {
							name := placement.name + strings.ToLower(kind) + spec.suffix
							term := placement.terms[2*index+offset]
							element := groupLocalElement(t, term, mustTestQName(t, "urn:choice-local", name), placement.bounds, namedGroupChoiceLoc(t, root, `<xs:element name="`+name+`"`))
							reference, ok := element.TypeReference()
							if !ok || reference.Loc() != namedGroupChoiceLocalTypeLoc(t, root, name, map[bool]string{true: "g:", false: "xs:"}[spec.named]+spec.typeName) {
								t.Fatalf("%s type location = %s", name, reference.Loc())
							}
							if spec.named {
								want := mustTestQName(t, "urn:choice-local", spec.typeName)
								id, hasID := element.TypeID()
								refID, hasRefID := reference.ComponentID()
								if !reference.IsNamed() || element.DeclaredType() != want || reference.Name() != want || !hasID || !hasRefID || id != componentIDForName(t, schema, want) || refID != id {
									t.Fatalf("%s named type facts = %v", name, reference)
								}
								continue
							}
							if !reference.IsBuiltin() || element.DeclaredType() != mustTestQName(t, testXSDNamespace, kind) {
								t.Fatalf("%s builtin type facts = %v", name, reference)
							}
						}
					}
				}
				before := sequence.Occurrences().String()
				maximum, finite := sequence.Occurrences().Maximum().Finite()
				if !finite {
					t.Fatal("nested maximum became unbounded")
				}
				maximum.value.SetInt64(0)
				alternatives := directChoice.Alternatives()
				alternatives[0] = nil
				particles := sequence.Particles()
				particles[0] = nil
				if sequence.Occurrences().String() != before || directChoice.Alternatives()[0] == nil || sequence.Particles()[0] == nil {
					t.Fatal("public copies mutated completed group")
				}
			}
		})
	}
}

func TestNamedGroupChoiceTypedLocalConsumersAndUnrelatedRoot(t *testing.T) { //nolint:gocognit // Keep both consumer gates and the supported control together.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, placement := range []string{"direct", "nested"} {
			t.Run(profile.name+"/"+placement, func(t *testing.T) {
				leaf := `<xs:element name="local" type="xs:int"/>`
				direct, nested := leaf, ""
				if placement == "nested" {
					direct, nested = "", leaf
				}
				root := namedGroupChoiceLocalSchema(profile.version, direct, nested, `<xs:complexType name="Owner"><xs:group ref="g:`+map[string]string{"direct": "Direct", "nested": "Nested"}[placement]+`"/></xs:complexType><xs:element name="root" type="g:Owner"/>`)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				ref := `ref="g:` + map[string]string{"direct": "Direct", "nested": "Nested"}[placement] + `"`
				validationErr := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<root xmlns="urn:choice-local"><local/></root>`)))
				output, generationErr := GenerateGo(schema, "generated")
				for _, failure := range []struct {
					err   error
					code  string
					cause error
				}{
					{validationErr, UnsupportedInstanceValidationCode, errInstanceModelGroupReference},
					{generationErr, diagnosticCodegenUnsupported, errCodegenDirectModelGroupReference},
				} {
					diagnostic := requireDiagnostic(t, failure.err)
					if diagnostic.Code() != failure.code || diagnostic.Class() != FailureUnsupported || diagnostic.Loc() != namedGroupChoiceLoc(t, root, ref) || !errors.Is(failure.err, failure.cause) || !errors.Is(failure.err, ErrUnsupported) {
						t.Fatalf("consumer diagnostic = %s", diagnostic)
					}
				}
				if output != nil {
					t.Fatalf("unsupported generation emitted %q", output)
				}
			})
		}
	}
	root := namedGroupChoiceLocalSchema("1.1", `<xs:element name="local" type="xs:string"/>`, "", `<xs:element name="unrelated" type="xs:integer"/>`)
	schema, err := discoverTestSchemaWithPolicy(t, root, nil, Strict11)
	if err != nil {
		t.Fatal(err)
	}
	if validationErr := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<unrelated xmlns="urn:choice-local">7</unrelated>`))); validationErr != nil {
		t.Fatal(validationErr)
	}
	generated, generationErr := GenerateGo(schema, "generated")
	generation := requireDiagnostic(t, generationErr)
	if generated != nil || generation.Code() != diagnosticCodegenUnsupported || generation.Class() != FailureUnsupported || generation.Loc() != namedGroupChoiceLoc(t, root, `<xs:group name="Direct"`) || !errors.Is(generationErr, errCodegenUnsupported) {
		t.Fatalf("standalone group generation = %q, %s", generated, generation)
	}
	control := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:choice-local"><xs:element name="unrelated" type="xs:integer"/></xs:schema>`
	controlSchema, err := discoverTestSchemaWithPolicy(t, control, nil, Strict11)
	if err != nil {
		t.Fatal(err)
	}
	if validationErr := ValidateInstance(controlSchema, "instance.xml", io.NopCloser(strings.NewReader(`<unrelated xmlns="urn:choice-local">7</unrelated>`))); validationErr != nil {
		t.Fatal(validationErr)
	}
	generated, err = GenerateGo(controlSchema, "generated")
	if err != nil || len(generated) == 0 {
		t.Fatalf("supported root generation = %q, %v", generated, err)
	}
}

func TestNamedGroupChoiceTypedLocalZeroAndFacetFacts(t *testing.T) { //nolint:gocognit // The same completed boundary preserves omission and inherited facets in both placements.
	declarations := `<xs:simpleType name="Narrow"><xs:restriction base="xs:int"><xs:minInclusive value="2"/><xs:maxInclusive value="9"/></xs:restriction></xs:simpleType>` +
		`<xs:simpleType name="Words"><xs:restriction base="xs:token"><xs:enumeration value="one"/><xs:enumeration value="two"/></xs:restriction></xs:simpleType>`
	leaf := `<xs:element name="gone" type="g:Narrow" minOccurs="0" maxOccurs="0"/>` +
		`<xs:element name="number" type="g:Narrow" minOccurs="3" maxOccurs="5"/>` +
		`<xs:element name="word" type="g:Words"/>`
	for _, profile := range nestedGroupChoiceProfiles {
		for _, placement := range []string{"direct", "nested"} {
			t.Run(profile.name+"/"+placement, func(t *testing.T) {
				root := namedGroupChoiceLocalRoot(profile.version, placement, leaf, declarations)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				choice := namedGroupChoiceLocal(t, schema, "Outer")
				terms := choice.Alternatives()
				if placement == "nested" {
					sequence, ok := terms[0].(SequenceParticle)
					if !ok {
						t.Fatalf("nested term = %T", terms[0])
					}
					terms = sequence.Particles()
				}
				if len(terms) != 2 {
					t.Fatalf("published terms = %d", len(terms))
				}
				number := groupLocalElement(t, terms[0], mustTestQName(t, "urn:choice-local", "number"), "3/5", namedGroupChoiceLoc(t, root, `<xs:element name="number"`))
				ref, ok := number.TypeReference()
				bounds, hasBounds := ref.IntegerBounds()
				minimum, hasMinimum := bounds.MinInclusiveFacet()
				maximum, hasMaximum := bounds.MaxInclusiveFacet()
				if !ok || !hasBounds || bounds.Version() != profile.factVersion || !hasMinimum || !hasMaximum || minimum.Value().Canonical() != "2" || maximum.Value().Canonical() != "9" || minimum.Loc() != namedGroupChoiceLoc(t, root, `value="2"`) || maximum.Loc() != namedGroupChoiceLoc(t, root, `value="9"`) {
					t.Fatalf("named integer facets = %v", ref)
				}
				word := groupLocalElement(t, terms[1], mustTestQName(t, "urn:choice-local", "word"), "1/1", namedGroupChoiceLoc(t, root, `<xs:element name="word"`))
				wordRef, ok := word.TypeReference()
				if !ok || !reflect.DeepEqual(wordRef.StringEnumerationFacets().Values(), []string{"one", "two"}) || !reflect.DeepEqual(wordRef.StringEnumerationFacets().Locations(), []Loc{namedGroupChoiceLoc(t, root, `value="one"`), namedGroupChoiceLoc(t, root, `value="two"`)}) {
					t.Fatalf("named string facets = %v", wordRef)
				}
				bounds.lower.value.value.SetInt64(0)
				values := wordRef.StringEnumerationFacets().Values()
				values[0] = "changed"
				freshBounds, _ := ref.IntegerBounds()
				freshMin, _ := freshBounds.MinInclusiveFacet()
				if freshMin.Value().Canonical() != "2" || wordRef.StringEnumerationFacets().Values()[0] != "one" {
					t.Fatal("facet copies mutated completed local")
				}
			})
		}
	}
}

func TestNamedGroupChoiceTypedLocalExcludedFamilies(t *testing.T) { //nolint:gocognit // One policy/shape matrix enforces the pinned family exclusion.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, placement := range []string{"direct", "nested"} {
			for _, kind := range []string{"boolean", "decimal", "language", "anyURI", "NCName"} {
				for _, named := range []bool{false, true} {
					for _, zero := range []bool{false, true} {
						typeName := "xs:" + kind
						declarations := ""
						if named {
							typeName = "g:Named" + kind
							declarations = `<xs:simpleType name="Named` + kind + `"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`
						}
						occurrence := ""
						if zero {
							occurrence = ` minOccurs="0" maxOccurs="0"`
						}
						leaf := `<xs:element name="v" type="` + typeName + `"` + occurrence + `/>`
						root := namedGroupChoiceLocalRoot(profile.version, placement, leaf, declarations)
						t.Run(profile.name+"/"+placement+"/"+kind+"/"+typeName+"/"+occurrence, func(t *testing.T) {
							schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
							assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, namedGroupChoiceLoc(t, root, `type="`+typeName+`"`), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
						})
					}
				}
			}
		}
	}
}

func TestNamedGroupChoiceTypedLocalSameNameBoundaries(t *testing.T) { //nolint:gocognit // EDC and attribution are checked across both choices and deterministic sequences.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct {
			name, placement, leaf, marker, first, code, spec string
			class                                            FailureClass
			cause                                            error
		}{
			{"different choice types", "direct", `<xs:element name="v" type="xs:string"/><xs:element name="v" type="xs:integer"/>`, `<xs:element name="v" type="xs:integer"`, `<xs:element name="v" type="xs:string"`, diagnosticSchemaGroupElementConsistencyCode, schemaGroupElementConsistencySpecRef(profile.factVersion), FailureInvalid, errSchemaGroupElementConsistency},
			{"same choice type", "direct", `<xs:element name="v" type="xs:integer"/><xs:element name="v" type="xs:integer"/>`, `<xs:element name="v" type="xs:integer"`, `<xs:element name="v" type="xs:integer"`, UnsupportedSchemaSyntaxCode, schemaGroupNonAmbiguousSpecRef(profile.factVersion), FailureUnsupported, ErrUnsupported},
			{"optional nested first", "nested", `<xs:element name="v" type="xs:integer" minOccurs="0"/><xs:element name="v" type="xs:integer"/>`, `<xs:element name="v" type="xs:integer"/>`, `<xs:element name="v" type="xs:integer" minOccurs="0"`, UnsupportedSchemaSyntaxCode, schemaGroupNonAmbiguousSpecRef(profile.factVersion), FailureUnsupported, ErrUnsupported},
			{"different nested types", "nested", `<xs:element name="v" type="xs:integer"/><xs:element name="v" type="xs:string"/>`, `<xs:element name="v" type="xs:string"`, `<xs:element name="v" type="xs:integer"`, diagnosticSchemaGroupElementConsistencyCode, schemaGroupElementConsistencySpecRef(profile.factVersion), FailureInvalid, errSchemaGroupElementConsistency},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedGroupChoiceLocalRoot(profile.version, test.placement, test.leaf, "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				primary := namedGroupChoiceLoc(t, root, test.marker)
				if test.marker == test.first {
					primary = namedGroupLastLoc(t, root, test.marker)
				}
				assertNamedGroupLocalFailure(t, schema, err, test.code, test.class, primary, []Loc{namedGroupChoiceLoc(t, root, test.first)}, test.spec, test.cause)
			})
		}
		for _, placement := range []string{"nested", "sequence"} {
			t.Run(profile.name+"/deterministic "+placement, func(t *testing.T) {
				leaf := `<xs:element name="v" type="xs:integer"/><xs:element name="v" type="xs:integer" minOccurs="0"/>`
				root := namedGroupChoiceLocalRoot(profile.version, placement, leaf, "")
				if placement == "sequence" {
					root = namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, leaf, "")
				}
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				var terms []Particle
				if placement == "nested" {
					choice := namedGroupChoiceLocal(t, schema, "Outer")
					sequence, ok := choice.Alternatives()[0].(SequenceParticle)
					if !ok {
						t.Fatalf("nested term = %T", choice.Alternatives()[0])
					}
					terms = sequence.Particles()
				}
				if placement == "sequence" {
					terms = groupLocalSequence(t, namedSequenceGroup(t, schema, "urn:group-local", "Outer")).Particles()
				}
				if len(terms) != 2 {
					t.Fatalf("deterministic repeated name terms = %d", len(terms))
				}
			})
		}
		t.Run(profile.name+"/repeated nested sequence needs attribution", func(t *testing.T) {
			root := namedGroupChoiceLocalRoot(profile.version, "nested", `<xs:element name="v" type="xs:integer"/><xs:element name="v" type="xs:integer" minOccurs="0"/>`, "")
			root = strings.Replace(root, `<xs:sequence>`, `<xs:sequence maxOccurs="2">`, 1)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, namedGroupChoiceLoc(t, root, `<xs:element name="v" type="xs:integer" minOccurs="0"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:element name="v" type="xs:integer"/>`)}, schemaGroupNonAmbiguousSpecRef(profile.factVersion), ErrUnsupported)
		})
	}
}

func TestNamedGroupChoiceTypedLocalAlternateTypeExits(t *testing.T) { //nolint:gocognit // Each exit shares the pre-omission type boundary and exact diagnostic contract.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, placement := range []string{"direct", "nested"} {
			for _, test := range []struct {
				name, leaf, declarations, marker, related, code, spec string
				class                                                 FailureClass
				cause                                                 error
			}{
				{"missing", `<xs:element name="v" type="g:Missing" minOccurs="0" maxOccurs="0"/>`, "", `type="g:Missing"`, "", diagnosticSchemaElementTypeUnresolvedCode, schemaElementTypeSpecRef(profile.factVersion), FailureInvalid, errSchemaElementTypeUnresolved},
				{"wrong kind", `<xs:element name="v" type="g:Wrong" minOccurs="0" maxOccurs="0"/>`, `<xs:element name="Wrong" type="xs:integer"/>`, `type="g:Wrong"`, `<xs:element name="Wrong"`, diagnosticSchemaElementTypeWrongKindCode, schemaElementTypeSpecRef(profile.factVersion), FailureInvalid, errSchemaElementTypeWrongKind},
				{"final restriction", `<xs:element name="v" type="g:Child" minOccurs="0" maxOccurs="0"/>`, `<xs:simpleType name="Child"><xs:restriction base="g:Parent"/></xs:simpleType><xs:simpleType name="Parent" final="restriction"><xs:restriction base="xs:integer"/></xs:simpleType>`, `base="g:Parent"`, `final="restriction"`, diagnosticSchemaSimpleTypeBaseCode, schemaSimpleTypeRestrictionSpecRef(profile.factVersion), FailureInvalid, errSchemaSimpleTypeInvalidDerivation},
				{"invalid inherited bound", `<xs:element name="v" type="g:Bad" minOccurs="0" maxOccurs="0"/>`, `<xs:simpleType name="Bad"><xs:restriction base="xs:integer"><xs:minInclusive value="bad"/></xs:restriction></xs:simpleType>`, `value="bad"`, "", InvalidBoundCode, boundSpecRef(profile.factVersion, BoundMinInclusive, boundDefinitionRule), FailureInvalid, errInvalidBoundValue},
				{"unsupported named variety", `<xs:element name="v" type="g:List" minOccurs="0" maxOccurs="0"/>`, `<xs:simpleType name="List"><xs:list itemType="xs:integer"/></xs:simpleType>`, `type="g:List"`, "", UnsupportedSchemaSyntaxCode, schemaSyntaxSpecRefForVersion(profile.factVersion), FailureUnsupported, ErrUnsupported},
				{"inline typed exclusion", `<xs:element name="v" minOccurs="0" maxOccurs="0"><xs:simpleType><xs:restriction base="xs:integer"/></xs:simpleType></xs:element>`, "", `<xs:simpleType>`, "", UnsupportedSchemaSyntaxCode, schemaSyntaxSpecRefForVersion(profile.factVersion), FailureUnsupported, ErrUnsupported},
				{"inline invalid before exclusion", `<xs:element name="v" minOccurs="0" maxOccurs="0"><xs:simpleType><xs:restriction base="xs:integer"><xs:minInclusive value="bad"/></xs:restriction></xs:simpleType></xs:element>`, "", `value="bad"`, "", InvalidBoundCode, boundSpecRef(profile.factVersion, BoundMinInclusive, boundDefinitionRule), FailureInvalid, errInvalidBoundValue},
				{"untyped exclusion", `<xs:element name="v"/>`, "", `<xs:element name="v"`, "", UnsupportedSchemaSyntaxCode, schemaSyntaxSpecRefForVersion(profile.factVersion), FailureUnsupported, ErrUnsupported},
				{"unavailable default", `<xs:element name="v" type="xs:integer" default="2" minOccurs="0" maxOccurs="0"/>`, "", `default="2"`, "", UnsupportedSchemaSyntaxCode, schemaSyntaxSpecRefForVersion(profile.factVersion), FailureUnsupported, ErrUnsupported},
			} {
				t.Run(profile.name+"/"+placement+"/"+test.name, func(t *testing.T) {
					root := namedGroupChoiceLocalRoot(profile.version, placement, test.leaf, test.declarations)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					var related []Loc
					if test.related != "" {
						related = []Loc{namedGroupChoiceLoc(t, root, test.related)}
					}
					assertNamedGroupLocalFailure(t, schema, err, test.code, test.class, namedGroupChoiceLoc(t, root, test.marker), related, test.spec, test.cause)
				})
			}
			for _, test := range []struct {
				name, leaf, marker, code, spec string
				cause                          error
				related                        []string
			}{
				{"reversed range", `<xs:element name="v" type="xs:integer" minOccurs="2" maxOccurs="1"/>`, `<xs:element name="v"`, invalidSchemaCompositionCode, schemaParticleCorrectSpecRef(profile.factVersion), errParticleOccurrenceMinimumExceedsMaximum, []string{`minOccurs="2"`, `maxOccurs="1"`}},
				{"bad lexical bound before missing type", `<xs:element name="v" type="g:Missing" minOccurs="bad" maxOccurs="0"/>`, `minOccurs="bad"`, invalidSchemaCompositionCode, schemaParticleOccurrenceDatatypeSpecRef(profile.factVersion), nil, nil},
				{"malformed type QName", `<xs:element name="v" type="g:Bad:Name" minOccurs="0" maxOccurs="0"/>`, `type="g:Bad:Name"`, invalidSchemaConditionalCode, schemaGroupParticleSpecRef(profile.factVersion), nil, nil},
			} {
				t.Run(profile.name+"/"+placement+"/"+test.name, func(t *testing.T) {
					root := namedGroupChoiceLocalRoot(profile.version, placement, test.leaf, "")
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					var related []Loc
					for _, marker := range test.related {
						related = append(related, namedGroupChoiceLoc(t, root, marker))
					}
					assertNamedGroupLocalFailure(t, schema, err, test.code, FailureInvalid, namedGroupChoiceLoc(t, root, test.marker), related, test.spec, test.cause)
					if test.name == "bad lexical bound before missing type" && requireDiagnostic(t, err).Unwrap() == nil {
						t.Fatal("lexical diagnostic lost its cause")
					}
				})
			}
		}
	}
}

func TestNamedGroupChoiceTypedLocalReferenceExits(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, placement := range []string{"direct", "nested"} {
			for _, test := range []struct {
				name, reference, declarations, marker, related, code, spec string
				cause                                                      error
			}{
				{"missing element", `<xs:element ref="g:Missing" minOccurs="0" maxOccurs="0"/>`, "", `ref="g:Missing"`, "", diagnosticSchemaElementReferenceUnresolvedCode, schemaElementReferenceSpecRef(profile.factVersion), errSchemaElementReferenceUnresolved},
				{"wrong element kind", `<xs:element ref="g:Wrong" minOccurs="0" maxOccurs="0"/>`, `<xs:group name="Wrong"><xs:sequence/></xs:group>`, `ref="g:Wrong"`, `<xs:group name="Wrong"`, diagnosticSchemaElementReferenceWrongKindCode, schemaElementReferenceSpecRef(profile.factVersion), errSchemaElementReferenceWrongKind},
				{"missing group", `<xs:group ref="g:Missing" minOccurs="0" maxOccurs="0"/>`, "", `ref="g:Missing"`, "", diagnosticSchemaModelGroupReferenceUnresolvedCode, schemaModelGroupReferenceSpecRef(profile.factVersion), errSchemaModelGroupReferenceUnresolved},
				{"wrong group kind", `<xs:group ref="g:Wrong" minOccurs="0" maxOccurs="0"/>`, `<xs:element name="Wrong" type="xs:integer"/>`, `ref="g:Wrong"`, `<xs:element name="Wrong"`, diagnosticSchemaModelGroupReferenceWrongKindCode, schemaModelGroupReferenceSpecRef(profile.factVersion), errSchemaModelGroupReferenceWrongKind},
				{"self cycle", `<xs:group ref="g:Outer" minOccurs="0" maxOccurs="0"/>`, "", `ref="g:Outer"`, `<xs:group name="Outer"`, diagnosticSchemaModelGroupReferenceCycleCode, map[XSDVersion]string{XSDVersion10: "xsd10-structures#mg-props-correct", XSDVersion11: "xsd11-structures#mg-props-correct"}[profile.factVersion], errSchemaModelGroupReferenceCycle},
			} {
				t.Run(profile.name+"/"+placement+"/"+test.name, func(t *testing.T) {
					root := namedGroupChoiceLocalRoot(profile.version, placement, `<xs:element name="v" type="xs:integer"/>`+test.reference, test.declarations)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					var related []Loc
					if test.related != "" {
						related = []Loc{namedGroupChoiceLoc(t, root, test.related)}
					}
					assertNamedGroupLocalFailure(t, schema, err, test.code, FailureInvalid, namedGroupChoiceLoc(t, root, test.marker), related, test.spec, test.cause)
				})
			}
		}
	}
}

func TestNamedGroupChoiceTypedLocalGraphProvenance(t *testing.T) { //nolint:gocognit // Each graph checks the same public type identity, source, and lexical order contract.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, placement := range []string{"direct", "nested"} {
			for _, graph := range []string{"forward", "include", "import", "chameleon"} {
				t.Run(profile.name+"/"+placement+"/"+graph, func(t *testing.T) {
					typeName := "g:Named"
					typeNamespace := "urn:choice-local"
					ownerSource, typeSource := SourceID("root.xsd"), SourceID("root.xsd")
					local := `<xs:element name="v" type="` + typeName + `"/>`
					model := `<xs:choice>` + local + `</xs:choice>`
					if placement == "nested" {
						model = `<xs:choice><xs:sequence>` + local + `</xs:sequence></xs:choice>`
					}
					typeDecl := `<xs:simpleType name="Named"><xs:restriction base="xs:integer"><xs:minInclusive value="2"/></xs:restriction></xs:simpleType>`
					root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:choice-local" targetNamespace="urn:choice-local" version="` + profile.version + `" elementFormDefault="qualified">`
					fixtures := map[string]discoveryFixture{}
					switch graph {
					case "forward":
						root += `<xs:group name="Outer">` + model + `</xs:group>` + typeDecl
					case "include":
						root += `<xs:include schemaLocation="child.xsd"/>` + typeDecl
						ownerSource = "child.xsd"
						fixtures["child.xsd"] = discoveryFixture{id: "child.xsd", contents: `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:choice-local" targetNamespace="urn:choice-local" version="` + profile.version + `" elementFormDefault="qualified"><xs:group name="Outer">` + model + `</xs:group></xs:schema>`}
					case "import":
						root = strings.Replace(root, `xmlns:g="urn:choice-local"`, `xmlns:g="urn:choice-local" xmlns:o="urn:other"`, 1)
						root += `<xs:import namespace="urn:other" schemaLocation="other.xsd"/><xs:group name="Outer">` + strings.Replace(model, typeName, "o:Named", 1) + `</xs:group>`
						typeSource, typeNamespace = "other.xsd", "urn:other"
						fixtures["other.xsd"] = discoveryFixture{id: "other.xsd", contents: `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:other" version="` + profile.version + `">` + typeDecl + `</xs:schema>`}
					case "chameleon":
						root += `<xs:include schemaLocation="child.xsd"/>` + typeDecl
						ownerSource = "child.xsd"
						fixtures["child.xsd"] = discoveryFixture{id: "child.xsd", contents: `<xs:schema xmlns:xs="` + testXSDNamespace + `" version="` + profile.version + `" elementFormDefault="qualified"><xs:group name="Outer">` + strings.Replace(model, typeName, "Named", 1) + `</xs:group></xs:schema>`}
					}
					root += `</xs:schema>`
					var first []Component
					for repeat := 0; repeat < 2; repeat++ {
						schema, err := discoverTestSchemaWithPolicy(t, root, fixtures, profile.policy)
						if err != nil {
							t.Fatal(err)
						}
						if repeat == 0 {
							first = schema.Components()
						}
						if !reflect.DeepEqual(first, schema.Components()) {
							t.Fatal("graph component order changed")
						}
						choice := namedGroupChoiceLocal(t, schema, "Outer")
						terms := choice.Alternatives()
						if placement == "nested" {
							sequence, ok := terms[0].(SequenceParticle)
							if !ok {
								t.Fatalf("nested graph term = %T", terms[0])
							}
							terms = sequence.Particles()
						}
						if len(terms) != 1 {
							t.Fatalf("graph terms = %d", len(terms))
						}
						owner := namedSequenceGroup(t, schema, "urn:choice-local", "Outer")
						if owner.ID().Source() != ownerSource {
							t.Fatalf("owner source = %s", owner.ID().Source())
						}
						ownerXML := root
						if ownerSource == "child.xsd" {
							ownerXML = fixtures["child.xsd"].contents
						}
						element, ok := terms[0].(ElementParticle)
						if !ok || element.Loc() != allParticleTestTokenLoc(t, ownerSource, ownerXML, `<xs:element name="v"`, 1) {
							t.Fatalf("local source location = %T/%s", terms[0], element.Loc())
						}
						ref, ok := element.TypeReference()
						id, hasID := element.TypeID()
						want := mustTestQName(t, typeNamespace, "Named")
						if !ok || !ref.IsNamed() || ref.Name() != want || element.DeclaredType() != want || !hasID || id.Source() != typeSource || id != componentIDForName(t, schema, want) {
							t.Fatalf("resolved graph type = %v/%v", ref, id)
						}
						written := `type="g:Named"`
						if graph == "import" {
							written = `type="o:Named"`
						}
						if graph == "chameleon" {
							written = `type="Named"`
						}
						if ref.Loc() != allParticleTestTokenLoc(t, ownerSource, ownerXML, written, 1) {
							t.Fatalf("type source location = %s", ref.Loc())
						}
					}
				})
			}
		}
	}
}

func TestNamedGroupChoiceTypedLocalNamespacePolicy(t *testing.T) { //nolint:gocognit // The new placements share existing local namespace and edition gates.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, placement := range []string{"direct", "nested"} {
			t.Run(profile.name+"/"+placement+"/form", func(t *testing.T) {
				leaf := `<xs:element name="unqualified" type="xs:string" form="unqualified"/><xs:element name="qualified" type="xs:token" form="qualified"/>`
				root := namedGroupChoiceLocalRoot(profile.version, placement, leaf, "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				choice := namedGroupChoiceLocal(t, schema, "Outer")
				terms := choice.Alternatives()
				if placement == "nested" {
					sequence, ok := terms[0].(SequenceParticle)
					if !ok {
						t.Fatalf("nested term = %T", terms[0])
					}
					terms = sequence.Particles()
				}
				if len(terms) != 2 {
					t.Fatalf("namespace terms = %d", len(terms))
				}
				groupLocalElement(t, terms[0], mustTestQName(t, "", "unqualified"), "1/1", namedGroupChoiceLoc(t, root, `<xs:element name="unqualified"`))
				groupLocalElement(t, terms[1], mustTestQName(t, "urn:choice-local", "qualified"), "1/1", namedGroupChoiceLoc(t, root, `<xs:element name="qualified"`))
			})
			t.Run(profile.name+"/"+placement+"/target namespace under zero", func(t *testing.T) {
				leaf := `<xs:element name="v" type="xs:int" targetNamespace="urn:other" minOccurs="0" maxOccurs="0"/>`
				root := namedGroupChoiceLocalRoot(profile.version, placement, leaf, "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				loc := namedGroupChoiceLoc(t, root, `targetNamespace="urn:other"`)
				if profile.policy == Strict10 {
					assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, loc, nil, schemaSyntaxSpecRefForVersion(XSDVersion11), errLanguagePolicyMismatch)
					return
				}
				assertNamedGroupLocalFailure(t, schema, err, invalidSchemaCompositionCode, FailureInvalid, loc, []Loc{namedGroupChoiceLoc(t, root, `targetNamespace="urn:choice-local"`)}, schemaElementTargetNamespaceXSD11SpecRef, errSchemaElementTargetNamespace)
			})
		}
	}
}

func TestNamedGroupChoiceTypedLocalOwnerExclusions(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, owner := range []string{"named", "inline"} {
			t.Run(profile.name+"/"+owner, func(t *testing.T) {
				body := `<xs:complexType name="Owner"><xs:choice><xs:sequence><xs:element name="v" type="xs:int"/></xs:sequence></xs:choice></xs:complexType>`
				if owner == "inline" {
					body = `<xs:element name="root"><xs:complexType><xs:choice><xs:sequence><xs:element name="v" type="xs:int"/></xs:sequence></xs:choice></xs:complexType></xs:element>`
				}
				root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:choice-local" version="` + profile.version + `">` + body + `</xs:schema>`
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, namedGroupChoiceLoc(t, root, `<xs:sequence><xs:element`), nil, schemaSyntaxSpecRefForVersion(XSDVersion10), ErrUnsupported)
			})
		}
	}
}

func TestNamedGroupChoiceTypedLocalGraphFailures(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, placement := range []string{"direct", "nested"} {
			t.Run(profile.name+"/"+placement+"/invisible type under zero", func(t *testing.T) {
				root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:h="urn:hidden" targetNamespace="urn:choice-local" version="` + profile.version + `"><xs:include schemaLocation="bridge.xsd"/><xs:group name="Outer"><xs:choice>`
				leaf := `<xs:element name="v" type="h:Hidden" minOccurs="0" maxOccurs="0"/>`
				if placement == "nested" {
					leaf = `<xs:sequence>` + leaf + `</xs:sequence>`
				}
				root += leaf + `</xs:choice></xs:group></xs:schema>`
				hidden := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:hidden"><xs:simpleType name="Hidden"><xs:restriction base="xs:integer"/></xs:simpleType></xs:schema>`
				fixtures := map[string]discoveryFixture{
					"bridge.xsd": {id: "bridge.xsd", contents: `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:choice-local"><xs:import namespace="urn:hidden" schemaLocation="hidden.xsd"/></xs:schema>`},
					"hidden.xsd": {id: "hidden.xsd", contents: hidden},
				}
				schema, err := discoverTestSchemaWithPolicy(t, root, fixtures, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaElementTypeUnresolvedCode, FailureInvalid, namedGroupChoiceLoc(t, root, `type="h:Hidden"`), []Loc{allParticleTestTokenLoc(t, "hidden.xsd", hidden, `<xs:simpleType name="Hidden"`, 1)}, schemaElementTypeSpecRef(profile.factVersion), errSchemaElementTypeUnresolved)
			})
			t.Run(profile.name+"/"+placement+"/duplicate before ambiguous type", func(t *testing.T) {
				root := namedGroupChoiceLocalRoot(profile.version, placement, `<xs:element name="v" type="g:Same"/>`, `<xs:simpleType name="Same"><xs:restriction base="xs:string"/></xs:simpleType><xs:simpleType name="Same"><xs:restriction base="xs:token"/></xs:simpleType>`)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaGlobalDuplicateCode, FailureInvalid, namedGroupLastLoc(t, root, `<xs:simpleType name="Same"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:simpleType name="Same"`)}, schemaGlobalDuplicateSpecRef(profile.factVersion), errSchemaGlobalDeclarationDuplicate)
			})
			t.Run(profile.name+"/"+placement+"/indirect inconsistent type", func(t *testing.T) {
				root := namedGroupChoiceLocalRoot(profile.version, placement, `<xs:element name="v" type="xs:integer"/><xs:group ref="g:Target"/>`, `<xs:group name="Target"><xs:sequence><xs:element name="v" type="xs:string"/></xs:sequence></xs:group>`)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaGroupElementConsistencyCode, FailureInvalid, namedGroupChoiceLoc(t, root, `ref="g:Target"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:element name="v" type="xs:integer"`)}, schemaGroupElementConsistencySpecRef(profile.factVersion), errSchemaGroupElementConsistency)
			})
			t.Run(profile.name+"/"+placement+"/indirect same type attribution", func(t *testing.T) {
				root := namedGroupChoiceLocalRoot(profile.version, placement, `<xs:element name="v" type="xs:integer"/><xs:group ref="g:Target"/>`, `<xs:group name="Target"><xs:sequence><xs:element name="v" type="xs:integer"/></xs:sequence></xs:group>`)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, namedGroupChoiceLoc(t, root, `ref="g:Target"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:element name="v" type="xs:integer"`)}, schemaGroupNonAmbiguousSpecRef(profile.factVersion), ErrUnsupported)
			})
			t.Run(profile.name+"/"+placement+"/inline global reference type consistency", func(t *testing.T) {
				root := namedGroupChoiceLocalRoot(profile.version, placement, `<xs:element name="v" type="xs:integer"/><xs:element ref="g:v"/>`, `<xs:element name="v"><xs:simpleType><xs:restriction base="xs:integer"/></xs:simpleType></xs:element>`)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaGroupElementConsistencyCode, FailureInvalid, namedGroupChoiceLoc(t, root, `ref="g:v"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:element name="v" type="xs:integer"`)}, schemaGroupElementConsistencySpecRef(profile.factVersion), errSchemaGroupElementConsistency)
			})
		}
	}
}
