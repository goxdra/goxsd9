package goxsd9

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

const namedGroupBooleanDecimalTypes = `<xs:simpleType name="BaseFlag"><xs:restriction base="xs:boolean"/></xs:simpleType>
<xs:simpleType name="Flag"><xs:restriction base="g:BaseFlag"/></xs:simpleType>
<xs:simpleType name="BaseAmount"><xs:restriction base="xs:decimal"><xs:totalDigits value="5"/><xs:fractionDigits value="2"/><xs:minInclusive value="1.20"/><xs:maxExclusive value="9.50"/><xs:enumeration value="2.30"/><xs:enumeration value="3.40"/></xs:restriction></xs:simpleType>
<xs:simpleType name="Amount"><xs:restriction base="g:BaseAmount"><xs:totalDigits value="4"/><xs:minExclusive value="2.00"/><xs:maxInclusive value="8.00"/><xs:enumeration value="2.30"/></xs:restriction></xs:simpleType>`

func TestNamedGroupBooleanDecimalPublicFacts(t *testing.T) { //nolint:gocognit,funlen // One query contract covers both placements, policies, provenance, and copies.
	terms := `<xs:element name="flag" type="xs:boolean" minOccurs="0" maxOccurs="unbounded"/>
<xs:element name="amount" type="xs:decimal" minOccurs="3" maxOccurs="18446744073709551616"/>
<xs:choice minOccurs="2" maxOccurs="5"><xs:element name="namedFlag" type="g:Flag"/><xs:element name="namedAmount" type="g:Amount" minOccurs="0" maxOccurs="4"/></xs:choice>`
	for _, profile := range nestedGroupChoiceProfiles {
		t.Run(profile.name, func(t *testing.T) {
			root := namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, terms, namedGroupBooleanDecimalTypes)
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
					t.Fatal("repeated parse changed ordered component facts")
				}
				walked := make([]ComponentID, 0, len(first))
				if err := schema.Walk(func(component Component) error { walked = append(walked, component.ID()); return nil }); err != nil {
					t.Fatal(err)
				}
				for index, component := range first {
					if index >= len(walked) || walked[index] != component.ID() {
						t.Fatalf("walk order %d = %v, want %v", index, walked, component.ID())
					}
				}
				if len(walked) != len(first) {
					t.Fatalf("walk length = %d, want %d", len(walked), len(first))
				}
				group := namedSequenceGroup(t, schema, "urn:group-local", "Outer")
				sequence := groupLocalSequence(t, group)
				parts := sequence.Particles()
				if len(parts) != 3 || sequence.Loc() != namedGroupChoiceLoc(t, root, `<xs:sequence>`) {
					t.Fatalf("sequence = %v at %s", parts, sequence.Loc())
				}
				flag := groupLocalElement(t, parts[0], mustTestQName(t, "urn:group-local", "flag"), "0/unbounded", namedGroupChoiceLoc(t, root, `<xs:element name="flag"`))
				amount := groupLocalElement(t, parts[1], mustTestQName(t, "urn:group-local", "amount"), "3/18446744073709551616", namedGroupChoiceLoc(t, root, `<xs:element name="amount"`))
				choice, ok := parts[2].(ChoiceParticle)
				if !ok || choice.Loc() != namedGroupChoiceLoc(t, root, `<xs:choice minOccurs="2"`) || choice.Occurrences().String() != "2/5" || len(choice.Alternatives()) != 2 {
					t.Fatalf("choice = %T %v", parts[2], parts[2])
				}
				namedFlag := groupLocalElement(t, choice.Alternatives()[0], mustTestQName(t, "urn:group-local", "namedFlag"), "1/1", namedGroupChoiceLoc(t, root, `<xs:element name="namedFlag"`))
				namedAmount := groupLocalElement(t, choice.Alternatives()[1], mustTestQName(t, "urn:group-local", "namedAmount"), "0/4", namedGroupChoiceLoc(t, root, `<xs:element name="namedAmount"`))
				for _, test := range []struct {
					particle ElementParticle
					typeName QName
					marker   string
					named    bool
				}{
					{flag, mustTestQName(t, testXSDNamespace, "boolean"), `type="xs:boolean"`, false},
					{amount, mustTestQName(t, testXSDNamespace, "decimal"), `type="xs:decimal"`, false},
					{namedFlag, mustTestQName(t, "urn:group-local", "Flag"), `type="g:Flag"`, true},
					{namedAmount, mustTestQName(t, "urn:group-local", "Amount"), `type="g:Amount"`, true},
				} {
					reference, present := test.particle.TypeReference()
					id, hasID := test.particle.TypeID()
					refID, hasRefID := reference.ComponentID()
					if !present || reference.Name() != test.typeName || test.particle.DeclaredType() != test.typeName || reference.Loc() != namedGroupChoiceLoc(t, root, test.marker) || reference.Variety() != SimpleTypeVarietyAtomicRestriction || hasID != test.named || hasRefID != test.named || reference.IsNamed() != test.named || reference.IsBuiltin() == test.named {
						t.Fatalf("local type = %s/%#v/%v/%v", test.particle.DeclaredType(), reference, id, refID)
					}
					if test.named && (id != componentIDForName(t, schema, test.typeName) || refID != id) {
						t.Fatalf("named type IDs = %v/%v", id, refID)
					}
				}
				flagDef := namedGroupScalarDefinition(t, schema, "Flag")
				if !flagDef.IsBoolean() || flagDef.Base() != mustTestQName(t, "urn:group-local", "BaseFlag") || flagDef.BaseLoc() != namedGroupChoiceLoc(t, root, `base="g:BaseFlag"`) {
					t.Fatalf("derived Boolean facts = %s/%s", flagDef.Base(), flagDef.BaseLoc())
				}
				base := namedGroupScalarDefinition(t, schema, "BaseAmount")
				derived := namedGroupScalarDefinition(t, schema, "Amount")
				if derived.Base() != base.Name() || derived.BaseLoc() != namedGroupChoiceLoc(t, root, `base="g:BaseAmount"`) || derived.DigitFacets().Version() != profile.factVersion {
					t.Fatalf("decimal derivation = %s/%s", derived.Base(), derived.BaseLoc())
				}
				assertNamedGroupDecimalFacets(t, root, profile.factVersion, base, derived)
				minimum := choice.Occurrences().Minimum()
				minimum.value.SetInt64(0)
				parts[0] = nil
				alternatives := choice.Alternatives()
				alternatives[0] = nil
				bounds, _ := derived.DecimalBounds()
				boundCopies := bounds.Bounds()
				boundCopies[0] = DecimalBoundFacet{}
				values := derived.DecimalEnumerationFacets().Values()
				values[0] = StrictDecimal{}
				if sequence.Particles()[0] == nil || choice.Alternatives()[0] == nil || choice.Occurrences().String() != "2/5" {
					t.Fatal("returned particle slices or bounds changed schema")
				}
				assertNamedGroupDecimalFacets(t, root, profile.factVersion, base, derived)
			}
		})
	}
}

