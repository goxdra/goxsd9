package goxsd9

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func allInlineAtomicElement(name, base, facets, occurrence string) string {
	return `<xs:element name="` + name + `"` + occurrence + `><xs:simpleType><xs:restriction base="` + base + `">` + facets + `</xs:restriction></xs:simpleType></xs:element>`
}

//nolint:gocognit,funlen // Query each admitted family through the public immutable view.
func TestDirectAllInlineAtomicFacts(t *testing.T) {
	families := []struct {
		name, facets string
	}{
		{"boolean", ""},
		{"integer", `<xs:totalDigits value="3"/>`},
		{"negativeInteger", `<xs:totalDigits value="2"/>`},
		{"decimal", `<xs:totalDigits value="4"/><xs:fractionDigits value="2"/>`},
	}
	for _, profile := range []struct {
		policy  LanguagePolicy
		version XSDVersion
		bounds  string
		want    string
	}{
		{Compatibility, XSDVersion11, ` minOccurs="2" maxOccurs="18446744073709551616"`, "2/18446744073709551616"},
		{Strict10, XSDVersion10, ` minOccurs="0" maxOccurs="1"`, "0/1"},
		{Strict11, XSDVersion11, ` minOccurs="2" maxOccurs="unbounded"`, "2/unbounded"},
	} {
		t.Run(string(profile.policy), func(t *testing.T) {
			parts := make([]string, len(families)+2)
			parts[0] = `<xs:all minOccurs="0">`
			parts[1] = allInlineAtomicElement("boolean", "xs:boolean", "", "")
			for index, family := range families[1:] {
				parts[index+2] = allInlineAtomicElement(family.name, "xs:"+family.name, family.facets, profile.bounds)
			}
			parts[len(parts)-1] = `</xs:all>`
			model := strings.Join(parts, "")
			root := allParticleTestRoot(model, `<xs:element name="root" type="r:Record"/>`)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			if err != nil {
				t.Fatal(err)
			}
			again, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			if err != nil || !reflect.DeepEqual(schema.Components(), again.Components()) {
				t.Fatalf("repeated component facts changed: %v", err)
			}
			all := directAllFromSchema(t, schema)
			if all.Occurrences().String() != "0/1" || len(all.Members()) != len(families) {
				t.Fatalf("all range/members = %s/%d", all.Occurrences(), len(all.Members()))
			}
			for index, family := range families {
				member, ok := all.Members()[index].(ElementParticle)
				if !ok || member.Name().Local() != family.name || !member.DeclaredType().IsZero() {
					t.Fatalf("member %d = %#v", index, all.Members()[index])
				}
				wantRange := "1/1"
				if index > 0 {
					wantRange = profile.want
				}
				if member.Occurrences().String() != wantRange || member.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `<xs:element name="`+family.name+`"`, 1) {
					t.Fatalf("%s range/Loc = %s/%s", family.name, member.Occurrences(), member.Loc())
				}
				if id, hasTypeID := member.TypeID(); hasTypeID || !id.IsZero() {
					t.Fatalf("%s synthetic component ID = %v/%t", family.name, id, hasTypeID)
				}
				reference, ok := member.TypeReference()
				if !ok || !reference.IsAnonymous() || reference.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `<xs:simpleType>`, index+1) {
					t.Fatalf("%s anonymous reference = %#v/%t", family.name, reference, ok)
				}
				anonymous, ok := reference.AnonymousType()
				id, hasID := reference.AnonymousID()
				nodeID, hasNodeID := anonymous.NodeID()
				if !ok || !hasID || id.IsZero() || !hasNodeID || id != nodeID || !anonymous.IsAnonymous() || !anonymous.ID().IsZero() || anonymous.Loc() != reference.Loc() {
					t.Fatalf("%s anonymous identity = %#v/%v/%v", family.name, anonymous, id, nodeID)
				}
				base, ok := anonymous.BaseReference()
				if !ok || !base.IsBuiltin() || base.Name() != mustTestQName(t, testXSDNamespace, family.name) || base.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `base="xs:`+family.name+`"`, 1) || anonymous.BaseLoc() != base.Loc() {
					t.Fatalf("%s base reference = %#v/%t", family.name, base, ok)
				}
				if family.name == "boolean" && !anonymous.IsBoolean() {
					t.Fatal("boolean inline definition lost kind")
				}
				if index > 0 {
					digits := anonymous.DigitFacets()
					wantLoc := allParticleTestTokenLoc(t, "root.xsd", root, `value="`+[]string{"", "3", "2", "4"}[index]+`"`, 1)
					if loc, ok := digits.TotalDigitsLoc(); !ok || loc != wantLoc {
						t.Fatalf("%s totalDigits location = %s/%t, want %s", family.name, loc, ok, wantLoc)
					}
				}
				if family.name == "decimal" {
					if loc, ok := anonymous.DigitFacets().FractionDigitsLoc(); !ok || loc != allParticleTestTokenLoc(t, "root.xsd", root, `value="2"`, 2) {
						t.Fatalf("decimal fractionDigits location = %s/%t", loc, ok)
					}
				}
			}
			if err := schema.Walk(func(component Component) error {
				if component.ID().IsZero() {
					t.Fatal("anonymous definition entered global walk")
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			members := all.Members()
			members[0] = nil
			if len(all.Members()) != len(families) || all.Members()[0] == nil {
				t.Fatal("member slice mutation changed schema")
			}
			minimum := all.Members()[1].Occurrences().Minimum()
			minimum.value.SetInt64(99)
			if all.Members()[1].Occurrences().String() != profile.want {
				t.Fatal("occurrence copy mutation changed schema")
			}
			assertDirectAllConsumerRejection(t, schema, all, profile.version)
		})
	}
}

