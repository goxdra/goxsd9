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

//nolint:gocognit // Compare every authored extension range with the all-group bound.
func TestNamedAllExtensionReferenceOccurrenceBoundary(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, owner := range []struct{ name, wrapStart, wrapEnd string }{
			{"named", `<xs:complexType name="Owner"><xs:complexContent><xs:extension base="g:Base">`, `</xs:extension></xs:complexContent></xs:complexType>`},
			{"inline", `<xs:element name="root"><xs:complexType><xs:complexContent><xs:extension base="g:Base">`, `</xs:extension></xs:complexContent></xs:complexType></xs:element>`},
		} {
			for _, bounds := range []struct {
				name, text string
				invalid    bool
			}{
				{"default", "", false},
				{"optional", ` minOccurs="0"`, false},
				{"zero", ` minOccurs="0" maxOccurs="0"`, false},
				{"finite repeat", ` maxOccurs="2"`, true},
				{"repeated minimum", ` minOccurs="2" maxOccurs="2"`, true},
				{"zero to two", ` minOccurs="0" maxOccurs="2"`, true},
				{"unbounded", ` maxOccurs="unbounded"`, true},
			} {
				t.Run(profile.name+"/"+owner.name+"/"+bounds.name, func(t *testing.T) {
					root := namedAllRoot(profile.version, "", `<xs:complexType name="Base"/>`, owner.wrapStart+`<xs:group ref="g:G"`+bounds.text+`/>`+owner.wrapEnd)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertZeroSchema(t, schema)
					d := requireDiagnostic(t, err)
					wantClass, wantCode, wantSpec := FailureUnsupported, UnsupportedSchemaSyntaxCode, schemaAllLimitedSpecRef(profile.edition)
					if bounds.name == "zero" {
						wantSpec = schemaModelGroupReferenceSpecRef(profile.edition)
					}
					if bounds.invalid {
						wantClass, wantCode = FailureInvalid, invalidSchemaCompositionCode
					}
					wantRelated := []Loc{namedGroupChoiceLoc(t, root, `<xs:group name="G"`)}
					if d.Class() != wantClass || d.Code() != wantCode || d.Loc() != namedGroupChoiceLoc(t, root, `ref="g:G"`) || d.SpecRef() != wantSpec || !reflect.DeepEqual(d.Related(), wantRelated) {
						t.Fatalf("extension range = %s, related=%v, spec=%q", d, d.Related(), d.SpecRef())
					}
					if bounds.invalid && (d.Unwrap() != nil || errors.Is(err, ErrUnsupported)) || !bounds.invalid && !errors.Is(err, errSchemaNamedAllTargetUnsupported) {
						t.Fatalf("extension range cause = %v", err)
					}
				})
			}
		}
	}
}

//nolint:gocognit // Each direct owner and omission shape must resolve authored siblings.
func TestNamedAllExcludedOwnerSiblingDependencies(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, sibling := range []struct {
			name, term, declarations, marker, related, code, spec string
			cause                                                 error
		}{
			{"missing element ref", `<xs:element ref="g:Missing"/>`, "", `ref="g:Missing"`, "", diagnosticSchemaElementReferenceUnresolvedCode, schemaElementReferenceSpecRef(profile.edition), errSchemaElementReferenceUnresolved},
			{"wrong-kind element ref", `<xs:element ref="g:Wrong"/>`, `<xs:simpleType name="Wrong"><xs:restriction base="xs:integer"/></xs:simpleType>`, `ref="g:Wrong"`, `<xs:simpleType name="Wrong"`, diagnosticSchemaElementReferenceWrongKindCode, schemaElementReferenceSpecRef(profile.edition), errSchemaElementReferenceWrongKind},
			{"missing local type", `<xs:element name="v" type="g:Missing"/>`, "", `type="g:Missing"`, "", diagnosticSchemaElementTypeUnresolvedCode, schemaElementTypeSpecRef(profile.edition), errSchemaElementTypeUnresolved},
			{"wrong-kind local type", `<xs:element name="v" type="g:Wrong"/>`, `<xs:element name="Wrong" type="xs:integer"/>`, `type="g:Wrong"`, `<xs:element name="Wrong"`, diagnosticSchemaElementTypeWrongKindCode, schemaElementTypeSpecRef(profile.edition), errSchemaElementTypeWrongKind},
		} {
			for _, shape := range []struct {
				name, model string
				inline      bool
			}{
				{"named sequence", "sequence", false},
				{"named choice", "choice", false},
				{"inline sequence", "sequence", true},
				{"inline choice", "choice", true},
			} {
				for _, first := range []bool{false, true} {
					for _, zero := range []bool{false, true} {
						name, childOccurs, ownerOccurs := "default", "", ""
						if zero {
							name, childOccurs, ownerOccurs = "zero", ` minOccurs="0" maxOccurs="0"`, ` minOccurs="0" maxOccurs="0"`
						}
						order := "after"
						if first {
							order = "before"
						}
						t.Run(profile.name+"/"+sibling.name+"/"+shape.name+"/"+order+"/"+name, func(t *testing.T) {
							term := strings.Replace(sibling.term, `/>`, childOccurs+`/>`, 1)
							group := `<xs:group ref="g:G" minOccurs="0" maxOccurs="0"/>`
							members := group + term
							if first {
								members = term + group
							}
							model := `<xs:` + shape.model + ownerOccurs + `>` + members + `</xs:` + shape.model + `>`
							owner := `<xs:complexType name="Owner">` + model + `</xs:complexType>`
							if shape.inline {
								owner = `<xs:element name="root"><xs:complexType>` + model + `</xs:complexType></xs:element>`
							}
							root := namedAllRoot(profile.version, "", sibling.declarations, owner)
							schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
							assertZeroSchema(t, schema)
							d := requireDiagnostic(t, err)
							var wantRelated []Loc
							if sibling.related != "" {
								wantRelated = []Loc{namedGroupChoiceLoc(t, root, sibling.related)}
							}
							if d.Class() != FailureInvalid || d.Code() != sibling.code || d.Loc() != namedGroupChoiceLoc(t, root, sibling.marker) || d.SpecRef() != sibling.spec || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, sibling.cause) {
								t.Fatalf("sibling dependency = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
							}
						})
					}
				}
			}
		}
	}
}