func namedGroupScalarDefinition(t *testing.T, schema Schema, name string) SimpleTypeDefinition {
	t.Helper()
	components := schema.FindKind(ComponentKindSimpleTypeDefinition, mustTestQName(t, "urn:group-local", name))
	if len(components) != 1 {
		t.Fatalf("simple type %s components = %d, want 1", name, len(components))
	}
	definition, present := components[0].SimpleType()
	if !present {
		t.Fatalf("simple type %s has no definition", name)
	}
	return definition
}

func assertNamedGroupDecimalFacets(t *testing.T, root string, version XSDVersion, base, derived SimpleTypeDefinition) {
	t.Helper()
	baseDigits := base.DigitFacets()
	derivedDigits := derived.DigitFacets()
	total, hasTotal := derivedDigits.TotalDigits()
	fraction, hasFraction := derivedDigits.FractionDigits()
	fractionLoc, hasFractionLoc := derivedDigits.FractionDigitsLoc()
	if baseDigits.Kind() != DigitDatatypeDecimal || derivedDigits.Kind() != DigitDatatypeDecimal || !hasTotal || total.Canonical() != "4" || !hasFraction || fraction.Canonical() != "2" || !hasFractionLoc || fractionLoc != namedGroupChoiceLoc(t, root, `value="2"`) {
		t.Fatalf("effective decimal digits = %s/%s at %s", total.Canonical(), fraction.Canonical(), fractionLoc)
	}
	baseBounds, hasBaseBounds := base.DecimalBounds()
	derivedBounds, hasDerivedBounds := derived.DecimalBounds()
	baseMinimum, hasBaseMinimum := baseBounds.MinInclusiveFacet()
	baseMaximum, hasBaseMaximum := baseBounds.MaxExclusiveFacet()
	minimum, hasMinimum := derivedBounds.MinExclusiveFacet()
	maximum, hasMaximum := derivedBounds.MaxInclusiveFacet()
	if !hasBaseBounds || !hasDerivedBounds || baseBounds.Version() != version || derivedBounds.Version() != version || !hasBaseMinimum || baseMinimum.Value().Canonical() != "1.2" || baseMinimum.Loc() != namedGroupChoiceLoc(t, root, `value="1.20"`) || !hasBaseMaximum || baseMaximum.Value().Canonical() != "9.5" || baseMaximum.Loc() != namedGroupChoiceLoc(t, root, `value="9.50"`) || !hasMinimum || minimum.Value().Canonical() != "2.0" || minimum.Loc() != namedGroupChoiceLoc(t, root, `value="2.00"`) || !hasMaximum || maximum.Value().Canonical() != "8.0" || maximum.Loc() != namedGroupChoiceLoc(t, root, `value="8.00"`) {
		t.Fatalf("effective decimal bounds = %v / %v", baseBounds.Bounds(), derivedBounds.Bounds())
	}
	baseEnum := base.DecimalEnumerationFacets()
	derivedEnum := derived.DecimalEnumerationFacets()
	if baseEnum.Version() != version || derivedEnum.Version() != version || baseEnum.Len() != 2 || derivedEnum.Len() != 1 || derivedEnum.Values()[0].Canonical() != "2.3" || derivedEnum.Locations()[0] != namedGroupLastLoc(t, root, `<xs:enumeration value="2.30"`) {
		t.Fatalf("effective decimal enumeration = %v / %v at %v", baseEnum.Values(), derivedEnum.Values(), derivedEnum.Locations())
	}
}

