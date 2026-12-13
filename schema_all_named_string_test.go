package goxsd9

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

//nolint:gocognit,funlen // One graph checks all copied, ordered public facts at the admission boundary.
func TestDirectAllNamedStringGraphFacts(t *testing.T) {
	for _, profile := range []struct {
		policy             LanguagePolicy
		version            XSDVersion
		bounds, wantBounds string
	}{
		{Compatibility, XSDVersion11, `minOccurs="2" maxOccurs="18446744073709551616"`, "2/18446744073709551616"},
		{Strict10, XSDVersion10, `minOccurs="0" maxOccurs="1"`, "0/1"},
		{Strict11, XSDVersion11, `minOccurs="2" maxOccurs="unbounded"`, "2/unbounded"},
	} {
		t.Run(string(profile.policy), func(t *testing.T) {
			root := fmt.Sprintf(`<xs:schema xmlns:xs="%s" xmlns:r="urn:all" xmlns:o="urn:other" targetNamespace="urn:all" version="1.0">
<xs:include schemaLocation="included.xsd"/><xs:include schemaLocation="chameleon.xsd"/><xs:import namespace="urn:other" schemaLocation="other.xsd"/>
<xs:complexType name="Record"><xs:all minOccurs="0"><xs:element name="builtin" type="xs:string"/><xs:element name="direct" type="r:Direct" %s/><xs:element name="inherited" type="r:Inherited"/><xs:element name="included" type="r:Included"/><xs:element name="imported" type="o:Imported"/><xs:element name="chameleon" type="r:Chameleon"/><xs:element ref="r:neighbor"/></xs:all></xs:complexType>
<xs:element name="root" type="r:Record"/><xs:element name="neighbor" type="xs:string"/>
<xs:simpleType name="Inherited"><xs:restriction base="r:Direct"/></xs:simpleType>
<xs:simpleType name="Direct"><xs:restriction base="xs:string"><xs:enumeration value=" first "/><xs:enumeration value="second"/></xs:restriction></xs:simpleType>
</xs:schema>`, testXSDNamespace, profile.bounds)
			included := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:all"><xs:simpleType name="Included"><xs:restriction base="xs:string"><xs:whiteSpace value="collapse"/><xs:enumeration value="included"/></xs:restriction></xs:simpleType></xs:schema>`
			chameleon := `<xs:schema xmlns:xs="` + testXSDNamespace + `"><xs:simpleType name="Chameleon"><xs:restriction base="xs:string"/></xs:simpleType></xs:schema>`
			imported := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:other"><xs:simpleType name="Imported"><xs:restriction base="xs:string"/></xs:simpleType></xs:schema>`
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
				t.Fatalf("unstable graph: %v", err)
			}
			if schema.LanguagePolicy() != profile.policy {
				t.Fatalf("policy = %s", schema.LanguagePolicy())
			}
			docs := schema.Documents()
			if len(docs) != 4 {
				t.Fatalf("document count = %d", len(docs))
			}
			for i, source := range []SourceID{"root.xsd", "included.xsd", "chameleon.xsd", "other.xsd"} {
				if docs[i].Source() != source {
					t.Fatalf("document %d = %s", i, docs[i].Source())
				}
			}
			all := directAllFromSchema(t, schema)
			members := all.Members()
			if all.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `<xs:all minOccurs="0"`, 1) || all.Occurrences().String() != "0/1" || len(members) != 7 {
				t.Fatalf("all = %s/%s/%d", all.Loc(), all.Occurrences(), len(members))
			}
			for i, want := range []struct{ local, typeName, namespace, source, body, base, value, valueSource, valueMarker, space, spaceMarker string }{
				{"direct", "Direct", "urn:all", "root.xsd", root, `base="xs:string"`, " first ", "root.xsd", `value=" first "`, "preserve", ""},
				{"inherited", "Inherited", "urn:all", "root.xsd", root, `base="r:Direct"`, " first ", "root.xsd", `value=" first "`, "preserve", ""},
				{"included", "Included", "urn:all", "included.xsd", included, `base="xs:string"`, "included", "included.xsd", `value="included"`, "collapse", `value="collapse"`},
				{"imported", "Imported", "urn:other", "other.xsd", imported, `base="xs:string"`, "", "", "", "preserve", ""},
				{"chameleon", "Chameleon", "urn:all", "chameleon.xsd", chameleon, `base="xs:string"`, "", "", "", "preserve", ""},
			} {
				member, ok := members[i+1].(ElementParticle)
				if !ok || member.Name() != mustTestQName(t, "", want.local) || member.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `<xs:element name="`+want.local+`"`, 1) {
					t.Fatalf("member %d = %#v", i+1, members[i+1])
				}
				name := mustTestQName(t, want.namespace, want.typeName)
				ref, hasRef := member.TypeReference()
				id, hasID := member.TypeID()
				refID, hasRefID := ref.ComponentID()
				prefix := "r:"
				if want.namespace == "urn:other" {
					prefix = "o:"
				}
				if !hasRef || !ref.IsNamed() || member.DeclaredType() != name || ref.Name() != name || ref.QName() != name || !hasID || !hasRefID || id != refID || id != componentIDForName(t, schema, name) || id.Source() != SourceID(want.source) || ref.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `type="`+prefix+want.typeName+`"`, 1) || ref.VarietyLoc() != allParticleTestTokenLoc(t, SourceID(want.source), want.body, `<xs:restriction `+want.base, 1) {
					t.Fatalf("%s type provenance = %#v/%v", want.local, ref, id)
				}
				def, ok := schema.FindKind(ComponentKindSimpleTypeDefinition, name)[0].SimpleTypeDefinition()
				if !ok || def.ID() != id || def.BaseLoc() != allParticleTestTokenLoc(t, SourceID(want.source), want.body, want.base, 1) {
					t.Fatalf("%s base provenance = %#v", want.local, def)
				}
				space, hasSpace := ref.StringWhiteSpaceFacet()
				var wantSpaceLoc Loc
				if want.spaceMarker != "" {
					wantSpaceLoc = allParticleTestTokenLoc(t, SourceID(want.source), want.body, want.spaceMarker, 1)
				}
				if !hasSpace || space.Value() != want.space || space.Loc() != wantSpaceLoc {
					t.Fatalf("%s whiteSpace = %#v/%t", want.local, space, hasSpace)
				}
				values, locations := ref.StringEnumerationFacets().Values(), ref.StringEnumerationFacets().Locations()
				if want.value == "" {
					if len(values) != 0 || len(locations) != 0 {
						t.Fatalf("%s unexpected enumeration = %v/%v", want.local, values, locations)
					}
					continue
				}
				if len(values) == 0 || values[0] != want.value || locations[0] != allParticleTestTokenLoc(t, SourceID(want.valueSource), fixtures[want.valueSource].contents, want.valueMarker, 1) {
					t.Fatalf("%s enumeration = %v/%v", want.local, values, locations)
				}
			}
			if members[1].Occurrences().String() != profile.wantBounds {
				t.Fatalf("direct bounds = %s", members[1].Occurrences())
			}
			builtin, ok := members[0].(ElementParticle)
			builtinRef, hasRef := builtin.TypeReference()
			if !ok || !hasRef || !builtinRef.IsBuiltin() || builtin.DeclaredType() != mustTestQName(t, testXSDNamespace, "string") || builtinRef.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `type="xs:string"`, 1) {
				t.Fatalf("builtin = %#v", members[0])
			}
			neighbor, ok := members[6].(ElementReferenceParticle)
			if !ok || neighbor.RefLoc() != allParticleTestTokenLoc(t, "root.xsd", root, `ref="r:neighbor"`, 1) || neighbor.TargetID() != schema.FindKind(ComponentKindElementDeclaration, mustTestQName(t, "urn:all", "neighbor"))[0].ID() {
				t.Fatalf("neighbor = %#v", members[6])
			}
			direct, ok := members[1].(ElementParticle)
			if !ok {
				t.Fatalf("direct member = %T", members[1])
			}
			directRef, ok := direct.TypeReference()
			if !ok {
				t.Fatal("direct type reference missing")
			}
			values, locations := directRef.StringEnumerationFacets().Values(), directRef.StringEnumerationFacets().Locations()
			values[0] = "mutated"
			locations[0] = Loc{}
			minimum := direct.Occurrences().Minimum()
			minimum.value.SetInt64(99)
			members[1] = nil
			fresh, ok := directAllFromSchema(t, schema).Members()[1].(ElementParticle)
			if !ok {
				t.Fatal("copied direct member lost shape")
			}
			freshRef, ok := fresh.TypeReference()
			if !ok {
				t.Fatal("copied direct type missing")
			}
			if fresh.Occurrences().String() != profile.wantBounds || !reflect.DeepEqual(freshRef.StringEnumerationFacets().Values(), []string{" first ", "second"}) || freshRef.StringEnumerationFacets().Locations()[0].IsZero() || !reflect.DeepEqual(schema.Components(), again.Components()) {
				t.Fatal("caller changed schema facts")
			}
			assertDirectAllConsumerRejection(t, schema, all, profile.version)
		})
	}
}