//nolint:gocognit // The early preflight must visit every excluded reference.
func TestNamedAllExcludedOwnerOtherGroupDependencies(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, target := range []struct {
			name, declarations, marker, related, code string
			cause                                     error
		}{
			{"missing", "", `ref="g:Missing"`, "", diagnosticSchemaModelGroupReferenceUnresolvedCode, errSchemaModelGroupReferenceUnresolved},
			{"wrong kind", `<xs:element name="Wrong" type="xs:integer"/>`, `ref="g:Wrong"`, `<xs:element name="Wrong"`, diagnosticSchemaModelGroupReferenceWrongKindCode, errSchemaModelGroupReferenceWrongKind},
		} {
			for _, shape := range []struct {
				name, model string
				inline      bool
			}{
				{"named sequence", "sequence", false},
				{"named choice", "choice", false},
				{"inline sequence", "sequence", true},
				{"inline choice", "choice", true},
			} {
				for _, first := range []bool{false, true} {
					order, other := "after", `<xs:group `+target.marker+` minOccurs="0" maxOccurs="0"/>`
					all := `<xs:group ref="g:G" minOccurs="0" maxOccurs="0"/>`
					members := all + other
					if first {
						order, members = "before", other+all
					}
					t.Run(profile.name+"/"+target.name+"/"+shape.name+"/"+order, func(t *testing.T) {
						model := `<xs:` + shape.model + `>` + members + `</xs:` + shape.model + `>`
						owner := `<xs:complexType name="Owner">` + model + `</xs:complexType>`
						if shape.inline {
							owner = `<xs:element name="root"><xs:complexType>` + model + `</xs:complexType></xs:element>`
						}
						root := namedAllRoot(profile.version, "", target.declarations, owner)
						schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
						assertZeroSchema(t, schema)
						d := requireDiagnostic(t, err)
						var wantRelated []Loc
						if target.related != "" {
							wantRelated = []Loc{namedGroupChoiceLoc(t, root, target.related)}
						}
						if d.Class() != FailureInvalid || d.Code() != target.code || d.Loc() != namedGroupChoiceLoc(t, root, target.marker) || d.SpecRef() != schemaModelGroupReferenceSpecRef(profile.edition) || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, target.cause) {
							t.Fatalf("other group dependency = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
						}
					})
				}
			}
		}
	}
}

//nolint:gocognit // Supported siblings must not turn an excluded owner into a component.
func TestNamedAllExcludedOwnerResolvedSiblingsStillReject(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, sibling := range []struct{ name, term, declarations string }{
			{"global ref", `<xs:element ref="g:v"/>`, `<xs:element name="v" type="xs:integer"/>`},
			{"local scalar", `<xs:element name="local" type="xs:integer"/>`, ""},
		} {
			for _, model := range []string{"sequence", "choice"} {
				for _, first := range []bool{false, true} {
					order, members := "after", `<xs:group ref="g:G" minOccurs="0" maxOccurs="0"/>`+sibling.term
					if first {
						order, members = "before", sibling.term+`<xs:group ref="g:G" minOccurs="0" maxOccurs="0"/>`
					}
					t.Run(profile.name+"/"+sibling.name+"/"+model+"/"+order, func(t *testing.T) {
						owner := `<xs:complexType name="Owner"><xs:` + model + `>` + members + `</xs:` + model + `></xs:complexType>`
						root := namedAllRoot(profile.version, "", sibling.declarations, owner)
						schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
						assertZeroSchema(t, schema)
						d := requireDiagnostic(t, err)
						if d.Class() != FailureUnsupported || d.Code() != UnsupportedSchemaSyntaxCode || d.Loc() != namedGroupChoiceLoc(t, root, `ref="g:G"`) || d.SpecRef() != schemaModelGroupReferenceSpecRef(profile.edition) || !reflect.DeepEqual(d.Related(), []Loc{namedGroupChoiceLoc(t, root, `<xs:group name="G"`)}) || !errors.Is(err, errSchemaNamedAllTargetUnsupported) {
							t.Fatalf("resolved sibling still excluded = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
						}
					})
				}
			}
		}
	}
}