func TestNamedGroupBooleanDecimalConsumers(t *testing.T) { //nolint:gocognit // Both consumers are checked for each admitted type and shape.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			for _, family := range []struct{ name, typeName, declaration string }{
				{"built Boolean", "xs:boolean", ""},
				{"named Boolean", "g:Flag", namedGroupBooleanDecimalTypes},
				{"built decimal", "xs:decimal", ""},
				{"named decimal", "g:Amount", namedGroupBooleanDecimalTypes},
			} {
				t.Run(profile.name+"/"+shape+"/"+family.name, func(t *testing.T) {
					terms := `<xs:element name="value" type="` + family.typeName + `"/>`
					if shape == "nested choice" {
						terms = `<xs:choice>` + terms + `</xs:choice>`
					}
					declarations := family.declaration + `<xs:complexType name="Owner"><xs:group ref="g:Outer"/></xs:complexType><xs:element name="root" type="g:Owner"/>`
					root := namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, terms, declarations)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					if err != nil {
						t.Fatal(err)
					}
					refLoc := namedGroupChoiceLoc(t, root, `ref="g:Outer"`)
					validationErr := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<root xmlns="urn:group-local"><value>true</value></root>`)))
					validation := requireDiagnostic(t, validationErr)
					if validation.Class() != FailureUnsupported || validation.Code() != UnsupportedInstanceValidationCode || validation.Loc() != refLoc || !errors.Is(validationErr, errInstanceModelGroupReference) {
						t.Fatalf("ValidateInstance = %s, want group ref at %s", validation, refLoc)
					}
					output, generationErr := GenerateGo(schema, "generated")
					generation := requireDiagnostic(t, generationErr)
					if output != nil || generation.Class() != FailureUnsupported || generation.Code() != diagnosticCodegenUnsupported || generation.Loc() != refLoc || !errors.Is(generationErr, errCodegenDirectModelGroupReference) {
						t.Fatalf("GenerateGo = %q / %s, want no output and group ref at %s", output, generation, refLoc)
					}
				})
			}
		}
	}
}

func TestNamedGroupBooleanDecimalGraphProvenance(t *testing.T) { //nolint:gocognit // Same identity and source contract across the four supported graph routes.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, family := range []struct{ name, base, facet string }{
			{"Boolean", "boolean", ""},
			{"decimal", "decimal", `<xs:minInclusive value="1.25"/>`},
		} {
			for _, graph := range []string{"forward", "include", "import", "chameleon"} {
				for _, shape := range []string{"direct", "nested choice"} {
					t.Run(profile.name+"/"+family.name+"/"+graph+"/"+shape, func(t *testing.T) {
						leaf := `<xs:element name="value" type="g:Later"/>`
						if graph == "import" {
							leaf = `<xs:element name="value" type="o:Later"/>`
						}
						if graph == "chameleon" {
							leaf = `<xs:element name="value" type="Later"/>`
						}
						if shape == "nested choice" {
							leaf = `<xs:choice>` + leaf + `</xs:choice>`
						}
						typeXML := `<xs:simpleType name="Later"><xs:restriction base="xs:` + family.base + `">` + family.facet + `</xs:restriction></xs:simpleType>`
						groupXML := `<xs:group name="Outer"><xs:sequence>` + leaf + `</xs:sequence></xs:group>`
						prefix := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:group-local" xmlns:o="urn:other" targetNamespace="urn:group-local" elementFormDefault="qualified" version="` + profile.version + `">`
						root := prefix + groupXML + typeXML + `</xs:schema>`
						fixtures := map[string]discoveryFixture(nil)
						ownerSource, typeSource, typeNamespace, typeMarker := SourceID("root.xsd"), SourceID("root.xsd"), "urn:group-local", `type="g:Later"`
						ownerXML, typeDocument := root, root
						switch graph {
						case "include":
							root = prefix + `<xs:include schemaLocation="child.xsd"/>` + groupXML + `</xs:schema>`
							typeDocument = `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:group-local">` + typeXML + `</xs:schema>`
							fixtures = map[string]discoveryFixture{"child.xsd": {id: "child.xsd", contents: typeDocument}}
							typeSource, ownerXML = "child.xsd", root
						case "import":
							root = prefix + `<xs:import namespace="urn:other" schemaLocation="other.xsd"/>` + groupXML + `</xs:schema>`
							typeDocument = `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:other">` + typeXML + `</xs:schema>`
							fixtures = map[string]discoveryFixture{"other.xsd": {id: "other.xsd", contents: typeDocument}}
							typeSource, typeNamespace, ownerXML, typeMarker = "other.xsd", "urn:other", root, `type="o:Later"`
						case "chameleon":
							root = prefix + `<xs:include schemaLocation="child.xsd"/></xs:schema>`
							ownerXML = `<xs:schema xmlns:xs="` + testXSDNamespace + `" elementFormDefault="qualified">` + groupXML + typeXML + `</xs:schema>`
							typeDocument = ownerXML
							fixtures = map[string]discoveryFixture{"child.xsd": {id: "child.xsd", contents: ownerXML}}
							ownerSource, typeSource, typeMarker = "child.xsd", "child.xsd", `type="Later"`
						}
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
								t.Fatal("graph discovery order changed")
							}
							group := namedSequenceGroup(t, schema, "urn:group-local", "Outer")
							if group.ID().Source() != ownerSource {
								t.Fatalf("owner source = %s, want %s", group.ID().Source(), ownerSource)
							}
							term := groupLocalSequence(t, group).Particles()[0]
							if shape == "nested choice" {
								choice, ok := term.(ChoiceParticle)
								if !ok || len(choice.Alternatives()) != 1 {
									t.Fatalf("nested term = %T", term)
								}
								term = choice.Alternatives()[0]
							}
							local := groupLocalElement(t, term, mustTestQName(t, "urn:group-local", "value"), "1/1", allParticleTestTokenLoc(t, ownerSource, ownerXML, `<xs:element name="value"`, 1))
							reference, present := local.TypeReference()
							id, hasID := local.TypeID()
							wantID := componentIDForName(t, schema, mustTestQName(t, typeNamespace, "Later"))
							if !present || !hasID || id != wantID || wantID.Source() != typeSource || local.DeclaredType() != reference.Name() || reference.Loc() != allParticleTestTokenLoc(t, ownerSource, ownerXML, typeMarker, 1) || reference.VarietyLoc() != allParticleTestTokenLoc(t, typeSource, typeDocument, `<xs:restriction base="xs:`+family.base+`"`, 1) {
								t.Fatalf("graph type facts = %s/%v/%s", local.DeclaredType(), id, reference.VarietyLoc())
							}
						}
					})
				}
			}
		}
	}
}

