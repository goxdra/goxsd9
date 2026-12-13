package goxsd9

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func namedAllRoot(version, members, declarations, owners string) string {
	return `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:named-all" targetNamespace="urn:named-all" version="` + version + `">
  <xs:group name="G"><xs:annotation><xs:documentation>ordered refs</xs:documentation></xs:annotation><xs:all>` + members + `</xs:all></xs:group>` + declarations + owners + `
</xs:schema>`
}

func namedAllDefinition(t *testing.T, schema Schema) AllParticle {
	t.Helper()
	groups := schema.FindKind(ComponentKindModelGroupDefinition, mustTestQName(t, "urn:named-all", "G"))
	if len(groups) != 1 {
		t.Fatalf("named all groups = %d, want one", len(groups))
	}
	definition, ok := groups[0].ModelGroupDefinition()
	if !ok || definition.ID() != groups[0].ID() {
		t.Fatalf("named all definition = %#v/%t", definition, ok)
	}
	all, ok := definition.Particle().(AllParticle)
	if !ok {
		t.Fatalf("named all particle = %T, want AllParticle", definition.Particle())
	}
	return all
}

//nolint:gocognit // Assert ordered public identity, exact copied bounds, and both consumer edges.
func TestNamedAllReferenceFactsAndCopies(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		wantRanges    []string
	}{
		{"Compatibility", "1.1", Compatibility, []string{"1/1", "2/18446744073709551616", "0/unbounded"}},
		{"Strict10", "1.0", Strict10, []string{"1/1", "0/1", "1/1"}},
		{"Strict11", "1.1", Strict11, []string{"1/1", "2/18446744073709551616", "0/unbounded"}},
	} {
		t.Run(profile.name, func(t *testing.T) {
			second := `<xs:element ref="g:second" minOccurs="2" maxOccurs="18446744073709551616"/>`
			third := `<xs:element ref="g:third" minOccurs="0" maxOccurs="unbounded"/>`
			if profile.policy == Strict10 {
				second = `<xs:element ref="g:second" minOccurs="0"/>`
				third = `<xs:element ref="g:third"/>`
			}
			members := `<xs:element ref="g:first"/>` + second + `<xs:element ref="g:omitted" minOccurs="0" maxOccurs="0"/>` + third
			declarations := `<xs:element name="first" type="xs:integer"/><xs:element name="second" type="g:Named"/><xs:element name="omitted" type="xs:boolean"/><xs:element name="third" type="xs:string"/><xs:simpleType name="Named"><xs:restriction base="xs:decimal"><xs:fractionDigits value="2"/></xs:restriction></xs:simpleType>`
			root := namedAllRoot(profile.version, members, declarations, `<xs:element name="root" type="xs:integer"/>`)
			var schema Schema
			for iteration := 0; iteration < 2; iteration++ {
				current, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if err != nil {
					t.Fatalf("parse named all: %v", err)
				}
				if iteration > 0 && !reflect.DeepEqual(schema.Components(), current.Components()) {
					t.Fatal("repeated named all build changed component order")
				}
				schema = current
			}
			all := namedAllDefinition(t, schema)
			if all.Loc() != namedGroupChoiceLoc(t, root, `<xs:all>`) || all.Occurrences().String() != "1/1" {
				t.Fatalf("all loc/range = %s/%s", all.Loc(), all.Occurrences())
			}
			particles := all.Members()
			if len(particles) != 3 {
				t.Fatalf("surviving members = %d, want 3", len(particles))
			}
			for index, name := range []string{"first", "second", "third"} {
				ref, ok := particles[index].(ElementReferenceParticle)
				if !ok {
					t.Fatalf("member %d = %T", index, particles[index])
				}
				wantQName := mustTestQName(t, "urn:named-all", name)
				targets := schema.FindKind(ComponentKindElementDeclaration, wantQName)
				if len(targets) != 1 || ref.Name() != wantQName || ref.Ref() != wantQName || ref.TargetID() != targets[0].ID() || ref.Occurrences().String() != profile.wantRanges[index] || ref.RefLoc() != namedGroupChoiceLoc(t, root, `ref="g:`+name+`"`) {
					t.Fatalf("member %d facts = %#v, target = %#v", index, ref, targets)
				}
			}
			namedTypes := schema.FindKind(ComponentKindSimpleTypeDefinition, mustTestQName(t, "urn:named-all", "Named"))
			secondTargets := schema.FindKind(ComponentKindElementDeclaration, mustTestQName(t, "urn:named-all", "second"))
			if len(namedTypes) != 1 || len(secondTargets) != 1 {
				t.Fatal("named target type identity is missing")
			}
			secondDeclaration, ok := secondTargets[0].ElementDeclaration()
			if !ok || secondDeclaration.DeclaredType() != mustTestQName(t, "urn:named-all", "Named") {
				t.Fatal("named member target lost its written type QName")
			}
			if typeID, hasType := secondDeclaration.TypeID(); !hasType || typeID != namedTypes[0].ID() {
				t.Fatal("named member target lost its type identity")
			}
			namedDefinition, ok := namedTypes[0].SimpleTypeDefinition()
			if !ok {
				t.Fatal("named member target has no simple-type view")
			}
			fractionLoc, hasFraction := namedDefinition.DigitFacets().FractionDigitsLoc()
			if !hasFraction || fractionLoc != namedGroupChoiceLoc(t, root, `value="2"`) {
				t.Fatalf("named member target facet provenance = %s/%t", fractionLoc, hasFraction)
			}
			before := schema.Components()
			particles[0] = nil
			minimum := all.Members()[1].Occurrences().Minimum()
			minimum.value.SetInt64(90)
			if all.Members()[0] == nil || all.Members()[1].Occurrences().String() != profile.wantRanges[1] || !reflect.DeepEqual(before, schema.Components()) {
				t.Fatal("caller mutation changed named all facts")
			}
			if err := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<g:root xmlns:g="urn:named-all">2</g:root>`))); err != nil {
				t.Fatalf("unrelated scalar validation: %v", err)
			}
			generated, err := GenerateGo(schema, "generated")
			if generated != nil || err == nil || !errors.Is(err, ErrUnsupported) {
				t.Fatalf("GenerateGo = %q/%v", generated, err)
			}
			diagnostic := requireDiagnostic(t, err)
			if diagnostic.Loc() != namedGroupChoiceLoc(t, root, `<xs:group name="G"`) || diagnostic.Class() != FailureUnsupported {
				t.Fatalf("GenerateGo diagnostic = %s", diagnostic)
			}
		})
	}
}

//nolint:gocognit // Each alternate exit checks the diagnostic and zero-schema contract.
func TestNamedAllMemberBoundaryDiagnostics(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.1", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, test := range []struct {
			name, members, declarations, marker, relatedMarker, code, spec string
			class                                                          FailureClass
			cause                                                          error
		}{
			{"missing before zero", `<xs:element ref="g:missing" minOccurs="0" maxOccurs="0"/>`, "", `ref="g:missing"`, "", diagnosticSchemaElementReferenceUnresolvedCode, schemaElementReferenceSpecRef(profile.edition), FailureInvalid, errSchemaElementReferenceUnresolved},
			{"wrong kind", `<xs:element ref="g:Wrong"/>`, `<xs:simpleType name="Wrong"><xs:restriction base="xs:string"/></xs:simpleType>`, `ref="g:Wrong"`, `<xs:simpleType name="Wrong"`, diagnosticSchemaElementReferenceWrongKindCode, schemaElementReferenceSpecRef(profile.edition), FailureInvalid, errSchemaElementReferenceWrongKind},
			{"duplicate before zero", `<xs:element ref="g:v"/><xs:element ref="g:v" minOccurs="0" maxOccurs="0"/>`, `<xs:element name="v" type="xs:string"/>`, `ref="g:v"`, `ref="g:v"`, diagnosticSchemaGroupReferenceChoiceUPACode, schemaGroupNonAmbiguousSpecRef(profile.edition), FailureInvalid, errSchemaGroupReferenceChoiceUPA},
			{"complex target dependency", `<xs:element ref="g:v"/>`, `<xs:element name="v" type="g:Complex"/><xs:complexType name="Complex"/>`, `type="g:Complex"`, "", UnsupportedSchemaSyntaxCode, newSchemaSyntaxUnsupportedForVersion(Loc{}, "", profile.edition).SpecRef(), FailureUnsupported, ErrUnsupported},
			{"final type dependency", `<xs:element ref="g:v"/>`, `<xs:element name="v" type="g:Child"/><xs:simpleType name="Child"><xs:restriction base="g:Base"/></xs:simpleType><xs:simpleType name="Base" final="restriction"><xs:restriction base="xs:integer"/></xs:simpleType>`, `base="g:Base"`, `final="restriction"`, diagnosticSchemaSimpleTypeBaseCode, schemaSimpleTypeRestrictionSpecRef(profile.edition), FailureInvalid, errSchemaSimpleTypeInvalidDerivation},
			{"ambiguous type before zero", `<xs:element ref="g:v" minOccurs="0" maxOccurs="0"/>`, `<xs:element name="v" type="g:Alias"/><xs:simpleType name="Alias"><xs:restriction base="xs:integer"/></xs:simpleType><xs:simpleType name="Alias"><xs:restriction base="xs:integer"/></xs:simpleType>`, `<xs:simpleType name="Alias"`, `<xs:simpleType name="Alias"`, diagnosticSchemaGlobalDuplicateCode, schemaGlobalDuplicateSpecRef(profile.edition), FailureInvalid, errSchemaGlobalDeclarationDuplicate},
			{"cyclic type before zero", `<xs:element ref="g:v" minOccurs="0" maxOccurs="0"/>`, `<xs:element name="v" type="g:First"/><xs:simpleType name="First"><xs:restriction base="g:Second"/></xs:simpleType><xs:simpleType name="Second"><xs:restriction base="g:First"/></xs:simpleType>`, `base="g:Second"`, `base="g:First"`, diagnosticSchemaSimpleTypeCycleCode, schemaSimpleTypeSpecRef(profile.edition), FailureInvalid, errSchemaSimpleTypeBaseCycle},
			{"untyped target before zero", `<xs:element ref="g:v" minOccurs="0" maxOccurs="0"/>`, `<xs:element name="v"/>`, `ref="g:v"`, `<xs:element name="v"`, UnsupportedSchemaSyntaxCode, schemaAllLimitedSpecRef(profile.edition), FailureUnsupported, errSchemaAllMemberScalar},
			{"inline target", `<xs:element ref="g:v"/>`, `<xs:element name="v"><xs:simpleType><xs:restriction base="xs:integer"/></xs:simpleType></xs:element>`, `ref="g:v"`, `<xs:element name="v"`, UnsupportedSchemaSyntaxCode, schemaAllLimitedSpecRef(profile.edition), FailureUnsupported, errSchemaAllMemberScalar},
			{"QName target", `<xs:element ref="g:v"/>`, `<xs:element name="v" type="xs:QName"/>`, `ref="g:v"`, `<xs:element name="v"`, UnsupportedSchemaSyntaxCode, schemaAllLimitedSpecRef(profile.edition), FailureUnsupported, errSchemaAllMemberScalar},
			{"NCName target before zero", `<xs:element ref="g:v" minOccurs="0" maxOccurs="0"/>`, `<xs:element name="v" type="xs:NCName"/>`, `ref="g:v"`, `<xs:element name="v"`, UnsupportedSchemaSyntaxCode, schemaAllLimitedSpecRef(profile.edition), FailureUnsupported, errSchemaAllMemberScalar},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedAllRoot(profile.version, test.members, test.declarations, "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if err == nil {
					t.Fatal("boundary exit returned a schema")
				}
				assertZeroSchema(t, schema)
				diagnostic := requireDiagnostic(t, err)
				primary := namedGroupChoiceLoc(t, root, test.marker)
				if test.name == "duplicate before zero" || test.name == "ambiguous type before zero" {
					primary = namedGroupLastLoc(t, root, test.marker)
				}
				if diagnostic.Code() != test.code || diagnostic.Class() != test.class || diagnostic.Loc() != primary || diagnostic.SpecRef() != test.spec || !errors.Is(err, test.cause) {
					t.Fatalf("diagnostic = %s, related=%v, spec=%q, cause=%v", diagnostic, diagnostic.Related(), diagnostic.SpecRef(), err)
				}
				if test.relatedMarker != "" {
					wantRelated := namedGroupChoiceLoc(t, root, test.relatedMarker)
					if !slicesContainLoc(diagnostic.Related(), wantRelated) {
						t.Fatalf("related = %v, want %s", diagnostic.Related(), wantRelated)
					}
				}
			})
		}
	}
}

func slicesContainLoc(locations []Loc, want Loc) bool {
	for _, loc := range locations {
		if loc == want {
			return true
		}
	}
	return false
}

func TestNamedAllComposedReferencesRetainIdentityAndDiscoveryOrder(t *testing.T) { //nolint:gocognit // Public graph, order, and identity assertions share fixtures.
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
	}{
		{"Compatibility", "1.1", Compatibility},
		{"Strict10", "1.0", Strict10},
		{"Strict11", "1.1", Strict11},
	} {
		t.Run(profile.name, func(t *testing.T) {
			root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:named-all" xmlns:o="urn:foreign" targetNamespace="urn:named-all" version="` + profile.version + `"><xs:include schemaLocation="child.xsd"/><xs:import namespace="urn:foreign" schemaLocation="foreign.xsd"/><xs:group name="G"><xs:all><xs:element ref="g:forward"/><xs:element ref="g:included"/><xs:element ref="o:foreign"/></xs:all></xs:group><xs:element name="forward" type="xs:integer"/></xs:schema>`
			child := `<xs:schema xmlns:xs="` + testXSDNamespace + `"><xs:element name="included" type="xs:decimal"/></xs:schema>`
			foreign := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:foreign"><xs:element name="foreign" type="xs:string"/></xs:schema>`
			fixtures := map[string]discoveryFixture{"child.xsd": {id: "child.xsd", contents: child}, "foreign.xsd": {id: "foreign.xsd", contents: foreign}}
			schema, err := discoverTestSchemaWithPolicy(t, root, fixtures, profile.policy)
			if err != nil {
				t.Fatalf("composed named all: %v", err)
			}
			components := schema.Components()
			if len(components) != 4 || components[0].Kind() != ComponentKindModelGroupDefinition || components[1].Name() != mustTestQName(t, "urn:named-all", "forward") || components[2].Name() != mustTestQName(t, "urn:named-all", "included") || components[3].Name() != mustTestQName(t, "urn:foreign", "foreign") {
				t.Fatalf("discovery/lexical order = %v", components)
			}
			members := namedAllDefinition(t, schema).Members()
			for index, target := range components[1:] {
				ref, ok := members[index].(ElementReferenceParticle)
				if !ok || ref.TargetID() != target.ID() || ref.RefLoc() != namedGroupChoiceLoc(t, root, []string{`ref="g:forward"`, `ref="g:included"`, `ref="o:foreign"`}[index]) {
					t.Fatalf("composed member %d = %#v, target = %v", index, members[index], target.ID())
				}
			}
		})
	}
}