//nolint:gocognit // Pending sibling exclusions must not mask all-member UPA.
func TestNamedAllExcludedOwnerPendingSiblingMemberPrecedence(t *testing.T) {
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
			name, members, declarations, primary string
			related                              []string
		}{
			{"duplicate", `<xs:element ref="g:v"/><xs:element ref="g:v"/>`, `<xs:element name="v" type="xs:string"/>`, `ref="g:v"`, []string{`ref="g:v"`, `<xs:element name="v"`}},
			{"substitution", `<xs:element ref="g:head"/><xs:element ref="g:member"/>`, `<xs:element name="head" type="xs:integer"/><xs:element name="member" type="xs:integer" substitutionGroup="g:head"/>`, `ref="g:member"`, []string{`ref="g:head"`, `<xs:element name="head"`, `<xs:element name="member"`, `substitutionGroup="g:head"`}},
		} {
			for _, shape := range []struct{ name, open, close string }{
				{"named sequence", `<xs:complexType name="Owner"><xs:sequence>`, `</xs:sequence></xs:complexType>`},
				{"named choice", `<xs:complexType name="Owner"><xs:choice>`, `</xs:choice></xs:complexType>`},
				{"inline sequence", `<xs:element name="root"><xs:complexType><xs:sequence>`, `</xs:sequence></xs:complexType></xs:element>`},
				{"inline choice", `<xs:element name="root"><xs:complexType><xs:choice>`, `</xs:choice></xs:complexType></xs:element>`},
			} {
				for _, first := range []bool{false, true} {
					order, terms := "after", `<xs:group ref="g:G" minOccurs="0" maxOccurs="0"/><xs:element name="local" type="xs:QName"/>`
					if first {
						order, terms = "before", `<xs:element name="local" type="xs:QName"/><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/>`
					}
					t.Run(profile.name+"/"+memberCase.name+"/"+shape.name+"/"+order, func(t *testing.T) {
						root := namedAllRoot(profile.version, memberCase.members, memberCase.declarations, shape.open+terms+shape.close)
						schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
						assertZeroSchema(t, schema)
						d := requireDiagnostic(t, err)
						primary := namedGroupChoiceLoc(t, root, memberCase.primary)
						if memberCase.name == "duplicate" {
							primary = namedGroupLastLoc(t, root, memberCase.primary)
						}
						related := make([]Loc, 0, len(memberCase.related))
						for _, marker := range memberCase.related {
							related = append(related, namedGroupChoiceLoc(t, root, marker))
						}
						if d.Class() != FailureInvalid || d.Code() != diagnosticSchemaGroupReferenceChoiceUPACode || d.Loc() != primary || d.SpecRef() != schemaGroupNonAmbiguousSpecRef(profile.edition) || !reflect.DeepEqual(d.Related(), related) || !errors.Is(err, errSchemaGroupReferenceChoiceUPA) {
							t.Fatalf("pending sibling masked member overlap = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
						}
					})
				}
			}
		}
	}
}

//nolint:gocognit // Source order selects one exclusion after hard member checks.
func TestNamedAllExcludedOwnerPendingSiblingOrder(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, shape := range []struct{ name, open, close string }{
			{"named sequence", `<xs:complexType name="Owner"><xs:sequence>`, `</xs:sequence></xs:complexType>`},
			{"named choice", `<xs:complexType name="Owner"><xs:choice>`, `</xs:choice></xs:complexType>`},
			{"inline sequence", `<xs:element name="root"><xs:complexType><xs:sequence>`, `</xs:sequence></xs:complexType></xs:element>`},
			{"inline choice", `<xs:element name="root"><xs:complexType><xs:choice>`, `</xs:choice></xs:complexType></xs:element>`},
		} {
			for _, first := range []bool{false, true} {
				order, terms := "after", `<xs:group ref="g:G" minOccurs="0" maxOccurs="0"/><xs:element name="local" type="xs:QName"/>`
				if first {
					order, terms = "before", `<xs:element name="local" type="xs:QName"/><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/>`
				}
				t.Run(profile.name+"/"+shape.name+"/"+order, func(t *testing.T) {
					root := namedAllRoot(profile.version, `<xs:element ref="g:v"/>`, `<xs:element name="v" type="xs:string"/>`, shape.open+terms+shape.close)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertZeroSchema(t, schema)
					d := requireDiagnostic(t, err)
					wantLoc, wantRelated, wantSpec, wantCause := namedGroupChoiceLoc(t, root, `ref="g:G"`), []Loc{namedGroupChoiceLoc(t, root, `<xs:group name="G"`)}, schemaModelGroupReferenceSpecRef(profile.edition), errSchemaNamedAllTargetUnsupported
					if first {
						wantLoc, wantRelated, wantSpec, wantCause = namedGroupChoiceLoc(t, root, `type="xs:QName"`), nil, schemaSyntaxSpecRefForVersion(profile.edition), ErrUnsupported
					}
					if d.Class() != FailureUnsupported || d.Code() != UnsupportedSchemaSyntaxCode || d.Loc() != wantLoc || d.SpecRef() != wantSpec || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, wantCause) {
						t.Fatalf("pending sibling order = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
					}
				})
			}
		}
	}
}