func TestNamedGroupBooleanDecimalExcludedPlacements(t *testing.T) { //nolint:gocognit // Each valid excluded placement keeps its own located admission boundary.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, family := range []struct{ name, builtin, named, declaration string }{
			{"Boolean", "xs:boolean", "g:Flag", `<xs:simpleType name="Flag"><xs:restriction base="xs:boolean"/></xs:simpleType>`},
			{"decimal", "xs:decimal", "g:Amount", `<xs:simpleType name="Amount"><xs:restriction base="xs:decimal"/></xs:simpleType>`},
		} {
			for _, typeForm := range []struct{ name, typeName string }{{"built-in", family.builtin}, {"named", family.named}} {
				for _, placement := range []struct{ name, groupOpen, groupClose, marker string }{
					{"direct choice", `<xs:choice>`, `</xs:choice>`, `<xs:element name="value"`},
					{"nested sequence", `<xs:sequence><xs:sequence>`, `</xs:sequence></xs:sequence>`, `<xs:sequence><xs:sequence>`},
				} {
					t.Run(profile.name+"/"+family.name+"/"+typeForm.name+"/"+placement.name, func(t *testing.T) {
						root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:group-local" targetNamespace="urn:group-local" version="` + profile.version + `"><xs:group name="Outer">` + placement.groupOpen + `<xs:element name="value" type="` + typeForm.typeName + `"/>` + placement.groupClose + `</xs:group>` + family.declaration + `</xs:schema>`
						schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
						loc := namedGroupChoiceLoc(t, root, placement.marker)
						if placement.name == "nested sequence" {
							loc = namedGroupLastLoc(t, root, `<xs:sequence>`)
						}
						assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, loc, nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
					})
				}
			}
			for _, placement := range []string{"direct", "nested choice"} {
				t.Run(profile.name+"/"+family.name+"/inline/"+placement, func(t *testing.T) {
					leaf := `<xs:element name="value"><xs:simpleType><xs:restriction base="` + family.builtin + `"/></xs:simpleType></xs:element>`
					if placement == "nested choice" {
						leaf = `<xs:choice>` + leaf + `</xs:choice>`
					}
					root := namedGroupLocalRoot(profile.version, "", leaf, "")
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, namedGroupChoiceLoc(t, root, `<xs:simpleType>`), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
				})
			}
		}
	}
}