func TestNamedAllInvisibleImportRetainsTargetLocation(t *testing.T) {
	root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:root"><xs:import namespace="urn:a" schemaLocation="a.xsd"/><xs:import namespace="urn:b" schemaLocation="b.xsd"/></xs:schema>`
	a := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:b="urn:b" targetNamespace="urn:a"><xs:group name="G"><xs:all><xs:element ref="b:target"/></xs:all></xs:group></xs:schema>`
	b := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:b"><xs:element name="target" type="xs:integer"/></xs:schema>`
	schema, err := discoverTestSchemaWithPolicy(t, root, map[string]discoveryFixture{"a.xsd": {id: "a.xsd", contents: a}, "b.xsd": {id: "b.xsd", contents: b}}, Strict11)
	assertNamedGroupSequenceReferenceDiagnostic(t, schema, err, schemaElementReferenceImportXSD11SpecRef, diagnosticSchemaElementReferenceNamespaceCode, errSchemaElementReferenceNamespace, complexContentTestSourceLoc(t, "a.xsd", a, `ref="b:target"`), []Loc{complexContentTestSourceLoc(t, "b.xsd", b, `<xs:element name="target"`)})
}

//nolint:gocognit // Each excluded placement asserts its separate located diagnostic.
func TestNamedAllReferencePlacementsStayExcluded(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.1", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, test := range []struct {
			name, owner, marker string
			class               FailureClass
			code                string
			cause               error
		}{
			{"direct", `<xs:complexType name="Owner"><xs:group ref="g:G"/></xs:complexType>`, `ref="g:G"`, FailureUnsupported, UnsupportedSchemaSyntaxCode, errSchemaNamedAllTargetUnsupported},
			{"direct optional", `<xs:complexType name="Owner"><xs:group ref="g:G" minOccurs="0"/></xs:complexType>`, `ref="g:G"`, FailureUnsupported, UnsupportedSchemaSyntaxCode, errSchemaNamedAllTargetUnsupported},
			{"direct zero", `<xs:complexType name="Owner"><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/></xs:complexType>`, `ref="g:G"`, FailureUnsupported, UnsupportedSchemaSyntaxCode, errSchemaNamedAllTargetUnsupported},
			{"sequence zero", `<xs:complexType name="Owner"><xs:sequence><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/></xs:sequence></xs:complexType>`, `ref="g:G"`, FailureUnsupported, UnsupportedSchemaSyntaxCode, errSchemaNamedAllTargetUnsupported},
			{"choice zero", `<xs:complexType name="Owner"><xs:choice><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/></xs:choice></xs:complexType>`, `ref="g:G"`, FailureUnsupported, UnsupportedSchemaSyntaxCode, errSchemaNamedAllTargetUnsupported},
			{"inline sequence zero", `<xs:element name="root"><xs:complexType><xs:sequence><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/></xs:sequence></xs:complexType></xs:element>`, `ref="g:G"`, FailureUnsupported, UnsupportedSchemaSyntaxCode, errSchemaNamedAllTargetUnsupported},
			{"other group choice zero", `<xs:group name="Other"><xs:choice><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/></xs:choice></xs:group>`, `ref="g:G"`, FailureUnsupported, UnsupportedSchemaSyntaxCode, errSchemaNamedAllTargetUnsupported},
			{"direct repeat invalid", `<xs:complexType name="Owner"><xs:group ref="g:G" maxOccurs="2"/></xs:complexType>`, `ref="g:G"`, FailureInvalid, invalidSchemaCompositionCode, nil},
			{"sequence invalid", `<xs:complexType name="Owner"><xs:sequence><xs:group ref="g:G"/></xs:sequence></xs:complexType>`, `ref="g:G"`, FailureInvalid, invalidSchemaCompositionCode, nil},
			{"choice invalid", `<xs:complexType name="Owner"><xs:choice><xs:group ref="g:G"/></xs:choice></xs:complexType>`, `ref="g:G"`, FailureInvalid, invalidSchemaCompositionCode, nil},
			{"inline sequence invalid", `<xs:element name="root"><xs:complexType><xs:sequence><xs:group ref="g:G"/></xs:sequence></xs:complexType></xs:element>`, `ref="g:G"`, FailureInvalid, invalidSchemaCompositionCode, nil},
			{"inline choice invalid", `<xs:element name="root"><xs:complexType><xs:choice><xs:group ref="g:G"/></xs:choice></xs:complexType></xs:element>`, `ref="g:G"`, FailureInvalid, invalidSchemaCompositionCode, nil},
			{"other group sequence invalid", `<xs:group name="Other"><xs:sequence><xs:group ref="g:G"/></xs:sequence></xs:group>`, `ref="g:G"`, FailureInvalid, invalidSchemaCompositionCode, nil},
			{"other group choice invalid", `<xs:group name="Other"><xs:choice><xs:group ref="g:G"/></xs:choice></xs:group>`, `ref="g:G"`, FailureInvalid, invalidSchemaCompositionCode, nil},
			{"extension", `<xs:complexType name="Base"/><xs:complexType name="Owner"><xs:complexContent><xs:extension base="g:Base"><xs:group ref="g:G"/></xs:extension></xs:complexContent></xs:complexType>`, `ref="g:G"`, FailureUnsupported, UnsupportedSchemaSyntaxCode, errSchemaNamedAllTargetUnsupported},
			{"extension zero", `<xs:complexType name="Base"/><xs:complexType name="Owner"><xs:complexContent><xs:extension base="g:Base"><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/></xs:extension></xs:complexContent></xs:complexType>`, `ref="g:G"`, FailureUnsupported, UnsupportedSchemaSyntaxCode, errSchemaNamedAllTargetUnsupported},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedAllRoot(profile.version, "", "", test.owner)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if err == nil {
					t.Fatal("excluded reference returned a schema")
				}
				assertZeroSchema(t, schema)
				diagnostic := requireDiagnostic(t, err)
				want := namedGroupChoiceLoc(t, root, test.marker)
				wantSpec := schemaAllLimitedSpecRef(profile.edition)
				if strings.Contains(test.name, "zero") {
					wantSpec = schemaModelGroupReferenceSpecRef(profile.edition)
				}
				if diagnostic.Class() != test.class || diagnostic.Code() != test.code || diagnostic.Loc() != want || diagnostic.SpecRef() != wantSpec || !slicesContainLoc(diagnostic.Related(), namedGroupChoiceLoc(t, root, `<xs:group name="G"`)) {
					t.Fatalf("diagnostic = %s, related=%v, spec=%q, cause=%v", diagnostic, diagnostic.Related(), diagnostic.SpecRef(), err)
				}
				if test.cause != nil && !errors.Is(err, test.cause) {
					t.Fatalf("lost cause %v: %v", test.cause, err)
				}
			})
		}
	}
}