//nolint:gocognit // Owner-level unsupported uses wait for member checks; later hard uses still resolve.
func TestNamedAllExcludedOwnerAttributeDependencies(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, shape := range []struct{ name, open, close string }{
			{"named sequence", `<xs:complexType name="Owner"><xs:sequence>`, `</xs:sequence>`},
			{"named choice", `<xs:complexType name="Owner"><xs:choice>`, `</xs:choice>`},
			{"inline sequence", `<xs:element name="root"><xs:complexType><xs:sequence>`, `</xs:sequence>`},
			{"inline choice", `<xs:element name="root"><xs:complexType><xs:choice>`, `</xs:choice>`},
		} {
			for _, laterMissing := range []bool{false, true} {
				name, attributes := "unsupported", `<xs:attribute ref="g:a"/>`
				if laterMissing {
					name, attributes = "later missing", `<xs:attribute ref="g:a"/><xs:attribute ref="g:Missing"/>`
				}
				t.Run(profile.name+"/"+shape.name+"/"+name, func(t *testing.T) {
					closing := `</xs:complexType>`
					if strings.HasPrefix(shape.name, "inline") {
						closing += `</xs:element>`
					}
					owner := shape.open + `<xs:group ref="g:G" minOccurs="0" maxOccurs="0"/>` + shape.close + attributes + closing
					root := namedAllRoot(profile.version, `<xs:element ref="g:v"/><xs:element ref="g:v"/>`, `<xs:element name="v" type="xs:string"/><xs:attribute name="a" type="xs:unsignedLong"/>`, owner)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertZeroSchema(t, schema)
					d := requireDiagnostic(t, err)
					wantCode, wantLoc, wantSpec, wantCause := diagnosticSchemaGroupReferenceChoiceUPACode, namedGroupLastLoc(t, root, `ref="g:v"`), schemaGroupNonAmbiguousSpecRef(profile.edition), errSchemaGroupReferenceChoiceUPA
					wantRelated := []Loc{namedGroupChoiceLoc(t, root, `ref="g:v"`), namedGroupChoiceLoc(t, root, `<xs:element name="v"`)}
					if laterMissing {
						wantCode, wantLoc, wantSpec, wantCause = diagnosticSchemaAttributeReferenceUnresolvedCode, namedGroupChoiceLoc(t, root, `ref="g:Missing"`), schemaAttributeUseResolveSpecRef(profile.edition), errSchemaAttributeReferenceUnresolved
						wantRelated = nil
					}
					if d.Class() != FailureInvalid || d.Code() != wantCode || d.Loc() != wantLoc || d.SpecRef() != wantSpec || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, wantCause) {
						t.Fatalf("owner attribute dependency = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
					}
				})
			}
		}
	}
}

func TestNamedAllExcludedOwnerWildcardMemberPrecedence(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		// Inline owners with a group member reject this wildcard in syntax validation.
		for _, shape := range []struct{ name, open, close string }{
			{"named sequence", `<xs:complexType name="Owner"><xs:sequence>`, `</xs:sequence>`},
			{"named choice", `<xs:complexType name="Owner"><xs:choice>`, `</xs:choice>`},
		} {
			t.Run(profile.name+"/"+shape.name, func(t *testing.T) {
				closing := `</xs:complexType>`
				if strings.HasPrefix(shape.name, "inline") {
					closing += `</xs:element>`
				}
				owner := shape.open + `<xs:group ref="g:G" minOccurs="0" maxOccurs="0"/>` + shape.close + `<xs:anyAttribute notNamespace="##local" notQName="xs:string ##defined" processContents="lax"/>` + closing
				root := namedAllRoot(profile.version, `<xs:element ref="g:v"/><xs:element ref="g:v"/>`, `<xs:element name="v" type="xs:string"/>`, owner)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				wantRelated := []Loc{namedGroupChoiceLoc(t, root, `ref="g:v"`), namedGroupChoiceLoc(t, root, `<xs:element name="v"`)}
				if d.Class() != FailureInvalid || d.Code() != diagnosticSchemaGroupReferenceChoiceUPACode || d.Loc() != namedGroupLastLoc(t, root, `ref="g:v"`) || d.SpecRef() != schemaGroupNonAmbiguousSpecRef(profile.edition) || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, errSchemaGroupReferenceChoiceUPA) {
					t.Fatalf("owner wildcard masked member overlap = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
				}
			})
		}
	}
}