func TestNamedGroupBooleanDecimalConsistencyAndOmission(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct {
			name, terms, declarations, marker, related, code, spec string
			class                                                  FailureClass
			cause                                                  error
		}{
			{"direct different types", `<xs:element name="v" type="xs:boolean"/><xs:element name="v" type="xs:decimal"/>`, "", `<xs:element name="v" type="xs:decimal"`, `<xs:element name="v" type="xs:boolean"`, diagnosticSchemaGroupElementConsistencyCode, schemaGroupElementConsistencySpecRef(profile.factVersion), FailureInvalid, errSchemaGroupElementConsistency},
			{"nested different types", `<xs:element name="v" type="xs:boolean"/><xs:choice><xs:element name="v" type="xs:decimal"/></xs:choice>`, "", `<xs:element name="v" type="xs:decimal"`, `<xs:element name="v" type="xs:boolean"`, diagnosticSchemaGroupElementConsistencyCode, schemaGroupElementConsistencySpecRef(profile.factVersion), FailureInvalid, errSchemaGroupElementConsistency},
			{"group ref different types", `<xs:element name="v" type="xs:boolean"/><xs:group ref="g:Target"/>`, `<xs:group name="Target"><xs:sequence><xs:element name="v" type="xs:decimal"/></xs:sequence></xs:group>`, `ref="g:Target"`, `<xs:element name="v" type="xs:boolean"`, diagnosticSchemaGroupElementConsistencyCode, schemaGroupElementConsistencySpecRef(profile.factVersion), FailureInvalid, errSchemaGroupElementConsistency},
			{"same Boolean needs attribution", `<xs:choice><xs:element name="v" type="xs:boolean"/><xs:element name="v" type="xs:boolean" minOccurs="0"/></xs:choice>`, "", `<xs:element name="v" type="xs:boolean" minOccurs="0"`, `<xs:element name="v" type="xs:boolean"/>`, UnsupportedSchemaSyntaxCode, schemaGroupNonAmbiguousSpecRef(profile.factVersion), FailureUnsupported, nil},
			{"same decimal across group ref needs attribution", `<xs:element name="v" type="xs:decimal"/><xs:group ref="g:Target"/>`, `<xs:group name="Target"><xs:sequence><xs:element name="v" type="xs:decimal"/></xs:sequence></xs:group>`, `ref="g:Target"`, `<xs:element name="v" type="xs:decimal"`, UnsupportedSchemaSyntaxCode, schemaGroupNonAmbiguousSpecRef(profile.factVersion), FailureUnsupported, nil},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedGroupLocalRoot(profile.version, ` elementFormDefault="qualified"`, test.terms, test.declarations)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, test.code, test.class, namedGroupChoiceLoc(t, root, test.marker), []Loc{namedGroupChoiceLoc(t, root, test.related)}, test.spec, test.cause)
			})
		}
		t.Run(profile.name+"/omitted different type", func(t *testing.T) {
			root := namedGroupLocalRoot(profile.version, "", `<xs:element name="v" type="xs:boolean" minOccurs="0" maxOccurs="0"/><xs:element name="v" type="xs:decimal"/>`, "")
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			if err != nil {
				t.Fatal(err)
			}
			particles := groupLocalSequence(t, namedSequenceGroup(t, schema, "urn:group-local", "Outer")).Particles()
			if len(particles) != 1 {
				t.Fatalf("omitted Boolean term retained: %v", particles)
			}
			groupLocalElement(t, particles[0], mustTestQName(t, "", "v"), "1/1", namedGroupLastLoc(t, root, `<xs:element name="v"`))
		})
	}
}

func TestNamedGroupBooleanDecimalConsistencyBeforeUnsupported(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct {
			name, terms, declarations, later, first string
		}{
			{
				name:  "attribution before later conflict/direct",
				terms: `<xs:element name="v" type="xs:boolean"/><xs:element name="v" type="xs:boolean"/><xs:element name="v" type="xs:decimal"/>`,
				later: `<xs:element name="v" type="xs:decimal"`, first: `<xs:element name="v" type="xs:boolean"`,
			},
			{
				name:  "attribution before later conflict/nested choice",
				terms: `<xs:element name="v" type="xs:boolean"/><xs:choice><xs:element name="v" type="xs:boolean"/><xs:element name="v" type="xs:decimal"/></xs:choice>`,
				later: `<xs:element name="v" type="xs:decimal"`, first: `<xs:element name="v" type="xs:boolean"`,
			},
			{
				name:         "attribution before later conflict/group ref",
				terms:        `<xs:element name="v" type="xs:boolean"/><xs:group ref="g:Same"/><xs:element name="v" type="xs:decimal"/>`,
				declarations: `<xs:group name="Same"><xs:sequence><xs:element name="v" type="xs:boolean"/></xs:sequence></xs:group>`,
				later:        `<xs:element name="v" type="xs:decimal"`, first: `<xs:element name="v" type="xs:boolean"`,
			},
			{
				name:         "earlier group attribution before later group conflict",
				terms:        `<xs:element name="v" type="xs:boolean"/><xs:element name="v" type="xs:boolean"/>`,
				declarations: `<xs:group name="Later"><xs:sequence><xs:element name="w" type="xs:boolean"/><xs:element name="w" type="xs:decimal"/></xs:sequence></xs:group>`,
				later:        `<xs:element name="w" type="xs:decimal"`, first: `<xs:element name="w" type="xs:boolean"`,
			},
			{
				name:  "excluded scalar after conflict/direct",
				terms: `<xs:element name="v" type="xs:boolean"/><xs:element name="v" type="xs:decimal"/><xs:element name="x" type="xs:anyURI"/>`,
				later: `<xs:element name="v" type="xs:decimal"`, first: `<xs:element name="v" type="xs:boolean"`,
			},
			{
				name:  "excluded scalar after conflict/nested choice",
				terms: `<xs:element name="v" type="xs:boolean"/><xs:choice><xs:element name="v" type="xs:decimal"/><xs:element name="x" type="xs:anyURI"/></xs:choice>`,
				later: `<xs:element name="v" type="xs:decimal"`, first: `<xs:element name="v" type="xs:boolean"`,
			},
			{
				name:         "excluded scalar through group ref after conflict",
				terms:        `<xs:element name="v" type="xs:boolean"/><xs:element name="v" type="xs:decimal"/><xs:group ref="g:Excluded"/>`,
				declarations: `<xs:group name="Excluded"><xs:sequence><xs:element name="x" type="xs:anyURI"/></xs:sequence></xs:group>`,
				later:        `<xs:element name="v" type="xs:decimal"`, first: `<xs:element name="v" type="xs:boolean"`,
			},
			{
				name:  "independent conflict after interrupted support window",
				terms: `<xs:element name="x" type="xs:anyURI"/><xs:element ref="g:Missing"/><xs:element name="v" type="xs:boolean"/><xs:element name="v" type="xs:decimal"/>`,
				later: `<xs:element name="v" type="xs:decimal"`, first: `<xs:element name="v" type="xs:boolean"`,
			},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedGroupLocalRoot(profile.version, "", test.terms, test.declarations)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaGroupElementConsistencyCode, FailureInvalid,
					namedGroupChoiceLoc(t, root, test.later), []Loc{namedGroupChoiceLoc(t, root, test.first)},
					schemaGroupElementConsistencySpecRef(profile.factVersion), errSchemaGroupElementConsistency)
			})
		}
		t.Run(profile.name+"/omitted conflict leaves excluded scalar gate", func(t *testing.T) {
			root := namedGroupLocalRoot(profile.version, "", `<xs:element name="v" type="xs:boolean" minOccurs="0" maxOccurs="0"/><xs:element name="v" type="xs:decimal"/><xs:element name="x" type="xs:anyURI"/>`, "")
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported,
				namedGroupChoiceLoc(t, root, `type="xs:anyURI"`), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
		})
		t.Run(profile.name+"/unrelated later reference keeps excluded scalar gate", func(t *testing.T) {
			root := namedGroupLocalRoot(profile.version, "", `<xs:element name="x" type="xs:anyURI"/><xs:element ref="g:Missing"/>`, "")
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported,
				namedGroupChoiceLoc(t, root, `type="xs:anyURI"`), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
		})
	}
}