func TestNamedAllSyntaxAndEditionBounds(t *testing.T) { //nolint:gocognit // Each policy and bound has a distinct public outcome.
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, authored := range []string{` minOccurs="1"`, ` maxOccurs="1"`} {
			t.Run(profile.name+"/outer"+authored, func(t *testing.T) {
				root := strings.Replace(namedAllRoot(profile.version, "", "", ""), `<xs:all>`, `<xs:all`+authored+`>`, 1)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				if d.Class() != FailureInvalid || d.Code() != invalidSchemaCompositionCode || d.Loc() != namedGroupChoiceLoc(t, root, strings.TrimSpace(authored)) || d.SpecRef() != schemaAllLimitedSpecRef(profile.edition) || len(d.Related()) != 0 || errors.Is(err, ErrUnsupported) {
					t.Fatalf("authored named all bound = %s, related=%v, cause=%v", d, d.Related(), err)
				}
			})
		}
		for _, test := range []struct{ name, member, marker string }{
			{"repeated maximum", `<xs:element ref="g:v" maxOccurs="2"/>`, `maxOccurs="2"`},
			{"repeated minimum", `<xs:element ref="g:v" minOccurs="2" maxOccurs="2"/>`, `minOccurs="2"`},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedAllRoot(profile.version, test.member, `<xs:element name="v" type="xs:integer"/>`, "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if profile.policy != Strict10 {
					if err != nil || len(namedAllDefinition(t, schema).Members()) != 1 {
						t.Fatalf("XSD 1.1 member range = %v/%v", schema, err)
					}
					return
				}
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				if d.Class() != FailureUnsupported || d.Code() != diagnosticSchemaAllOccurrenceVersionCode || d.Loc() != namedGroupChoiceLoc(t, root, test.marker) || d.SpecRef() != schemaSyntaxSpecRefForVersion(XSDVersion11) || !errors.Is(err, errLanguagePolicyMismatch) || !errors.Is(err, ErrUnsupported) {
					t.Fatalf("Strict10 member bound = %s, spec=%q, cause=%v", d, d.SpecRef(), err)
				}
			})
		}
	}
}