//nolint:gocognit // Base identity, inherited enumeration, and omission form one public view.
func TestDirectAllInlineAtomicInheritedEnumerationAndOmission(t *testing.T) {
	for _, policy := range []LanguagePolicy{Compatibility, Strict10, Strict11} {
		t.Run(string(policy), func(t *testing.T) {
			model := `<xs:all>` + allInlineAtomicElement("keep", "r:Base", `<xs:totalDigits value="1"/>`, "") + allInlineAtomicElement("drop", "xs:integer", "", ` minOccurs="0" maxOccurs="0"`) + `</xs:all>`
			extra := `<xs:simpleType name="Base"><xs:restriction base="xs:integer"><xs:totalDigits value="2"/><xs:minInclusive value="0"/><xs:enumeration value="3"/></xs:restriction></xs:simpleType>`
			root := allParticleTestRoot(model, extra)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, policy)
			if err != nil {
				t.Fatal(err)
			}
			members := directAllFromSchema(t, schema).Members()
			if len(members) != 1 {
				t.Fatalf("omission left %d members", len(members))
			}
			member, ok := members[0].(ElementParticle)
			if !ok {
				t.Fatalf("kept member = %T", members[0])
			}
			reference, _ := member.TypeReference()
			anonymous, _ := reference.AnonymousType()
			base, ok := anonymous.BaseReference()
			global := schema.FindKind(ComponentKindSimpleTypeDefinition, mustTestQName(t, "urn:all", "Base"))[0]
			if !ok || !base.IsNamed() || base.Name() != mustTestQName(t, "urn:all", "Base") || base.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `base="r:Base"`, 1) {
				t.Fatalf("named base = %#v/%t", base, ok)
			}
			if id, hasBaseID := base.ComponentID(); !hasBaseID || id != global.ID() {
				t.Fatalf("named base identity = %v/%t, want %v", id, hasBaseID, global.ID())
			}
			if anonymous.IntegerEnumerationFacets().Len() != 1 || anonymous.IntegerEnumerationFacets().Locations()[0] != allParticleTestTokenLoc(t, "root.xsd", root, `<xs:enumeration`, 1) {
				t.Fatal("inherited effective enumeration/provenance lost")
			}
			if loc, hasDigitLoc := anonymous.DigitFacets().TotalDigitsLoc(); !hasDigitLoc || loc != allParticleTestTokenLoc(t, "root.xsd", root, `value="1"`, 1) {
				t.Fatalf("local digits Loc = %s/%t", loc, hasDigitLoc)
			}
			digitValue, _ := anonymous.DigitFacets().TotalDigits()
			digitValue.value.SetInt64(9)
			if copied, hasDigits := anonymous.DigitFacets().TotalDigits(); !hasDigits || copied.Canonical() != "1" {
				t.Fatal("caller mutation changed totalDigits")
			}
			enumerationValues := anonymous.IntegerEnumerationFacets().Values()
			enumerationValues[0].value.SetInt64(9)
			if anonymous.IntegerEnumerationFacets().Values()[0].Canonical() != "3" {
				t.Fatal("caller mutation changed inherited enumeration")
			}
			bounds, ok := anonymous.IntegerBounds()
			minimum, hasMinimum := bounds.MinInclusiveFacet()
			if !ok || !hasMinimum || minimum.Value().Canonical() != "0" || minimum.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `value="0"`, 1) {
				t.Fatalf("inherited bound/provenance = %v/%t", minimum, hasMinimum)
			}
		})
	}
}