//nolint:gocognit // A hidden sibling target remains a located resolution failure in every direct owner.
func TestNamedAllExcludedOwnerInvisibleSibling(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, shape := range []struct{ name, open, close string }{
			{"named sequence", `<xs:complexType name="Owner"><xs:sequence>`, `</xs:sequence></xs:complexType>`},
			{"named choice", `<xs:complexType name="Owner"><xs:choice>`, `</xs:choice></xs:complexType>`},
			{"inline sequence", `<xs:element name="root"><xs:complexType><xs:sequence>`, `</xs:sequence></xs:complexType></xs:element>`},
			{"inline choice", `<xs:element name="root"><xs:complexType><xs:choice>`, `</xs:choice></xs:complexType></xs:element>`},
		} {
			for _, first := range []bool{false, true} {
				order, terms := "after", `<xs:group ref="g:G" minOccurs="0" maxOccurs="0"/><xs:element ref="o:foreign"/>`
				if first {
					order, terms = "before", `<xs:element ref="o:foreign"/><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/>`
				}
				t.Run(profile.name+"/"+shape.name+"/"+order, func(t *testing.T) {
					root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:named-all" xmlns:o="urn:named-other" targetNamespace="urn:named-all" version="` + profile.version + `"><xs:include schemaLocation="child-import.xsd"/><xs:group name="G"><xs:all/></xs:group>` + shape.open + terms + shape.close + `</xs:schema>`
					child := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:named-all"><xs:import namespace="urn:named-other" schemaLocation="other.xsd"/></xs:schema>`
					other := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:named-other"><xs:element name="foreign" type="xs:integer"/></xs:schema>`
					schema, err := discoverTestSchemaWithPolicy(t, root, map[string]discoveryFixture{
						"child-import.xsd": {id: "child-import.xsd", contents: child},
						"other.xsd":        {id: "other.xsd", contents: other},
					}, profile.policy)
					assertZeroSchema(t, schema)
					d := requireDiagnostic(t, err)
					wantRelated := []Loc{complexContentTestSourceLoc(t, "other.xsd", other, `<xs:element name="foreign"`)}
					if d.Class() != FailureInvalid || d.Code() != diagnosticSchemaElementReferenceNamespaceCode || d.Loc() != namedGroupChoiceLoc(t, root, `ref="o:foreign"`) || d.SpecRef() != schemaElementReferenceImportSpecRef(profile.edition) || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, errSchemaElementReferenceNamespace) {
						t.Fatalf("hidden sibling = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
					}
				})
			}
		}
	}
}