func TestNamedAllNestedGroupReferenceBoundary(t *testing.T) { //nolint:gocognit // Test alternate exits across policies and target kinds.
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, test := range []struct {
			name, member, other, marker string
		}{
			{"all target", `<xs:group ref="g:Other"/>`, `<xs:group name="Other"><xs:all/></xs:group>`, `ref="g:Other"`},
			{"nonall target", `<xs:group ref="g:Other"/>`, `<xs:group name="Other"><xs:choice/></xs:group>`, `ref="g:Other"`},
			{"invalid fixed bound", `<xs:group ref="g:Other" minOccurs="0" maxOccurs="0"/>`, `<xs:group name="Other"><xs:all/></xs:group>`, `minOccurs="0"`},
			{"cycle", `<xs:group ref="g:G"/>`, "", `ref="g:G"`},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedAllRoot(profile.version, test.member, test.other, "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				if profile.policy == Strict10 {
					if d.Class() != FailureInvalid || d.Code() != invalidSchemaCompositionCode || d.Loc() != namedGroupChoiceLoc(t, root, test.marker) || d.SpecRef() != schemaAllLimitedSpecRef(XSDVersion10) {
						t.Fatalf("Strict10 nested group = %s, spec=%q", d, d.SpecRef())
					}
					return
				}
				wantClass, wantCode, wantSpec, wantMarker, wantCause := FailureUnsupported, UnsupportedSchemaSyntaxCode, schemaAllLimitedSpecRef(profile.edition), test.marker, errSchemaNamedAllTargetUnsupported
				var wantRelated []Loc
				if test.other != "" && test.name != "invalid fixed bound" {
					wantRelated = []Loc{namedGroupChoiceLoc(t, root, `<xs:group name="Other"`)}
				}
				if test.name == "nonall target" || test.name == "invalid fixed bound" {
					wantClass, wantCode, wantCause = FailureInvalid, invalidSchemaCompositionCode, nil
				}
				if test.name == "invalid fixed bound" {
					wantRelated = nil
				}
				if test.name == "cycle" {
					wantClass, wantCode, wantSpec, wantCause = FailureInvalid, diagnosticSchemaModelGroupReferenceCycleCode, "xsd11-structures#mg-props-correct", errSchemaModelGroupReferenceCycle
					wantRelated = []Loc{namedGroupChoiceLoc(t, root, `<xs:group name="G"`)}
				}
				if d.Class() != wantClass || d.Code() != wantCode || d.Loc() != namedGroupChoiceLoc(t, root, wantMarker) || d.SpecRef() != wantSpec || !reflect.DeepEqual(d.Related(), wantRelated) || wantCause != nil && !errors.Is(err, wantCause) {
					t.Fatalf("nested group = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
				}
			})
		}
	}
}