func TestDirectAllInlineAtomicExcludedFacetsStayUpstream(t *testing.T) {
	for _, test := range []struct {
		name, base, facet, primary string
	}{
		{"boolean enumeration", "xs:boolean", `<xs:enumeration value="true"/>`, `<xs:enumeration`},
		{"integer enumeration", "xs:integer", `<xs:enumeration value="3"/>`, `<xs:enumeration`},
		{"negativeInteger enumeration", "xs:negativeInteger", `<xs:enumeration value="-3"/>`, `<xs:enumeration`},
		{"decimal enumeration", "xs:decimal", `<xs:enumeration value="3.2"/>`, `<xs:enumeration`},
		{"integer pattern", "xs:integer", `<xs:pattern value="[0-9]+"/>`, `<xs:pattern`},
		{"integer minInclusive", "xs:integer", `<xs:minInclusive value="0"/>`, `<xs:minInclusive`},
		{"negativeInteger maxInclusive", "xs:negativeInteger", `<xs:maxInclusive value="-1"/>`, `<xs:maxInclusive`},
		{"decimal maxExclusive", "xs:decimal", `<xs:maxExclusive value="10.5"/>`, `<xs:maxExclusive`},
		{"decimal whiteSpace", "xs:decimal", `<xs:whiteSpace value="collapse"/>`, `<xs:whiteSpace`},
		{"integer length", "xs:integer", `<xs:length value="2"/>`, `<xs:length`},
	} {
		for _, policy := range []LanguagePolicy{Strict10, Strict11} {
			t.Run(string(policy)+"/"+test.name, func(t *testing.T) {
				root := allParticleTestRoot(`<xs:all>`+allInlineAtomicElement("v", test.base, test.facet, "")+`</xs:all>`, "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, policy)
				assertZeroSchema(t, schema)
				diagnostic := requireDiagnostic(t, err)
				wantSpec := tokenDiagnosticSpecRef(languageUseVersion(policy), "decimal")
				if diagnostic.Class() != FailureUnsupported || diagnostic.Code() != UnsupportedDatatypeFacetCode || diagnostic.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, test.primary, 1) || diagnostic.SpecRef() != wantSpec || len(diagnostic.Related()) != 0 || !errors.Is(err, ErrUnsupported) {
					t.Fatalf("upstream facet diagnostic = %s", diagnostic)
				}
			})
		}
	}
}