func TestNamedGroupBooleanDecimalFacetExitsBeforeZeroOmission(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			for _, test := range []struct {
				name, base, facets, marker, code, spec string
				class                                  FailureClass
				cause                                  error
			}{
				{"Boolean valid facet", "boolean", `<xs:enumeration value="true"/>`, `<xs:enumeration`, UnsupportedDatatypeFacetCode, schemaBooleanDatatypeSpecRef(profile.factVersion), FailureUnsupported, nil},
				{"Boolean malformed facet", "boolean", `<xs:enumeration value="maybe"/>`, `value="maybe"`, InvalidBooleanLexicalCode, strictBooleanSpecRef(profile.factVersion), FailureInvalid, nil},
				{"decimal valid excluded facet", "decimal", `<xs:pattern value="[0-9]+"/>`, `<xs:pattern`, UnsupportedDatatypeFacetCode, namedGroupDecimalFacetSpec(profile.factVersion), FailureUnsupported, nil},
				{"decimal malformed bound", "decimal", `<xs:minInclusive value="bad"/>`, `value="bad"`, InvalidBoundCode, boundSpecRef(profile.factVersion, BoundMinInclusive, boundDefinitionRule), FailureInvalid, errInvalidBoundValue},
				{"decimal invalid after excluded facet", "decimal", `<xs:pattern value="[0-9]+"/><xs:minInclusive value="bad"/>`, `value="bad"`, InvalidBoundCode, boundSpecRef(profile.factVersion, BoundMinInclusive, boundDefinitionRule), FailureInvalid, errInvalidBoundValue},
			} {
				t.Run(profile.name+"/"+shape+"/"+test.name, func(t *testing.T) {
					leaf := `<xs:element name="value" type="g:Selected" minOccurs="0" maxOccurs="0"/>`
					if shape == "nested choice" {
						leaf = `<xs:choice minOccurs="0" maxOccurs="0">` + leaf + `</xs:choice>`
					}
					declarations := `<xs:simpleType name="Selected"><xs:restriction base="xs:` + test.base + `">` + test.facets + `</xs:restriction></xs:simpleType>`
					root := namedGroupLocalRoot(profile.version, "", leaf, declarations)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertNamedGroupLocalFailure(t, schema, err, test.code, test.class, namedGroupChoiceLoc(t, root, test.marker), nil, test.spec, test.cause)
				})
			}
		}
	}
}

func namedGroupDecimalFacetSpec(version XSDVersion) string {
	if version == XSDVersion10 {
		return "xsd10-datatypes#decimal"
	}
	return "xsd11-datatypes#decimal"
}

func TestNamedGroupBooleanDecimalVarietyAndAllExclusions(t *testing.T) { //nolint:gocognit // Excluded varieties and all retain shape-specific diagnostics.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, family := range []string{"boolean", "decimal"} {
			for _, shape := range []string{"direct", "nested choice"} {
				for _, variety := range []struct{ name, model string }{
					{"list", `<xs:list itemType="xs:` + family + `"/>`},
					{"union", `<xs:union memberTypes="xs:` + family + ` xs:string"/>`},
				} {
					t.Run(profile.name+"/"+family+"/"+shape+"/"+variety.name, func(t *testing.T) {
						leaf := `<xs:element name="value" type="g:Selected"/>`
						if shape == "nested choice" {
							leaf = `<xs:choice>` + leaf + `</xs:choice>`
						}
						declarations := `<xs:simpleType name="Selected">` + variety.model + `</xs:simpleType>`
						root := namedGroupLocalRoot(profile.version, "", leaf, declarations)
						schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
						assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, namedGroupChoiceLoc(t, root, `type="g:Selected"`), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
					})
				}
			}
			for _, typeName := range []string{"xs:" + family, "g:Selected"} {
				t.Run(profile.name+"/"+family+"/all/"+typeName, func(t *testing.T) {
					declarations := `<xs:simpleType name="Selected"><xs:restriction base="xs:` + family + `"/></xs:simpleType>`
					root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:group-local" targetNamespace="urn:group-local" version="` + profile.version + `"><xs:group name="Outer"><xs:all><xs:element name="value" type="` + typeName + `"/></xs:all></xs:group>` + declarations + `</xs:schema>`
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, namedGroupChoiceLoc(t, root, `<xs:all>`), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
				})
			}
		}
	}
}