func TestNamedAllDirectAllGroupReferenceBoundary(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		t.Run(profile.name, func(t *testing.T) {
			root := namedAllRoot(profile.version, "", "", `<xs:complexType name="Owner"><xs:all><xs:group ref="g:G"/></xs:all></xs:complexType>`)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertZeroSchema(t, schema)
			d := requireDiagnostic(t, err)
			wantClass, wantCode := FailureUnsupported, UnsupportedSchemaSyntaxCode
			wantRelated := []Loc{namedGroupChoiceLoc(t, root, `<xs:group name="G"`)}
			if profile.policy == Strict10 {
				wantClass, wantCode, wantRelated = FailureInvalid, invalidSchemaCompositionCode, nil
			}
			if d.Class() != wantClass || d.Code() != wantCode || d.Loc() != namedGroupChoiceLoc(t, root, `ref="g:G"`) || d.SpecRef() != schemaAllLimitedSpecRef(profile.edition) || !reflect.DeepEqual(d.Related(), wantRelated) {
				t.Fatalf("direct all group ref = %s, related=%v, spec=%q", d, d.Related(), d.SpecRef())
			}
			if profile.policy != Strict10 && !errors.Is(err, errSchemaNamedAllTargetUnsupported) {
				t.Fatalf("lost excluded-target cause: %v", err)
			}
		})
	}
}

func TestNamedAllSubstitutionOverlapBeforeOmission(t *testing.T) { //nolint:gocognit // Blocked and unblocked affiliations are checked per policy.
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, blocked := range []bool{false, true} {
			name := "overlap"
			headBlock := ""
			if blocked {
				name, headBlock = "blocked", ` block="substitution"`
			}
			t.Run(profile.name+"/"+name, func(t *testing.T) {
				members := `<xs:element ref="g:head"/><xs:element ref="g:member" minOccurs="0" maxOccurs="0"/>`
				declarations := `<xs:element name="head" type="xs:integer"` + headBlock + `/><xs:element name="member" type="xs:integer" substitutionGroup="g:head"/>`
				root := namedAllRoot(profile.version, members, declarations, "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if blocked {
					if err != nil || len(namedAllDefinition(t, schema).Members()) != 1 {
						t.Fatalf("blocked substitution = %v/%v", schema, err)
					}
					return
				}
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				if d.Class() != FailureInvalid || d.Code() != diagnosticSchemaGroupReferenceChoiceUPACode || d.Loc() != namedGroupChoiceLoc(t, root, `ref="g:member"`) || d.SpecRef() != schemaGroupNonAmbiguousSpecRef(profile.edition) || !errors.Is(err, errSchemaGroupReferenceChoiceUPA) || !slicesContainLoc(d.Related(), namedGroupChoiceLoc(t, root, `ref="g:head"`)) || !slicesContainLoc(d.Related(), namedGroupChoiceLoc(t, root, `substitutionGroup="g:head"`)) {
					t.Fatalf("substitution overlap = %s, related=%v, cause=%v", d, d.Related(), err)
				}
			})
		}
	}
}