func TestNamedAllExcludedOwnerInvisibleLocalType(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, shape := range []struct{ name, open, closing string }{
			{"named sequence", `<xs:complexType name="Owner"><xs:sequence>`, `</xs:sequence></xs:complexType>`},
			{"named choice", `<xs:complexType name="Owner"><xs:choice>`, `</xs:choice></xs:complexType>`},
			{"inline sequence", `<xs:element name="root"><xs:complexType><xs:sequence>`, `</xs:sequence></xs:complexType></xs:element>`},
			{"inline choice", `<xs:element name="root"><xs:complexType><xs:choice>`, `</xs:choice></xs:complexType></xs:element>`},
		} {
			t.Run(profile.name+"/"+shape.name, func(t *testing.T) {
				root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:named-all" xmlns:h="urn:hidden" targetNamespace="urn:named-all" version="` + profile.version + `"><xs:import namespace="urn:bridge" schemaLocation="bridge.xsd"/><xs:group name="G"><xs:all/></xs:group>` + shape.open + `<xs:group ref="g:G" minOccurs="0" maxOccurs="0"/><xs:element name="local" type="h:Hidden"/>` + shape.closing + `</xs:schema>`
				bridge := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:bridge"><xs:import namespace="urn:hidden" schemaLocation="hidden.xsd"/></xs:schema>`
				hidden := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:hidden"><xs:simpleType name="Hidden"><xs:restriction base="xs:string"/></xs:simpleType></xs:schema>`
				schema, err := discoverTestSchemaWithPolicy(t, root, map[string]discoveryFixture{
					"bridge.xsd": {id: "bridge.xsd", contents: bridge},
					"hidden.xsd": {id: "hidden.xsd", contents: hidden},
				}, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				if d.Class() != FailureInvalid || d.Code() != diagnosticSchemaElementTypeUnresolvedCode || d.Loc() != namedGroupChoiceLoc(t, root, `type="h:Hidden"`) || d.SpecRef() != schemaElementTypeSpecRef(profile.edition) || len(d.Related()) != 0 || !errors.Is(err, errSchemaElementTypeUnresolved) {
					t.Fatalf("hidden local type = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
				}
			})
		}
	}
}

//nolint:gocognit // Simple-type validation precedes private owner resolution even at zero range.
func TestNamedAllExcludedOwnerTypePreflight(t *testing.T) {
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
			name, term, declarations, marker, related, code string
			spec                                            func(XSDVersion) string
			cause                                           error
		}{
			{"named invalid facet", `<xs:element name="local" type="g:Bad" minOccurs="0" maxOccurs="0"/>`, `<xs:simpleType name="Bad"><xs:restriction base="xs:integer"><xs:totalDigits value="0"/></xs:restriction></xs:simpleType>`, `value="0"`, "", InvalidTotalDigitsCode, func(v XSDVersion) string { return digitFacetSpecRef(v, totalDigitsKind, digitFacetDefinitionRule) }, errInvalidTotalDigitsValue},
			{"named final", `<xs:element name="local" type="g:Bad" minOccurs="0" maxOccurs="0"/>`, `<xs:simpleType name="Parent" final="restriction"><xs:restriction base="xs:integer"/></xs:simpleType><xs:simpleType name="Bad"><xs:restriction base="g:Parent"/></xs:simpleType>`, `base="g:Parent"`, `final="restriction"`, diagnosticSchemaSimpleTypeBaseCode, schemaSimpleTypeRestrictionSpecRef, errSchemaSimpleTypeInvalidDerivation},
			{"inline missing base", `<xs:element name="local" minOccurs="0" maxOccurs="0"><xs:simpleType><xs:restriction base="g:Missing"/></xs:simpleType></xs:element>`, "", `base="g:Missing"`, "", diagnosticSchemaSimpleTypeUnresolvedCode, schemaSimpleTypeSpecRef, errSchemaSimpleTypeBaseUnresolved},
			{"inline invalid facet", `<xs:element name="local" minOccurs="0" maxOccurs="0"><xs:simpleType><xs:restriction base="xs:byte"><xs:maxInclusive value="128"/></xs:restriction></xs:simpleType></xs:element>`, "", `value="128"`, "", InvalidBoundRestrictionCode, func(v XSDVersion) string { return boundSpecRef(v, BoundMaxInclusive, boundRestrictionRule) }, errInvalidBoundRestriction},
		} {
			for _, shape := range []struct{ name, open, closing string }{
				{"named sequence", `<xs:complexType name="Owner"><xs:sequence>`, `</xs:sequence></xs:complexType>`},
				{"inline choice", `<xs:element name="root"><xs:complexType><xs:choice>`, `</xs:choice></xs:complexType></xs:element>`},
			} {
				t.Run(profile.name+"/"+test.name+"/"+shape.name, func(t *testing.T) {
					root := namedAllRoot(profile.version, "", test.declarations, shape.open+`<xs:group ref="g:G" minOccurs="0" maxOccurs="0"/>`+test.term+shape.closing)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertZeroSchema(t, schema)
					d := requireDiagnostic(t, err)
					var related []Loc
					if test.related != "" {
						related = []Loc{namedGroupChoiceLoc(t, root, test.related)}
					}
					if d.Class() != FailureInvalid || d.Code() != test.code || d.Loc() != namedGroupChoiceLoc(t, root, test.marker) || d.SpecRef() != test.spec(profile.edition) || !reflect.DeepEqual(d.Related(), related) || !errors.Is(err, test.cause) {
						t.Fatalf("type preflight = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
					}
				})
			}
		}
	}
}