func TestNamedGroupBooleanDecimalTypeDependencyExits(t *testing.T) { //nolint:gocognit // Each failed prerequisite retains a located cause ahead of 0/0 omission.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, family := range []string{"boolean", "decimal"} {
			for _, shape := range []string{"direct", "nested choice"} {
				for _, test := range []struct {
					name, typeName, declarations, marker, related, code, spec string
					cause                                                     error
				}{
					{"missing", "g:Missing", "", `type="g:Missing"`, "", diagnosticSchemaElementTypeUnresolvedCode, schemaElementTypeSpecRef(profile.factVersion), errSchemaElementTypeUnresolved},
					{"wrong kind", "g:Selected", `<xs:element name="Selected" type="xs:` + family + `"/>`, `type="g:Selected"`, `<xs:element name="Selected"`, diagnosticSchemaElementTypeWrongKindCode, schemaElementTypeSpecRef(profile.factVersion), errSchemaElementTypeWrongKind},
					{"final restriction", "g:Selected", `<xs:simpleType name="Base" final="restriction"><xs:restriction base="xs:` + family + `"/></xs:simpleType><xs:simpleType name="Selected"><xs:restriction base="g:Base"/></xs:simpleType>`, `base="g:Base"`, `final="restriction"`, diagnosticSchemaSimpleTypeBaseCode, schemaSimpleTypeRestrictionSpecRef(profile.factVersion), errSchemaSimpleTypeInvalidDerivation},
					{"cyclic base", "g:Selected", `<xs:simpleType name="Selected"><xs:restriction base="g:Other"/></xs:simpleType><xs:simpleType name="Other"><xs:restriction base="g:Selected"/></xs:simpleType>`, `base="g:Other"`, `base="g:Selected"`, diagnosticSchemaSimpleTypeCycleCode, schemaSimpleTypeSpecRef(profile.factVersion), errSchemaSimpleTypeBaseCycle},
				} {
					t.Run(profile.name+"/"+family+"/"+shape+"/"+test.name, func(t *testing.T) {
						leaf := `<xs:element name="value" type="` + test.typeName + `" minOccurs="0" maxOccurs="0"/>`
						if shape == "nested choice" {
							leaf = `<xs:choice minOccurs="0" maxOccurs="0">` + leaf + `</xs:choice>`
						}
						root := namedGroupLocalRoot(profile.version, "", leaf, test.declarations)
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
}

func TestNamedGroupBooleanDecimalPrecisionDecimalBoundary(t *testing.T) { //nolint:gocognit // Policy and shape outcomes share one precisionDecimal exclusion.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, shape := range []string{"direct", "nested choice"} {
			for _, form := range []string{"built-in", "named"} {
				t.Run(profile.name+"/"+shape+"/"+form, func(t *testing.T) {
					typeName := "xs:precisionDecimal"
					declaration := ""
					if form == "named" {
						typeName = "g:Precision"
						declaration = `<xs:simpleType name="Precision"><xs:restriction base="xs:precisionDecimal"/></xs:simpleType>`
					}
					leaf := `<xs:element name="value" type="` + typeName + `" minOccurs="0" maxOccurs="0"/>`
					if shape == "nested choice" {
						leaf = `<xs:choice minOccurs="0" maxOccurs="0">` + leaf + `</xs:choice>`
					}
					root := namedGroupLocalRoot(profile.version, "", leaf, declaration)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					if profile.policy == Strict10 {
						marker := `type="xs:precisionDecimal"`
						if form == "named" {
							marker = `<xs:restriction base="xs:precisionDecimal"`
						}
						assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaPrecisionDecimalVersionCode, FailureUnsupported, namedGroupChoiceLoc(t, root, marker), nil, "xsd11-datatypes#dt-primitive", errSchemaPrecisionDecimalVersion)
						if !errors.Is(err, errLanguagePolicyMismatch) {
							t.Fatalf("precisionDecimal mismatch cause is missing: %v", err)
						}
						return
					}
					assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported, namedGroupChoiceLoc(t, root, `type="`+typeName+`"`), nil, schemaSyntaxSpecRefForVersion(profile.factVersion), nil)
				})
			}
		}
	}
}