//nolint:gocognit // Every direct owner shape must wait for the same member overlap check.
func TestNamedAllExcludedOwnerWaitsForMemberOverlap(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, memberCase := range []struct {
			name, members, declarations, first, later string
			related                                   []string
		}{
			{"duplicate", `<xs:element ref="g:v"/><xs:element ref="g:v"/>`, `<xs:element name="v" type="xs:string"/>`, `ref="g:v"`, `ref="g:v"`, []string{`ref="g:v"`, `<xs:element name="v"`}},
			{"substitution", `<xs:element ref="g:head"/><xs:element ref="g:member"/>`, `<xs:element name="head" type="xs:integer"/><xs:element name="member" type="xs:integer" substitutionGroup="g:head"/>`, `ref="g:head"`, `ref="g:member"`, []string{`ref="g:head"`, `<xs:element name="head"`, `<xs:element name="member"`, `substitutionGroup="g:head"`}},
		} {
			for _, shape := range []struct{ name, open, close string }{
				{"named sequence", `<xs:complexType name="Owner"><xs:sequence>`, `</xs:sequence></xs:complexType>`},
				{"named choice", `<xs:complexType name="Owner"><xs:choice>`, `</xs:choice></xs:complexType>`},
				{"inline sequence", `<xs:element name="root"><xs:complexType><xs:sequence>`, `</xs:sequence></xs:complexType></xs:element>`},
				{"inline choice", `<xs:element name="root"><xs:complexType><xs:choice>`, `</xs:choice></xs:complexType></xs:element>`},
			} {
				for _, bounds := range []struct{ name, text string }{
					{"default", ""},
					{"zero", ` minOccurs="0" maxOccurs="0"`},
				} {
					t.Run(profile.name+"/"+memberCase.name+"/"+shape.name+"/"+bounds.name, func(t *testing.T) {
						owner := shape.open + `<xs:group ref="g:G"` + bounds.text + `/>` + shape.close
						root := namedAllRoot(profile.version, memberCase.members, memberCase.declarations, owner)
						schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
						assertZeroSchema(t, schema)
						d := requireDiagnostic(t, err)
						primary := namedGroupChoiceLoc(t, root, memberCase.later)
						if memberCase.name == "duplicate" {
							primary = namedGroupLastLoc(t, root, memberCase.later)
						}
						wantRelated := make([]Loc, 0, len(memberCase.related))
						for _, marker := range memberCase.related {
							wantRelated = append(wantRelated, namedGroupChoiceLoc(t, root, marker))
						}
						if d.Class() != FailureInvalid || d.Code() != diagnosticSchemaGroupReferenceChoiceUPACode || d.Loc() != primary || d.SpecRef() != schemaGroupNonAmbiguousSpecRef(profile.edition) || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, errSchemaGroupReferenceChoiceUPA) {
							t.Fatalf("overlap before owner exclusion = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
						}
					})
				}
			}
		}
	}
}

//nolint:gocognit // Derived bases retain the same member and base dependency order.
func TestNamedAllExcludedOwnerDerivedBasePrecedence(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, derivation := range []struct{ name, body string }{
			{"extension", `<xs:complexType name="Derived"><xs:complexContent><xs:extension base="g:Base"/></xs:complexContent></xs:complexType>`},
			{"restriction", `<xs:complexType name="Derived"><xs:complexContent><xs:restriction base="g:Base"><xs:anyAttribute namespace="##other" processContents="lax"/></xs:restriction></xs:complexContent></xs:complexType>`},
		} {
			for _, memberCase := range []struct{ name, members, declarations, later string }{
				{"valid", `<xs:element ref="g:v"/>`, `<xs:element name="v" type="xs:string"/>`, ""},
				{"duplicate", `<xs:element ref="g:v"/><xs:element ref="g:v"/>`, `<xs:element name="v" type="xs:string"/>`, `ref="g:v"`},
				{"substitution", `<xs:element ref="g:head"/><xs:element ref="g:member"/>`, `<xs:element name="head" type="xs:integer"/><xs:element name="member" type="xs:integer" substitutionGroup="g:head"/>`, `ref="g:member"`},
			} {
				t.Run(profile.name+"/"+derivation.name+"/"+memberCase.name, func(t *testing.T) {
					base := `<xs:complexType name="Base"><xs:sequence><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/></xs:sequence></xs:complexType>`
					root := namedAllRoot(profile.version, memberCase.members, memberCase.declarations, base+derivation.body)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertZeroSchema(t, schema)
					d := requireDiagnostic(t, err)
					wantClass, wantCode, wantLoc, wantSpec, wantCause := FailureUnsupported, UnsupportedSchemaSyntaxCode, namedGroupChoiceLoc(t, root, `ref="g:G"`), schemaModelGroupReferenceSpecRef(profile.edition), errSchemaNamedAllTargetUnsupported
					wantRelated := []Loc{namedGroupChoiceLoc(t, root, `<xs:group name="G"`)}
					if memberCase.name == "duplicate" {
						wantClass, wantCode, wantLoc, wantSpec, wantCause = FailureInvalid, diagnosticSchemaGroupReferenceChoiceUPACode, namedGroupLastLoc(t, root, `ref="g:v"`), schemaGroupNonAmbiguousSpecRef(profile.edition), errSchemaGroupReferenceChoiceUPA
						wantRelated = []Loc{namedGroupChoiceLoc(t, root, `ref="g:v"`), namedGroupChoiceLoc(t, root, `<xs:element name="v"`)}
					}
					if memberCase.name == "substitution" {
						wantClass, wantCode, wantLoc, wantSpec, wantCause = FailureInvalid, diagnosticSchemaGroupReferenceChoiceUPACode, namedGroupChoiceLoc(t, root, memberCase.later), schemaGroupNonAmbiguousSpecRef(profile.edition), errSchemaGroupReferenceChoiceUPA
						wantRelated = []Loc{namedGroupChoiceLoc(t, root, `ref="g:head"`), namedGroupChoiceLoc(t, root, `<xs:element name="head"`), namedGroupChoiceLoc(t, root, `<xs:element name="member"`), namedGroupChoiceLoc(t, root, `substitutionGroup="g:head"`)}
					}
					if d.Class() != wantClass || d.Code() != wantCode || d.Loc() != wantLoc || d.SpecRef() != wantSpec || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, wantCause) {
						t.Fatalf("derived base precedence = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
					}
				})
			}
		}
	}
}