//nolint:gocognit // Group DFS must complete before either excluded owner can report unsupported.
func TestNamedAllExcludedOwnerOtherGroupCycle(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, shape := range []struct{ name, open, close string }{
			{"named sequence", `<xs:complexType name="Owner"><xs:sequence>`, `</xs:sequence></xs:complexType>`},
			{"named choice", `<xs:complexType name="Owner"><xs:choice>`, `</xs:choice></xs:complexType>`},
			{"inline sequence", `<xs:element name="root"><xs:complexType><xs:sequence>`, `</xs:sequence></xs:complexType></xs:element>`},
			{"inline choice", `<xs:element name="root"><xs:complexType><xs:choice>`, `</xs:choice></xs:complexType></xs:element>`},
		} {
			for _, first := range []bool{false, true} {
				order, terms := "after", `<xs:group ref="g:G" minOccurs="0" maxOccurs="0"/><xs:group ref="g:H" minOccurs="0" maxOccurs="0"/>`
				if first {
					order, terms = "before", `<xs:group ref="g:H" minOccurs="0" maxOccurs="0"/><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/>`
				}
				t.Run(profile.name+"/"+shape.name+"/"+order, func(t *testing.T) {
					other := `<xs:group name="H"><xs:choice><xs:group ref="g:H"/></xs:choice></xs:group>`
					root := namedAllRoot(profile.version, "", other, shape.open+terms+shape.close)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertZeroSchema(t, schema)
					d := requireDiagnostic(t, err)
					wantRelated := []Loc{namedGroupChoiceLoc(t, root, `<xs:group name="H"`)}
					if d.Class() != FailureInvalid || d.Code() != diagnosticSchemaModelGroupReferenceCycleCode || d.Loc() != namedGroupChoiceLoc(t, root, `ref="g:H"`) || d.SpecRef() != directGroupCycleSpecRef(profile.edition) || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, errSchemaModelGroupReferenceCycle) {
						t.Fatalf("other group cycle = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
					}
				})
			}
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

//nolint:gocognit // Hard derived-base failures retain their own provenance before the base owner is excluded.
func TestNamedAllExcludedOwnerDerivedInvalidDependencies(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, derivation := range []struct{ name, element, final string }{
			{"extension", "extension", "extension"},
			{"restriction", "restriction", "restriction"},
		} {
			for _, inline := range []bool{false, true} {
				for _, broken := range []string{"missing", "final"} {
					name := "named"
					if inline {
						name = "inline"
					}
					t.Run(profile.name+"/"+derivation.name+"/"+name+"/"+broken, func(t *testing.T) {
						base := `<xs:complexType name="Base"`
						baseName, finalAttr := "g:Base", ""
						if broken == "missing" {
							baseName = "g:Missing"
						}
						if broken == "final" {
							finalAttr = ` final="` + derivation.final + `"`
						}
						base += finalAttr + `><xs:sequence><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/></xs:sequence></xs:complexType>`
						owner := `<xs:complexType name="Derived">`
						if inline {
							owner = `<xs:element name="root"><xs:complexType>`
						}
						owner += `<xs:complexContent><xs:` + derivation.element + ` base="` + baseName + `"`
						if derivation.element == "restriction" {
							owner += `><xs:anyAttribute namespace="##other" processContents="lax"/></xs:restriction>`
						}
						if derivation.element == "extension" {
							owner += `/>`
						}
						owner += `</xs:complexContent></xs:complexType>`
						if inline {
							owner += `</xs:element>`
						}
						root := namedAllRoot(profile.version, `<xs:element ref="g:v"/><xs:element ref="g:v"/>`, `<xs:element name="v" type="xs:string"/>`, base+owner)
						schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
						assertZeroSchema(t, schema)
						d := requireDiagnostic(t, err)
						wantLoc, wantRelated, wantCause := namedGroupChoiceLoc(t, root, `base="`+baseName+`"`), []Loc(nil), errSchemaComplexTypeBaseUnresolved
						if broken == "final" {
							wantRelated, wantCause = []Loc{namedGroupChoiceLoc(t, root, `final="`+derivation.final+`"`)}, errSchemaComplexTypeBaseUnsupported
						}
						wantSpec := schemaComplexTypeExtensionSpecRef(profile.edition)
						if derivation.element == "restriction" {
							wantSpec = schemaComplexTypeDerivationSpecRef(profile.edition)
						}
						if d.Class() != FailureInvalid || d.Code() != invalidSchemaCompositionCode || d.Loc() != wantLoc || d.SpecRef() != wantSpec || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, wantCause) {
							t.Fatalf("derived invalid dependency = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
						}
					})
				}
			}
		}
	}
}

func TestNamedAllExcludedOwnerDerivedUnsupportedAttributeWaitsForMembers(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		base := `<xs:complexType name="Base"><xs:sequence><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/></xs:sequence></xs:complexType>`
		derived := `<xs:complexType name="Derived"><xs:complexContent><xs:extension base="g:Base"><xs:sequence><xs:element ref="g:v"/></xs:sequence><xs:attribute ref="g:a"/></xs:extension></xs:complexContent></xs:complexType>`
		root := namedAllRoot(profile.version, `<xs:element ref="g:v"/><xs:element ref="g:v"/>`, `<xs:element name="v" type="xs:string"/><xs:attribute name="a" type="xs:unsignedLong"/>`, base+derived)
		t.Run(profile.name, func(t *testing.T) {
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
			assertZeroSchema(t, schema)
			d := requireDiagnostic(t, err)
			wantRelated := []Loc{namedGroupChoiceLoc(t, root, `ref="g:v"`), namedGroupChoiceLoc(t, root, `<xs:element name="v"`)}
			if d.Class() != FailureInvalid || d.Code() != diagnosticSchemaGroupReferenceChoiceUPACode || d.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `ref="g:v"`, 2) || d.SpecRef() != schemaGroupNonAmbiguousSpecRef(profile.edition) || !reflect.DeepEqual(d.Related(), wantRelated) || !errors.Is(err, errSchemaGroupReferenceChoiceUPA) {
				t.Fatalf("derived attribute masked member overlap = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
			}
		})
	}
}