//nolint:gocognit // Graph visibility, ordering, and provenance are checked together.
func TestDirectAllInlineAtomicGraphProvenance(t *testing.T) {
	root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:r="urn:all" xmlns:o="urn:other" targetNamespace="urn:all"><xs:include schemaLocation="included.xsd"/><xs:include schemaLocation="chameleon.xsd"/><xs:import namespace="urn:other" schemaLocation="other.xsd"/><xs:complexType name="Record"><xs:all>` +
		allInlineAtomicElement("forward", "r:Forward", "", "") + allInlineAtomicElement("included", "r:Included", "", "") + allInlineAtomicElement("chameleon", "r:Chameleon", "", "") + allInlineAtomicElement("imported", "o:Imported", "", "") +
		`</xs:all></xs:complexType><xs:simpleType name="Forward"><xs:restriction base="xs:boolean"/></xs:simpleType></xs:schema>`
	fixtures := map[string]discoveryFixture{
		"root.xsd":      {id: "root.xsd", contents: root},
		"included.xsd":  {id: "included.xsd", contents: `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:all"><xs:include schemaLocation="root.xsd"/><xs:simpleType name="Included"><xs:restriction base="xs:integer"><xs:totalDigits value="2"/></xs:restriction></xs:simpleType></xs:schema>`},
		"chameleon.xsd": {id: "chameleon.xsd", contents: `<xs:schema xmlns:xs="` + testXSDNamespace + `"><xs:simpleType name="Chameleon"><xs:restriction base="xs:negativeInteger"/></xs:simpleType></xs:schema>`},
		"other.xsd":     {id: "other.xsd", contents: `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:other"><xs:simpleType name="Imported"><xs:restriction base="xs:decimal"/></xs:simpleType></xs:schema>`},
	}
	for _, policy := range []LanguagePolicy{Compatibility, Strict10, Strict11} {
		t.Run(string(policy), func(t *testing.T) {
			schema, err := discoverTestSchemaWithPolicy(t, root, fixtures, policy)
			if err != nil {
				t.Fatal(err)
			}
			again, err := discoverTestSchemaWithPolicy(t, root, fixtures, policy)
			if err != nil || !reflect.DeepEqual(schema.Components(), again.Components()) {
				t.Fatalf("graph order changed: %v", err)
			}
			members := directAllFromSchema(t, schema).Members()
			if len(members) != 4 {
				t.Fatalf("graph member count = %d", len(members))
			}
			for index, want := range []struct {
				name, namespace string
				source          SourceID
			}{
				{"Forward", "urn:all", "root.xsd"},
				{"Included", "urn:all", "included.xsd"},
				{"Chameleon", "urn:all", "chameleon.xsd"},
				{"Imported", "urn:other", "other.xsd"},
			} {
				member, memberOK := members[index].(ElementParticle)
				if !memberOK {
					t.Fatalf("member %d = %T", index, members[index])
				}
				reference, _ := member.TypeReference()
				anonymous, _ := reference.AnonymousType()
				base, ok := anonymous.BaseReference()
				global := schema.FindKind(ComponentKindSimpleTypeDefinition, mustTestQName(t, want.namespace, want.name))
				if len(global) != 1 || !ok || !base.IsNamed() || base.Name() != mustTestQName(t, want.namespace, want.name) || base.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `base="`+[]string{"r:Forward", "r:Included", "r:Chameleon", "o:Imported"}[index]+`"`, 1) {
					t.Fatalf("%s graph base = %#v/%t/%v", want.name, base, ok, global)
				}
				if id, ok := base.ComponentID(); !ok || id != global[0].ID() || id.Source() != want.source {
					t.Fatalf("%s graph identity = %v/%t", want.name, id, ok)
				}
				if index == 1 {
					if loc, ok := anonymous.DigitFacets().TotalDigitsLoc(); !ok || loc.Source() != "included.xsd" {
						t.Fatalf("included facet provenance = %s/%t", loc, ok)
					}
				}
			}
		})
	}
}