func TestNamedAllExcludedOwnerPreservesEarlierNonAllExit(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, firstAll := range []bool{false, true} {
			name, refs := "nonall first", `<xs:group ref="g:Other"/><xs:group ref="g:G"/>`
			if firstAll {
				name, refs = "all first", `<xs:group ref="g:G"/><xs:group ref="g:Other"/>`
			}
			t.Run(profile.name+"/"+name, func(t *testing.T) {
				root := namedAllRoot(profile.version, `<xs:element ref="g:v"/><xs:element ref="g:v"/>`, `<xs:element name="v" type="xs:string"/><xs:group name="Other"><xs:choice/></xs:group>`, `<xs:complexType name="Owner"><xs:sequence>`+refs+`</xs:sequence></xs:complexType>`)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				wantClass, wantCode, wantLoc, wantSpec, wantCause := FailureUnsupported, UnsupportedSchemaSyntaxCode, namedGroupChoiceLoc(t, root, `ref="g:Other"`), newSchemaSyntaxUnsupported(Loc{}, "").SpecRef(), ErrUnsupported
				var wantRelated []Loc
				if firstAll {
					wantClass, wantCode, wantLoc, wantSpec, wantCause = FailureInvalid, diagnosticSchemaGroupReferenceChoiceUPACode, namedGroupLastLoc(t, root, `ref="g:v"`), schemaGroupNonAmbiguousSpecRef(profile.edition), errSchemaGroupReferenceChoiceUPA
					wantRelated = []Loc{namedGroupChoiceLoc(t, root, `ref="g:v"`), namedGroupChoiceLoc(t, root, `<xs:element name="v"`)}
				}
				if d.Class() != wantClass || d.Code() != wantCode || d.Loc() != wantLoc || d.SpecRef() != wantSpec || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, wantCause) {
					t.Fatalf("ordered excluded refs = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
				}
			})
		}
	}
}

func TestNamedAllExcludedOwnerMemberResolutionAndScalarGate(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, test := range []struct {
			name, members, declarations, marker, related, code, spec string
			class                                                    FailureClass
			cause                                                    error
		}{
			{"unresolved member", `<xs:element ref="g:missing" minOccurs="0" maxOccurs="0"/>`, "", `ref="g:missing"`, "", diagnosticSchemaElementReferenceUnresolvedCode, schemaElementReferenceSpecRef(profile.edition), FailureInvalid, errSchemaElementReferenceUnresolved},
			{"anonymous scalar member", `<xs:element ref="g:v" minOccurs="0" maxOccurs="0"/>`, `<xs:element name="v"><xs:simpleType><xs:restriction base="xs:nonNegativeInteger"/></xs:simpleType></xs:element>`, `ref="g:v"`, `<xs:element name="v"`, UnsupportedSchemaSyntaxCode, schemaAllLimitedSpecRef(profile.edition), FailureUnsupported, errSchemaAllMemberScalar},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				owner := `<xs:complexType name="Owner"><xs:sequence><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/></xs:sequence></xs:complexType>`
				root := namedAllRoot(profile.version, test.members, test.declarations, owner)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				var wantRelated []Loc
				if test.related != "" {
					wantRelated = []Loc{namedGroupChoiceLoc(t, root, test.related)}
				}
				if d.Class() != test.class || d.Code() != test.code || d.Loc() != namedGroupChoiceLoc(t, root, test.marker) || d.SpecRef() != test.spec || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, test.cause) {
					t.Fatalf("member before owner exclusion = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
				}
			})
		}
	}
}

func TestNamedAllReferenceResolutionBeforeUnsupported(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, test := range []struct {
			name, owner, declarations, marker, related, code string
			cause                                            error
		}{
			{"direct missing zero", `<xs:complexType name="Owner"><xs:group ref="g:Missing" minOccurs="0" maxOccurs="0"/></xs:complexType>`, "", `ref="g:Missing"`, "", diagnosticSchemaModelGroupReferenceUnresolvedCode, errSchemaModelGroupReferenceUnresolved},
			{"sequence missing", `<xs:complexType name="Owner"><xs:sequence><xs:group ref="g:Missing"/></xs:sequence></xs:complexType>`, "", `ref="g:Missing"`, "", diagnosticSchemaModelGroupReferenceUnresolvedCode, errSchemaModelGroupReferenceUnresolved},
			{"inline choice wrong kind", `<xs:element name="root"><xs:complexType><xs:choice><xs:group ref="g:Wrong"/></xs:choice></xs:complexType></xs:element>`, `<xs:element name="Wrong" type="xs:integer"/>`, `ref="g:Wrong"`, `<xs:element name="Wrong"`, diagnosticSchemaModelGroupReferenceWrongKindCode, errSchemaModelGroupReferenceWrongKind},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedAllRoot(profile.version, "", test.declarations, test.owner)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				var wantRelated []Loc
				if test.related != "" {
					wantRelated = []Loc{namedGroupChoiceLoc(t, root, test.related)}
				}
				if d.Class() != FailureInvalid || d.Code() != test.code || d.Loc() != namedGroupChoiceLoc(t, root, test.marker) || d.SpecRef() != schemaModelGroupReferenceSpecRef(profile.edition) || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, test.cause) {
					t.Fatalf("reference dependency = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
				}
			})
		}
	}
}