func TestNamedGroupBooleanDecimalInvisibleAndDuplicateTypes(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, family := range []string{"boolean", "decimal"} {
			for _, shape := range []string{"direct", "nested choice"} {
				leaf := `<xs:element name="value" type="h:Hidden" minOccurs="0" maxOccurs="0"/>`
				if shape == "nested choice" {
					leaf = `<xs:choice minOccurs="0" maxOccurs="0">` + leaf + `</xs:choice>`
				}
				t.Run(profile.name+"/"+family+"/"+shape+"/invisible", func(t *testing.T) {
					root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:h="urn:hidden" targetNamespace="urn:group-local" version="` + profile.version + `"><xs:import namespace="urn:bridge" schemaLocation="bridge.xsd"/><xs:group name="Outer"><xs:sequence>` + leaf + `</xs:sequence></xs:group></xs:schema>`
					hidden := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:hidden"><xs:simpleType name="Hidden"><xs:restriction base="xs:` + family + `"/></xs:simpleType></xs:schema>`
					fixtures := map[string]discoveryFixture{
						"bridge.xsd": {id: "bridge.xsd", contents: `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:bridge"><xs:import namespace="urn:hidden" schemaLocation="hidden.xsd"/></xs:schema>`},
						"hidden.xsd": {id: "hidden.xsd", contents: hidden},
					}
					schema, err := discoverTestSchemaWithPolicy(t, root, fixtures, profile.policy)
					assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaElementTypeUnresolvedCode, FailureInvalid, namedGroupChoiceLoc(t, root, `type="h:Hidden"`), []Loc{allParticleTestTokenLoc(t, "hidden.xsd", hidden, `<xs:simpleType name="Hidden"`, 1)}, schemaElementTypeSpecRef(profile.factVersion), errSchemaElementTypeUnresolved)
				})
				t.Run(profile.name+"/"+family+"/"+shape+"/duplicate", func(t *testing.T) {
					duplicateLeaf := strings.Replace(leaf, `h:Hidden`, `g:Selected`, 1)
					declarations := `<xs:simpleType name="Selected"><xs:restriction base="xs:` + family + `"/></xs:simpleType><xs:simpleType name="Selected"><xs:restriction base="xs:` + family + `"/></xs:simpleType>`
					root := namedGroupLocalRoot(profile.version, "", duplicateLeaf, declarations)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaGlobalDuplicateCode, FailureInvalid, namedGroupLastLoc(t, root, `<xs:simpleType name="Selected"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:simpleType name="Selected"`)}, schemaGlobalDuplicateSpecRef(profile.factVersion), errSchemaGlobalDeclarationDuplicate)
				})
			}
		}
	}
}

func TestNamedGroupBooleanDecimalReferenceControlsAndCycle(t *testing.T) { //nolint:gocognit // Existing reference shapes retain identities and detect cycles with new scalar siblings.
	for _, profile := range nestedGroupChoiceProfiles {
		for _, family := range []string{"boolean", "decimal"} {
			for _, shape := range []string{"direct", "nested choice"} {
				t.Run(profile.name+"/"+family+"/"+shape+"/element ref", func(t *testing.T) {
					term := `<xs:element ref="g:global" minOccurs="2" maxOccurs="3"/>`
					if shape == "nested choice" {
						term = `<xs:choice>` + term + `</xs:choice>`
					}
					root := namedGroupLocalRoot(profile.version, "", term, `<xs:element name="global" type="xs:`+family+`"/>`)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					if err != nil {
						t.Fatal(err)
					}
					particle := groupLocalSequence(t, namedSequenceGroup(t, schema, "urn:group-local", "Outer")).Particles()[0]
					if shape == "nested choice" {
						choice, ok := particle.(ChoiceParticle)
						if !ok || len(choice.Alternatives()) != 1 {
							t.Fatalf("reference choice = %T", particle)
						}
						particle = choice.Alternatives()[0]
					}
					reference, ok := particle.(ElementReferenceParticle)
					targets := schema.FindKind(ComponentKindElementDeclaration, mustTestQName(t, "urn:group-local", "global"))
					if !ok || len(targets) != 1 || reference.Ref() != mustTestQName(t, "urn:group-local", "global") || reference.RefLoc() != namedGroupChoiceLoc(t, root, `ref="g:global"`) || reference.Occurrences().String() != "2/3" || reference.TargetID() != targets[0].ID() {
						t.Fatalf("global scalar reference = %T %v", particle, particle)
					}
				})
				t.Run(profile.name+"/"+family+"/"+shape+"/group cycle", func(t *testing.T) {
					term := `<xs:element name="value" type="xs:` + family + `"/><xs:group ref="g:Target"/>`
					if shape == "nested choice" {
						term = `<xs:element name="value" type="xs:` + family + `"/><xs:choice><xs:group ref="g:Target"/></xs:choice>`
					}
					root := namedGroupLocalRoot(profile.version, "", term, `<xs:group name="Target"><xs:sequence><xs:group ref="g:Outer"/></xs:sequence></xs:group>`)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					wantSpec := "xsd11-structures#mg-props-correct"
					if profile.factVersion == XSDVersion10 {
						wantSpec = "xsd10-structures#mg-props-correct"
					}
					assertNamedGroupLocalFailure(t, schema, err, diagnosticSchemaModelGroupReferenceCycleCode, FailureInvalid, namedGroupChoiceLoc(t, root, `ref="g:Outer"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:group name="Outer"`), namedGroupChoiceLoc(t, root, `<xs:group name="Target"`), namedGroupChoiceLoc(t, root, `ref="g:Target"`)}, wantSpec, errSchemaModelGroupReferenceCycle)
				})
			}
		}
	}
}