//nolint:gocognit // Check the alternate exits before the late all admission gate.
func TestDirectAllInlineAtomicBoundaryDiagnostics(t *testing.T) {
	for _, profile := range []struct {
		policy  LanguagePolicy
		version XSDVersion
	}{{Compatibility, XSDVersion11}, {Strict10, XSDVersion10}, {Strict11, XSDVersion11}} {
		for _, test := range []struct {
			name, base, facets, extra, primary, related, code, spec string
			class                                                   FailureClass
			cause                                                   error
		}{
			{"missing", "r:Missing", "", "", `base="r:Missing"`, "", diagnosticSchemaSimpleTypeUnresolvedCode, schemaSimpleTypeSpecRef(profile.version), FailureInvalid, errSchemaSimpleTypeBaseUnresolved},
			{"wrong kind", "r:Wrong", "", `<xs:complexType name="Wrong"/>`, `base="r:Wrong"`, `<xs:complexType name="Wrong"`, diagnosticSchemaSimpleTypeWrongKindCode, schemaSimpleTypeSpecRef(profile.version), FailureInvalid, errSchemaSimpleTypeBaseWrongKind},
			{"final", "r:Final", "", `<xs:simpleType name="Final" final="restriction"><xs:restriction base="xs:integer"/></xs:simpleType>`, `base="r:Final"`, `final="restriction"`, diagnosticSchemaSimpleTypeBaseCode, schemaSimpleTypeRestrictionSpecRef(profile.version), FailureInvalid, errSchemaSimpleTypeInvalidDerivation},
			{"cycle", "r:One", "", `<xs:simpleType name="One"><xs:restriction base="r:Two"/></xs:simpleType><xs:simpleType name="Two"><xs:restriction base="r:One"/></xs:simpleType>`, `base="r:Two"`, `base="r:One"`, diagnosticSchemaSimpleTypeCycleCode, schemaSimpleTypeSpecRef(profile.version), FailureInvalid, errSchemaSimpleTypeBaseCycle},
			{"malformed digit", "xs:integer", `<xs:totalDigits value="0"/>`, "", `value="0"`, "", InvalidTotalDigitsCode, digitFacetSpecRef(profile.version, totalDigitsKind, digitFacetDefinitionRule), FailureInvalid, errInvalidTotalDigitsValue},
			{"unsupported bound", "xs:integer", `<xs:minInclusive value="0"/>`, "", `<xs:minInclusive`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.version, "decimal"), FailureUnsupported, ErrUnsupported},
		} {
			t.Run(string(profile.policy)+"/"+test.name, func(t *testing.T) {
				root := allParticleTestRoot(`<xs:all>`+allInlineAtomicElement("v", test.base, test.facets, "")+`</xs:all>`, test.extra)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				diagnostic := requireDiagnostic(t, err)
				var related []Loc
				if test.related != "" {
					occurrence := 1
					if test.name == "cycle" {
						occurrence = 2
					}
					related = []Loc{allParticleTestTokenLoc(t, "root.xsd", root, test.related, occurrence)}
				}
				if diagnostic.Class() != test.class || diagnostic.Code() != test.code || diagnostic.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, test.primary, 1) || !reflect.DeepEqual(diagnostic.Related(), related) || test.cause != nil && !errors.Is(err, test.cause) {
					t.Fatalf("%s diagnostic = %s related %v cause %v", test.name, diagnostic, diagnostic.Related(), err)
				}
				if test.spec != "" && diagnostic.SpecRef() != test.spec {
					t.Fatalf("%s spec = %q, want %q", test.name, diagnostic.SpecRef(), test.spec)
				}
			})
		}
	}
}

func TestDirectAllInlineAtomicKindAndVarietyExclusions(t *testing.T) {
	for _, test := range []struct {
		name, body, primary string
	}{
		{"string", `<xs:restriction base="xs:string"/>`, `<xs:simpleType>`},
		{"normalizedString", `<xs:restriction base="xs:normalizedString"/>`, `<xs:simpleType>`},
		{"token", `<xs:restriction base="xs:token"/>`, `<xs:simpleType>`},
		{"NMTOKEN", `<xs:restriction base="xs:NMTOKEN"/>`, `<xs:simpleType>`},
		{"language", `<xs:restriction base="xs:language"/>`, `<xs:simpleType>`},
		{"anyURI", `<xs:restriction base="xs:anyURI"/>`, `<xs:simpleType>`},
		{"positiveInteger", `<xs:restriction base="xs:positiveInteger"/>`, `<xs:simpleType>`},
		{"nonPositiveInteger", `<xs:restriction base="xs:nonPositiveInteger"/>`, `<xs:simpleType>`},
		{"nonNegativeInteger", `<xs:restriction base="xs:nonNegativeInteger"/>`, `<xs:simpleType>`},
		{"long", `<xs:restriction base="xs:long"/>`, `<xs:simpleType>`},
		{"int", `<xs:restriction base="xs:int"/>`, `<xs:simpleType>`},
		{"short", `<xs:restriction base="xs:short"/>`, `<xs:simpleType>`},
		{"byte", `<xs:restriction base="xs:byte"/>`, `<xs:simpleType>`},
		{"unsignedLong", `<xs:restriction base="xs:unsignedLong"/>`, `<xs:simpleType>`},
		{"precisionDecimal", `<xs:restriction base="xs:precisionDecimal"/>`, `<xs:simpleType>`},
		{"NCName", `<xs:restriction base="xs:NCName"/>`, `<xs:simpleType>`},
		{"ID", `<xs:restriction base="xs:ID"/>`, `<xs:simpleType>`},
		{"QName", `<xs:restriction base="xs:QName"/>`, `<xs:simpleType>`},
		{"list", `<xs:list itemType="xs:integer"/>`, `<xs:simpleType>`},
		{"union", `<xs:union memberTypes="xs:integer xs:decimal"/>`, `<xs:simpleType>`},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := allParticleTestRoot(`<xs:all><xs:element name="v"><xs:simpleType>`+test.body+`</xs:simpleType></xs:element></xs:all>`, "")
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, Strict11)
			assertZeroSchema(t, schema)
			diagnostic := requireDiagnostic(t, err)
			if diagnostic.Class() != FailureUnsupported || diagnostic.Code() != UnsupportedSchemaSyntaxCode || diagnostic.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, test.primary, 1) || !errors.Is(err, ErrUnsupported) {
				t.Fatalf("excluded %s = %s, cause %v", test.name, diagnostic, err)
			}
		})
	}
}