func TestNamedAllReferenceGraphVisibilityAndChameleon(t *testing.T) {
	for _, test := range []struct {
		name, root, first, second string
		class                     FailureClass
		code, spec                string
		cause                     error
	}{
		{
			name:   "visible imported all target",
			root:   `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:b="urn:b" targetNamespace="urn:a"><xs:import namespace="urn:b" schemaLocation="b.xsd"/><xs:complexType name="Owner"><xs:group ref="b:G"/></xs:complexType></xs:schema>`,
			second: `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:b"><xs:group name="G"><xs:all/></xs:group></xs:schema>`,
			class:  FailureUnsupported, code: UnsupportedSchemaSyntaxCode, spec: schemaAllLimitedSpecRef(XSDVersion11), cause: errSchemaNamedAllTargetUnsupported,
		},
		{
			name:   "invisible sibling imported all target",
			root:   `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:root"><xs:import namespace="urn:a" schemaLocation="a.xsd"/><xs:import namespace="urn:b" schemaLocation="b.xsd"/></xs:schema>`,
			first:  `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:b="urn:b" targetNamespace="urn:a"><xs:complexType name="Owner"><xs:group ref="b:G"/></xs:complexType></xs:schema>`,
			second: `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:b"><xs:group name="G"><xs:all/></xs:group></xs:schema>`,
			class:  FailureInvalid, code: diagnosticSchemaModelGroupReferenceNamespaceCode, spec: schemaModelGroupReferenceImportXSD11SpecRef, cause: errSchemaModelGroupReferenceNamespace,
		},
		{
			name:   "chameleon included all target",
			root:   `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:a" targetNamespace="urn:a"><xs:include schemaLocation="b.xsd"/><xs:complexType name="Owner"><xs:group ref="g:G"/></xs:complexType></xs:schema>`,
			second: `<xs:schema xmlns:xs="` + testXSDNamespace + `"><xs:group name="G"><xs:all/></xs:group></xs:schema>`,
			class:  FailureUnsupported, code: UnsupportedSchemaSyntaxCode, spec: schemaAllLimitedSpecRef(XSDVersion11), cause: errSchemaNamedAllTargetUnsupported,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixtures := map[string]discoveryFixture{"b.xsd": {id: "b.xsd", contents: test.second}}
			if test.first != "" {
				fixtures["a.xsd"] = discoveryFixture{id: "a.xsd", contents: test.first}
			}
			schema, err := discoverTestSchemaWithPolicy(t, test.root, fixtures, Strict11)
			assertZeroSchema(t, schema)
			d := requireDiagnostic(t, err)
			primarySource, primaryInput := "root.xsd", test.root
			if test.first != "" {
				primarySource, primaryInput = "a.xsd", test.first
			}
			marker := `ref="b:G"`
			if test.name == "chameleon included all target" {
				marker = `ref="g:G"`
			}
			wantPrimary := complexContentTestSourceLoc(t, SourceID(primarySource), primaryInput, marker)
			wantRelated := []Loc{complexContentTestSourceLoc(t, "b.xsd", test.second, `<xs:group name="G"`)}
			if d.Class() != test.class || d.Code() != test.code || d.Loc() != wantPrimary || d.SpecRef() != test.spec || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, test.cause) {
				t.Fatalf("graph target = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
			}
		})
	}
}

func TestNamedAllExcludedMemberShapes(t *testing.T) { //nolint:gocognit // Matrix checks each excluded child and selected edition.
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, test := range []struct {
			name, member, marker string
			class                FailureClass
			code                 string
		}{
			{"local typed", `<xs:element name="local" type="xs:integer"/>`, `<xs:all>`, FailureUnsupported, UnsupportedSchemaSyntaxCode},
			{"local anonymous", `<xs:element name="local"><xs:simpleType><xs:restriction base="xs:integer"/></xs:simpleType></xs:element>`, `<xs:all>`, FailureUnsupported, UnsupportedSchemaSyntaxCode},
			{"wildcard", `<xs:any/>`, `<xs:any`, FailureUnsupported, UnsupportedSchemaSyntaxCode},
			{"nested sequence", `<xs:sequence/>`, `<xs:sequence`, FailureInvalid, invalidSchemaCompositionCode},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedAllRoot(profile.version, test.member, "", "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				wantSpec := schemaAllLimitedSpecRef(profile.edition)
				if strings.HasPrefix(test.name, "local") {
					wantSpec = newSchemaSyntaxUnsupportedForVersion(Loc{}, "", profile.edition).SpecRef()
				}
				if test.name == "wildcard" {
					wantSpec = newSchemaSyntaxUnsupportedForVersion(Loc{}, "", profile.edition).SpecRef()
				}
				if test.name == "wildcard" && profile.policy == Strict10 {
					wantSpec = schemaSyntaxSpecRefForVersion(XSDVersion11)
				}
				if d.Class() != test.class || d.Code() != test.code || d.Loc() != namedGroupChoiceLoc(t, root, test.marker) || d.SpecRef() != wantSpec || len(d.Related()) != 0 {
					t.Fatalf("excluded member = %s, spec=%q, related=%v", d, d.SpecRef(), d.Related())
				}
				if test.class == FailureUnsupported && !errors.Is(err, ErrUnsupported) {
					t.Fatalf("excluded member lost unsupported cause: %v", err)
				}
			})
		}
	}
}