func TestDirectAllNamedStringHiddenGraphTypeUnresolved(t *testing.T) {
	assertAllIntegerHiddenGraphTypeUnresolved(t, "string")
}

func TestDirectAllNamedStringFinalRestriction(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		root := allParticleTestRoot(`<xs:all><xs:element name="v" type="r:Child"/></xs:all>`, `<xs:simpleType name="Child"><xs:restriction base="r:Parent"/></xs:simpleType><xs:simpleType name="Parent" final="restriction"><xs:restriction base="xs:string"/></xs:simpleType>`)
		schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
		assertZeroSchema(t, schema)
		d := requireDiagnostic(t, err)
		if d.Class() != FailureInvalid || d.Code() != diagnosticSchemaSimpleTypeBaseCode || d.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `base="r:Parent"`, 1) || !reflect.DeepEqual(d.Related(), []Loc{allParticleTestTokenLoc(t, "root.xsd", root, `final="restriction"`, 1)}) || d.SpecRef() != schemaSimpleTypeRestrictionSpecRef(profile.version) || !errors.Is(err, errSchemaSimpleTypeInvalidDerivation) {
			t.Fatalf("%s final restriction = %v", profile.name, err)
		}
	}
}

func TestDirectAllNamedStringExcludedOwnersAndAnonymousMembers(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, shape := range []struct{ name, body, marker, spec string }{
			{"anonymous builtin derivative", `<xs:complexType name="Record"><xs:all><xs:element name="v"><xs:simpleType><xs:restriction base="xs:string"/></xs:simpleType></xs:element></xs:all></xs:complexType>`, `<xs:simpleType`, schemaSyntaxSpecRefForVersion(profile.version)},
			{"anonymous named derivative", `<xs:complexType name="Record"><xs:all><xs:element name="v"><xs:simpleType><xs:restriction base="r:Named"/></xs:simpleType></xs:element></xs:all></xs:complexType>`, `<xs:simpleType`, schemaSyntaxSpecRefForVersion(profile.version)},
			{"inline owner builtin", `<xs:element name="root"><xs:complexType><xs:all><xs:element name="v" type="xs:string"/></xs:all></xs:complexType></xs:element>`, `<xs:all>`, schemaSyntaxSpecRefForVersion(XSDVersion10)},
			{"inline owner named", `<xs:element name="root"><xs:complexType><xs:all><xs:element name="v" type="r:Named"/></xs:all></xs:complexType></xs:element>`, `<xs:all>`, schemaSyntaxSpecRefForVersion(XSDVersion10)},
			{"extension owner builtin", `<xs:complexType name="Base"/><xs:complexType name="Record"><xs:complexContent><xs:extension base="r:Base"><xs:all><xs:element name="v" type="xs:string"/></xs:all></xs:extension></xs:complexContent></xs:complexType>`, `<xs:extension`, extensionSpecForNormalizedAll(profile.version)},
			{"extension owner named", `<xs:complexType name="Base"/><xs:complexType name="Record"><xs:complexContent><xs:extension base="r:Base"><xs:all><xs:element name="v" type="r:Named"/></xs:all></xs:extension></xs:complexContent></xs:complexType>`, `<xs:extension`, extensionSpecForNormalizedAll(profile.version)},
		} {
			t.Run(profile.name+"/"+shape.name, func(t *testing.T) {
				root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:r="urn:all" targetNamespace="urn:all"><xs:simpleType name="Named"><xs:restriction base="xs:string"/></xs:simpleType>` + shape.body + `</xs:schema>`
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				occurrence := 1
				if shape.name == "anonymous builtin derivative" || shape.name == "anonymous named derivative" {
					occurrence = 2
				}
				if d.Class() != FailureUnsupported || d.Code() != UnsupportedSchemaSyntaxCode || d.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, shape.marker, occurrence) || d.SpecRef() != shape.spec || len(d.Related()) != 0 || !errors.Is(err, ErrUnsupported) {
					t.Fatalf("%s excluded shape = %v", shape.name, err)
				}
			})
		}
	}
}

//nolint:gocognit // Member and owner omission have separate policy exits.
func TestDirectAllNamedStringOmission(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		t.Run(profile.name, func(t *testing.T) {
			root := allParticleTestRoot(`<xs:all><xs:element name="drop" type="r:Text" minOccurs="0" maxOccurs="0"/><xs:element name="keep" type="r:Text"/><xs:element ref="r:neighbor"/></xs:all>`, `<xs:simpleType name="Text"><xs:restriction base="xs:string"/></xs:simpleType><xs:element name="neighbor" type="xs:string"/>`)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			if err != nil {
				t.Fatal(err)
			}
			members := directAllFromSchema(t, schema).Members()
			if len(members) != 2 {
				t.Fatalf("omission count = %d", len(members))
			}
			kept, hasKept := members[0].(ElementParticle)
			neighbor, hasNeighbor := members[1].(ElementReferenceParticle)
			if !hasKept || kept.Name().Local() != "keep" || !hasNeighbor || neighbor.RefLoc() != allParticleTestTokenLoc(t, "root.xsd", root, `ref="r:neighbor"`, 1) {
				t.Fatalf("omission = %#v", members)
			}
		})
	}
	for _, policy := range []LanguagePolicy{Compatibility, Strict11} {
		root := allParticleTestRoot(`<xs:all minOccurs="0" maxOccurs="0"><xs:element name="drop" type="r:Text"/></xs:all>`, `<xs:simpleType name="Text"><xs:restriction base="xs:string"/></xs:simpleType>`)
		schema, err := discoverTestSchemaWithPolicy(t, root, nil, policy)
		if err != nil {
			t.Fatal(err)
		}
		definition, _ := schema.FindKind(ComponentKindComplexTypeDefinition, mustTestQName(t, "urn:all", "Record"))[0].ComplexTypeDefinition()
		if definition.Particle() != nil {
			t.Fatalf("%s omitted all = %T", policy, definition.Particle())
		}
	}
}

func TestDirectAllNamedStringAlternateExits(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, tc := range []byteAllDiagnosticCase{
			{"missing type before zero", `<xs:element name="v" type="r:Missing" minOccurs="0" maxOccurs="0"/>`, "", `type="r:Missing"`, "", diagnosticSchemaElementTypeUnresolvedCode, schemaElementTypeSpecRef(profile.version), 1, FailureInvalid, errSchemaElementTypeUnresolved},
			{"wrong kind", `<xs:element name="v" type="r:Wrong"/>`, `<xs:element name="Wrong" type="xs:string"/>`, `type="r:Wrong"`, `<xs:element name="Wrong"`, diagnosticSchemaElementTypeWrongKindCode, schemaElementTypeSpecRef(profile.version), 1, FailureInvalid, errSchemaElementTypeWrongKind},
			{"ambiguous type", `<xs:element name="v" type="r:Text"/>`, `<xs:simpleType name="Text"><xs:restriction base="xs:string"/></xs:simpleType><xs:simpleType name="Text"><xs:restriction base="xs:string"/></xs:simpleType>`, `<xs:simpleType name="Text"`, `<xs:simpleType name="Text"`, diagnosticSchemaGlobalDuplicateCode, schemaGlobalDuplicateSpecRef(profile.version), 2, FailureInvalid, errSchemaGlobalDeclarationDuplicate},
			{"cyclic base before zero", `<xs:element name="v" type="r:One" minOccurs="0" maxOccurs="0"/>`, `<xs:simpleType name="One"><xs:restriction base="r:Two"/></xs:simpleType><xs:simpleType name="Two"><xs:restriction base="r:One"/></xs:simpleType>`, `base="r:Two"`, `base="r:One"`, diagnosticSchemaSimpleTypeCycleCode, schemaSimpleTypeSpecRef(profile.version), 1, FailureInvalid, errSchemaSimpleTypeBaseCycle},
			{"duplicate surviving name", `<xs:element name="v" type="r:Text"/><xs:element name="v" type="r:Text"/>`, `<xs:simpleType name="Text"><xs:restriction base="xs:string"/></xs:simpleType>`, `<xs:element name="v"`, `<xs:element name="v"`, diagnosticSchemaElementReferenceDuplicateCode, schemaAllLimitedSpecRef(profile.version), 2, FailureInvalid, errSchemaAllMemberDuplicate},
			{"invalid occurrence", `<xs:element name="v" type="r:Text" maxOccurs="bad"/>`, `<xs:simpleType name="Text"><xs:restriction base="xs:string"/></xs:simpleType>`, `maxOccurs="bad"`, "", invalidSchemaCompositionCode, schemaParticleOccurrenceDatatypeSpecRef(profile.version), 1, FailureInvalid, nil},
			{"invalid whiteSpace before zero", `<xs:element name="v" type="r:Bad" minOccurs="0" maxOccurs="0"/>`, `<xs:simpleType name="Bad"><xs:restriction base="xs:string"><xs:whiteSpace value="broken"/></xs:restriction></xs:simpleType>`, `value="broken"`, "", InvalidStringWhiteSpaceCode, stringWhiteSpaceSpecRef(profile.version), 1, FailureInvalid, errInvalidStringWhiteSpaceValue},
			{"invalid inherited enumeration before zero", `<xs:element name="v" type="r:Bad" minOccurs="0" maxOccurs="0"/>`, `<xs:simpleType name="Base"><xs:restriction base="xs:string"><xs:enumeration value="one"/></xs:restriction></xs:simpleType><xs:simpleType name="Bad"><xs:restriction base="r:Base"><xs:enumeration value="two"/></xs:restriction></xs:simpleType>`, `value="two"`, `value="one"`, InvalidEnumerationRestrictionCode, enumerationSpecRef(profile.version, enumerationRestrictionRule), 1, FailureInvalid, errInvalidEnumerationRestriction},
			{"unsupported length before zero", `<xs:element name="v" type="r:Bad" minOccurs="0" maxOccurs="0"/>`, `<xs:simpleType name="Bad"><xs:restriction base="xs:string"><xs:length value="2"/></xs:restriction></xs:simpleType>`, `<xs:length`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.version, "decimal"), 1, FailureUnsupported, ErrUnsupported},
			{"unsupported pattern", `<xs:element name="v" type="r:Bad"/>`, `<xs:simpleType name="Bad"><xs:restriction base="xs:string"><xs:pattern value="a.*"/></xs:restriction></xs:simpleType>`, `<xs:pattern`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.version, "decimal"), 1, FailureUnsupported, ErrUnsupported},
			{"unsupported length through ref", `<xs:element ref="r:target"/>`, `<xs:element name="target" type="r:Bad"/><xs:simpleType name="Bad"><xs:restriction base="xs:string"><xs:length value="2"/></xs:restriction></xs:simpleType>`, `<xs:length`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.version, "decimal"), 1, FailureUnsupported, ErrUnsupported},
			{"unsupported inline length", `<xs:element name="v"><xs:simpleType><xs:restriction base="xs:string"><xs:length value="2"/></xs:restriction></xs:simpleType></xs:element>`, "", `<xs:length`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.version, "decimal"), 1, FailureUnsupported, ErrUnsupported},
			{"inline string", `<xs:element name="v"><xs:simpleType><xs:restriction base="xs:string"/></xs:simpleType></xs:element>`, "", `<xs:simpleType>`, "", UnsupportedSchemaSyntaxCode, newSchemaSyntaxUnsupportedForVersion(Loc{}, "", profile.version).SpecRef(), 1, FailureUnsupported, ErrUnsupported},
			{"named list", `<xs:element name="v" type="r:List"/>`, `<xs:simpleType name="List"><xs:list itemType="xs:string"/></xs:simpleType>`, `type="r:List"`, "", UnsupportedSchemaSyntaxCode, newSchemaSyntaxUnsupportedForVersion(Loc{}, "", profile.version).SpecRef(), 1, FailureUnsupported, ErrUnsupported},
			{"named union", `<xs:element name="v" type="r:Union"/>`, `<xs:simpleType name="Union"><xs:union memberTypes="xs:string"/></xs:simpleType>`, `type="r:Union"`, "", UnsupportedSchemaSyntaxCode, newSchemaSyntaxUnsupportedForVersion(Loc{}, "", profile.version).SpecRef(), 1, FailureUnsupported, ErrUnsupported},
			{"direct other family", `<xs:element name="v" type="xs:QName"/>`, "", `type="xs:QName"`, "", UnsupportedSchemaSyntaxCode, newSchemaSyntaxUnsupportedForVersion(Loc{}, "", profile.version).SpecRef(), 1, FailureUnsupported, ErrUnsupported},
			{"named other family", `<xs:element name="v" type="r:Other"/>`, `<xs:simpleType name="Other"><xs:restriction base="xs:QName"/></xs:simpleType>`, `type="r:Other"`, "", UnsupportedSchemaSyntaxCode, newSchemaSyntaxUnsupportedForVersion(Loc{}, "", profile.version).SpecRef(), 1, FailureUnsupported, ErrUnsupported},
		} {
			t.Run(profile.name+"/"+tc.name, func(t *testing.T) { checkByteAllDiagnostic(t, profile.policy, tc) })
		}
	}
}

func TestDirectAllNamedStringConsumerShapes(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, shape := range []struct{ name, member, extra string }{
			{"builtin", `<xs:element name="v" type="xs:string"/>`, ""},
			{"named", `<xs:element name="v" type="r:Named"/>`, `<xs:simpleType name="Named"><xs:restriction base="xs:string"/></xs:simpleType>`},
			{"inherited", `<xs:element name="v" type="r:Child"/>`, `<xs:simpleType name="Child"><xs:restriction base="r:Named"/></xs:simpleType><xs:simpleType name="Named"><xs:restriction base="xs:string"/></xs:simpleType>`},
			{"reference", `<xs:element ref="r:target"/>`, `<xs:element name="target" type="r:Named"/><xs:simpleType name="Named"><xs:restriction base="xs:string"/></xs:simpleType>`},
		} {
			t.Run(profile.name+"/"+shape.name, func(t *testing.T) {
				root := allParticleTestRoot(`<xs:all>`+shape.member+`</xs:all>`, `<xs:element name="root" type="r:Record"/>`+shape.extra)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				all := directAllFromSchema(t, schema)
				if len(all.Members()) != 1 {
					t.Fatalf("member count = %d", len(all.Members()))
				}
				assertDirectAllConsumerRejection(t, schema, all, profile.version)
			})
		}
	}
}