//nolint:gocognit // Omission, duplicate, and Strict10 exits share the admission boundary.
func TestDirectAllInlineAtomicOmissionAndDuplicateBoundaries(t *testing.T) {
	for _, policy := range []LanguagePolicy{Compatibility, Strict11} {
		root := allParticleTestRoot(`<xs:all minOccurs="0" maxOccurs="0">`+allInlineAtomicElement("v", "xs:integer", `<xs:totalDigits value="2"/>`, "")+`</xs:all>`, "")
		schema, err := discoverTestSchemaWithPolicy(t, root, nil, policy)
		if err != nil {
			t.Fatalf("%s outer omission: %v", policy, err)
		}
		definition, _ := schema.FindKind(ComponentKindComplexTypeDefinition, mustTestQName(t, "urn:all", "Record"))[0].ComplexTypeDefinition()
		if definition.Particle() != nil {
			t.Fatalf("%s omitted all published %T", policy, definition.Particle())
		}
	}
	for _, test := range []struct{ name, model, extra, primary, related string }{
		{"inline-inline", allInlineAtomicElement("v", "xs:integer", "", "") + allInlineAtomicElement("v", "xs:integer", "", ""), "", `<xs:element name="v"`, `<xs:element name="v"`},
		{"inline-ref", allInlineAtomicElement("v", "xs:integer", "", ` form="qualified"`), `<xs:element name="v" type="xs:integer"/>`, `ref="r:v"`, `<xs:element name="v"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			model := test.model
			if test.name == "inline-ref" {
				model += `<xs:element ref="r:v"/>`
			}
			root := allParticleTestRoot(`<xs:all>`+model+`</xs:all>`, test.extra)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, Strict11)
			assertZeroSchema(t, schema)
			diagnostic := requireDiagnostic(t, err)
			occurrence := 2
			if test.name == "inline-ref" {
				occurrence = 1
			}
			if diagnostic.Class() != FailureInvalid || diagnostic.Code() != diagnosticSchemaElementReferenceDuplicateCode || diagnostic.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, test.primary, occurrence) || diagnostic.SpecRef() != schemaAllLimitedSpecRef(XSDVersion11) || !errors.Is(err, errSchemaAllMemberDuplicate) {
				t.Fatalf("duplicate = %s, cause %v", diagnostic, err)
			}
			if !reflect.DeepEqual(diagnostic.Related(), []Loc{allParticleTestTokenLoc(t, "root.xsd", root, test.related, 1)}) {
				t.Fatalf("duplicate related = %v", diagnostic.Related())
			}
		})
	}
	root := allParticleTestRoot(`<xs:all>`+allInlineAtomicElement("v", "xs:integer", "", ` maxOccurs="2"`)+`</xs:all>`, "")
	schema, err := discoverTestSchemaWithPolicy(t, root, nil, Strict10)
	assertZeroSchema(t, schema)
	diagnostic := requireDiagnostic(t, err)
	if diagnostic.Class() != FailureUnsupported || diagnostic.Code() != diagnosticSchemaAllOccurrenceVersionCode || diagnostic.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `maxOccurs="2"`, 1) || diagnostic.SpecRef() != "xsd11-structures#cSchemaDocument" || !errors.Is(err, errLanguagePolicyMismatch) {
		t.Fatalf("Strict10 repeated inline member = %s, cause %v", diagnostic, err)
	}
}