//nolint:gocognit // A deferred extension still resolves later hard particle dependencies.
func TestNamedAllExcludedOwnerDerivedParticleDependencies(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, inline := range []bool{false, true} {
			for _, first := range []bool{false, true} {
				name := "named/after"
				if inline {
					name = "inline/after"
				}
				terms := `<xs:element name="local" type="xs:QName"/><xs:element ref="g:Missing"/>`
				if first {
					name = strings.Replace(name, "after", "before", 1)
					terms = `<xs:element ref="g:Missing"/><xs:element name="local" type="xs:QName"/>`
				}
				t.Run(profile.name+"/"+name, func(t *testing.T) {
					base := `<xs:complexType name="Base"><xs:sequence><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/></xs:sequence></xs:complexType>`
					derived := `<xs:complexType name="Derived"><xs:complexContent><xs:extension base="g:Base"><xs:sequence>` + terms + `</xs:sequence></xs:extension></xs:complexContent></xs:complexType>`
					if inline {
						derived = `<xs:element name="root"><xs:complexType><xs:complexContent><xs:extension base="g:Base"><xs:sequence>` + terms + `</xs:sequence></xs:extension></xs:complexContent></xs:complexType></xs:element>`
					}
					root := namedAllRoot(profile.version, `<xs:element ref="g:v"/><xs:element ref="g:v"/>`, `<xs:element name="v" type="xs:string"/>`, base+derived)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertZeroSchema(t, schema)
					d := requireDiagnostic(t, err)
					if d.Class() != FailureInvalid || d.Code() != diagnosticSchemaElementReferenceUnresolvedCode || d.Loc() != namedGroupChoiceLoc(t, root, `ref="g:Missing"`) || d.SpecRef() != schemaElementReferenceSpecRef(profile.edition) || len(d.Related()) != 0 || !errors.Is(err, errSchemaElementReferenceUnresolved) {
						t.Fatalf("derived particle dependency = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
					}
				})
			}
		}
	}
}

func TestNamedAllExcludedOwnerDerivedInvalidAllPlacement(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, inline := range []bool{false, true} {
			name, open, closing := "named", `<xs:complexType name="Derived">`, `</xs:complexType>`
			if inline {
				name, open, closing = "inline", `<xs:element name="root"><xs:complexType>`, `</xs:complexType></xs:element>`
			}
			t.Run(profile.name+"/"+name, func(t *testing.T) {
				base := `<xs:complexType name="Base"><xs:sequence><xs:group ref="g:G" minOccurs="0" maxOccurs="0"/></xs:sequence></xs:complexType>`
				derived := open + `<xs:complexContent><xs:extension base="g:Base"><xs:group ref="g:G" maxOccurs="2"/></xs:extension></xs:complexContent>` + closing
				root := namedAllRoot(profile.version, "", "", base+derived)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				wantRelated := []Loc{namedGroupChoiceLoc(t, root, `<xs:group name="G"`)}
				if d.Class() != FailureInvalid || d.Code() != invalidSchemaCompositionCode || d.Loc() != namedGroupLastLoc(t, root, `ref="g:G"`) || d.SpecRef() != schemaAllLimitedSpecRef(profile.edition) || !reflect.DeepEqual(d.Related(), wantRelated) || errors.Is(err, ErrUnsupported) {
					t.Fatalf("derived all placement = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
				}
			})
		}
	}
}

func TestNamedAllExcludedOwnerInvalidPlacementOrder(t *testing.T) {
	for _, profile := range []struct {
		name, version string
		policy        LanguagePolicy
		edition       XSDVersion
	}{
		{"Compatibility", "1.0", Compatibility, XSDVersion11},
		{"Strict10", "1.0", Strict10, XSDVersion10},
		{"Strict11", "1.1", Strict11, XSDVersion11},
	} {
		for _, derivedFirst := range []bool{false, true} {
			order := "base first"
			base := `<xs:complexType name="Base"><xs:sequence><xs:group ref="g:G" maxOccurs="2"/></xs:sequence></xs:complexType>`
			derived := `<xs:complexType name="Derived"><xs:complexContent><xs:extension base="g:Base"><xs:group ref="g:G" maxOccurs="2"/></xs:extension></xs:complexContent></xs:complexType>`
			owners := base + derived
			if derivedFirst {
				order, owners = "derived first", derived+base
			}
			t.Run(profile.name+"/"+order, func(t *testing.T) {
				root := namedAllRoot(profile.version, "", "", owners)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				wantRelated := []Loc{namedGroupChoiceLoc(t, root, `<xs:group name="G"`)}
				if d.Class() != FailureInvalid || d.Code() != invalidSchemaCompositionCode || d.Loc() != namedGroupChoiceLoc(t, root, `ref="g:G"`) || d.SpecRef() != schemaAllLimitedSpecRef(profile.edition) || !reflect.DeepEqual(d.Related(), wantRelated) || errors.Is(err, ErrUnsupported) {
					t.Fatalf("invalid placement order = %s, related=%v, spec=%q, cause=%v", d, d.Related(), d.SpecRef(), err)
				}
			})
		}
	}
}

func TestNamedAllExcludedOwnerChecksMembersBeforeOtherExclusions(t *testing.T) {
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
				wantClass, wantCode, wantLoc, wantSpec, wantCause := FailureInvalid, diagnosticSchemaGroupReferenceChoiceUPACode, namedGroupLastLoc(t, root, `ref="g:v"`), schemaGroupNonAmbiguousSpecRef(profile.edition), errSchemaGroupReferenceChoiceUPA
				wantRelated := []Loc{namedGroupChoiceLoc(t, root, `ref="g:v"`), namedGroupChoiceLoc(t, root, `<xs:element name="v"`)}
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
