package goxsd9

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
)

func allLanguageURIProfileTests() []struct {
	policy  LanguagePolicy
	version XSDVersion
	bounds  string
	want    string
} {
	return []struct {
		policy  LanguagePolicy
		version XSDVersion
		bounds  string
		want    string
	}{
		{Compatibility, XSDVersion11, `minOccurs="2" maxOccurs="18446744073709551616"`, "2/18446744073709551616"},
		{Strict10, XSDVersion10, `minOccurs="0" maxOccurs="1"`, "0/1"},
		{Strict11, XSDVersion11, `minOccurs="2" maxOccurs="unbounded"`, "2/unbounded"},
	}
}

//nolint:gocognit,funlen // A single graph exposes order, identities, source provenance, and copies.
func TestDirectAllLanguageAnyURIGraphFactsAndConsumers(t *testing.T) {
	for _, kind := range []string{"language", "anyURI"} {
		for _, profile := range allLanguageURIProfileTests() {
			t.Run(kind+"/"+string(profile.policy), func(t *testing.T) {
				root := fmt.Sprintf(`<xs:schema xmlns:xs="%s" xmlns:r="urn:all" xmlns:o="urn:other" targetNamespace="urn:all" version="1.0">
<xs:include schemaLocation="included.xsd"/><xs:include schemaLocation="chameleon.xsd"/><xs:import namespace="urn:other" schemaLocation="other.xsd"/>
<xs:complexType name="Record"><xs:all minOccurs="0"><xs:element name="builtin" type="xs:%s" form="qualified" nillable="true" block="substitution"/><xs:element name="direct" type="r:Direct" %s/><xs:element name="forward" type="r:Forward"/><xs:element name="included" type="r:Included"/><xs:element name="imported" type="o:Imported"/><xs:element name="chameleon" type="r:Chameleon"/><xs:element ref="r:neighbor"/></xs:all></xs:complexType>
<xs:element name="root" type="r:Record"/><xs:element name="neighbor" type="r:Direct"/>
<xs:simpleType name="Forward"><xs:restriction base="r:Direct"/></xs:simpleType><xs:simpleType name="Direct"><xs:restriction base="xs:%s"/></xs:simpleType></xs:schema>`, testXSDNamespace, kind, profile.bounds, kind)
				part := func(namespace, name, base string) string {
					return `<xs:schema xmlns:xs="` + testXSDNamespace + `"` + namespace + `><xs:simpleType name="` + name + `"><xs:restriction base="xs:` + base + `"/></xs:simpleType></xs:schema>`
				}
				fixtures := map[string]discoveryFixture{
					"included.xsd":  {id: "included.xsd", contents: part(` targetNamespace="urn:all"`, "Included", kind)},
					"chameleon.xsd": {id: "chameleon.xsd", contents: part("", "Chameleon", kind)},
					"other.xsd":     {id: "other.xsd", contents: part(` targetNamespace="urn:other"`, "Imported", kind)},
				}
				schema, err := discoverTestSchemaWithPolicy(t, root, fixtures, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				again, err := discoverTestSchemaWithPolicy(t, root, fixtures, profile.policy)
				if err != nil || !reflect.DeepEqual(schema.Components(), again.Components()) {
					t.Fatalf("repeat graph = %v", err)
				}
				if schema.LanguagePolicy() != profile.policy {
					t.Fatalf("policy = %s", schema.LanguagePolicy())
				}
				for i, source := range []SourceID{"root.xsd", "included.xsd", "chameleon.xsd", "other.xsd"} {
					if schema.Documents()[i].Source() != source {
						t.Fatalf("document %d = %s", i, schema.Documents()[i].Source())
					}
				}
				all := directAllFromSchema(t, schema)
				members := all.Members()
				if len(members) != 7 || all.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `<xs:all minOccurs="0"`, 1) || all.Occurrences().String() != "0/1" {
					t.Fatalf("all = %s/%s/%d", all.Loc(), all.Occurrences(), len(members))
				}
				builtin, ok := members[0].(ElementParticle)
				if !ok {
					t.Fatalf("builtin shape = %T", members[0])
				}
				builtRef, has := builtin.TypeReference()
				builtID, hasID := builtin.TypeID()
				builtinName := mustTestQName(t, testXSDNamespace, kind)
				if !has || !builtRef.IsBuiltin() || hasID || !builtID.IsZero() || builtin.Name() != mustTestQName(t, "urn:all", "builtin") || !builtin.IsNillable() || !reflect.DeepEqual(builtin.DisallowedSubstitutions(), []string{"substitution"}) || builtin.DisallowedSubstitutionsLoc() != allParticleTestTokenLoc(t, "root.xsd", root, `block="substitution"`, 1) || builtin.DeclaredType() != builtinName || builtRef.Name() != builtinName || builtRef.Variety() != SimpleTypeVarietyAtomicRestriction || builtRef.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `type="xs:`+kind+`"`, 1) {
					t.Fatalf("builtin facts = %#v", builtin)
				}
				for i, want := range []struct{ local, typeName, namespace, source, base string }{
					{"direct", "Direct", "urn:all", "root.xsd", `base="xs:` + kind + `"`},
					{"forward", "Forward", "urn:all", "root.xsd", `base="r:Direct"`},
					{"included", "Included", "urn:all", "included.xsd", `base="xs:` + kind + `"`},
					{"imported", "Imported", "urn:other", "other.xsd", `base="xs:` + kind + `"`},
					{"chameleon", "Chameleon", "urn:all", "chameleon.xsd", `base="xs:` + kind + `"`},
				} {
					member, hasMember := members[i+1].(ElementParticle)
					if !hasMember || member.Name() != mustTestQName(t, "", want.local) || member.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `<xs:element name="`+want.local+`"`, 1) {
						t.Fatalf("member %d = %#v", i+1, members[i+1])
					}
					name := mustTestQName(t, want.namespace, want.typeName)
					ref, hasRef := member.TypeReference()
					id, hasMemberID := member.TypeID()
					refID, hasRefID := ref.ComponentID()
					prefix := "r:"
					if want.namespace == "urn:other" {
						prefix = "o:"
					}
					body := root
					if want.source != "root.xsd" {
						body = fixtures[want.source].contents
					}
					def, hasDef := schema.FindKind(ComponentKindSimpleTypeDefinition, name)[0].SimpleTypeDefinition()
					if !hasRef || !hasMemberID || !hasRefID || !hasDef || !ref.IsNamed() || ref.Name() != name || ref.QName() != name || member.DeclaredType() != name || id != refID || id != def.ID() || id.Source() != SourceID(want.source) || ref.Variety() != SimpleTypeVarietyAtomicRestriction || ref.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `type="`+prefix+want.typeName+`"`, 1) || ref.VarietyLoc() != allParticleTestTokenLoc(t, SourceID(want.source), body, `<xs:restriction `+want.base, 1) || def.BaseLoc() != allParticleTestTokenLoc(t, SourceID(want.source), body, want.base, 1) {
						t.Fatalf("%s type facts = %#v/%v", want.local, ref, id)
					}
					if _, hasSpace := ref.StringWhiteSpaceFacet(); hasSpace {
						t.Fatalf("%s unexpected string-facet projection", want.local)
					}
				}
				if members[1].Occurrences().String() != profile.want {
					t.Fatalf("member bounds = %s", members[1].Occurrences())
				}
				neighbor, ok := members[6].(ElementReferenceParticle)
				if !ok || neighbor.RefLoc() != allParticleTestTokenLoc(t, "root.xsd", root, `ref="r:neighbor"`, 1) || neighbor.TargetID() != schema.FindKind(ComponentKindElementDeclaration, mustTestQName(t, "urn:all", "neighbor"))[0].ID() {
					t.Fatalf("neighbor = %#v", members[6])
				}
				first, hasFirst := members[1].(ElementParticle)
				if !hasFirst {
					t.Fatalf("first named member = %T", members[1])
				}
				minimum := first.Occurrences().Minimum()
				minimum.value.SetInt64(99)
				members[1] = nil
				fresh, hasFresh := directAllFromSchema(t, schema).Members()[1].(ElementParticle)
				if !hasFresh {
					t.Fatal("copied named member lost shape")
				}
				if fresh.Occurrences().String() != profile.want || fresh.Loc() != first.Loc() || !reflect.DeepEqual(schema.Components(), again.Components()) {
					t.Fatal("caller mutated completed schema facts")
				}
				assertDirectAllConsumerRejection(t, schema, all, profile.version)
			})
		}
	}
}

//nolint:gocognit // Omission and earlier dependency errors are checked under each policy.
func TestDirectAllLanguageAnyURIOmissionAndDependencyOrder(t *testing.T) {
	for _, kind := range []string{"language", "anyURI"} {
		for _, profile := range allLanguageURIProfileTests() {
			t.Run(kind+"/"+string(profile.policy), func(t *testing.T) {
				named := `<xs:simpleType name="Named"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`
				root := allParticleTestRoot(`<xs:all><xs:element name="gone" type="r:Named" minOccurs="0" maxOccurs="0"/><xs:element name="keep" type="r:Named"/><xs:element ref="r:neighbor"/></xs:all>`, named+`<xs:element name="neighbor" type="xs:string"/>`)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				members := directAllFromSchema(t, schema).Members()
				if len(members) != 2 {
					t.Fatalf("members = %#v", members)
				}
				keep, ok := members[0].(ElementParticle)
				if !ok || keep.Name().Local() != "keep" {
					t.Fatalf("kept = %#v", members[0])
				}
				if _, ok := members[1].(ElementReferenceParticle); !ok {
					t.Fatalf("ref = %#v", members[1])
				}
				if profile.version == XSDVersion11 {
					root = allParticleTestRoot(`<xs:all minOccurs="0" maxOccurs="0"><xs:element name="gone" type="r:Named"/></xs:all>`, named)
					schema, err = discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					if err != nil {
						t.Fatal(err)
					}
					def, _ := schema.FindKind(ComponentKindComplexTypeDefinition, mustTestQName(t, "urn:all", "Record"))[0].ComplexTypeDefinition()
					if def.Particle() != nil {
						t.Fatalf("omitted owner = %T", def.Particle())
					}
				}
				root = allParticleTestRoot(`<xs:all><xs:element name="gone" type="r:Missing" minOccurs="0" maxOccurs="0"/></xs:all>`, named)
				schema, err = discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				if d.Class() != FailureInvalid || d.Code() != diagnosticSchemaElementTypeUnresolvedCode || d.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `type="r:Missing"`, 1) || d.SpecRef() != schemaElementTypeSpecRef(profile.version) || !errors.Is(err, errSchemaElementTypeUnresolved) {
					t.Fatalf("zero dependency = %v", err)
				}
			})
		}
	}
}

//nolint:gocognit // Each alternate exit at the direct-all boundary retains its own diagnostic.
func TestDirectAllLanguageAnyURIAlternateExits(t *testing.T) {
	for _, kind := range []string{"language", "anyURI"} {
		for _, profile := range allLanguageURIProfileTests() {
			t.Run(kind+"/"+string(profile.policy), func(t *testing.T) {
				for _, test := range []struct {
					name, members, extra, primary, related, code, spec string
					primaryIndex                                       int
					class                                              FailureClass
					cause                                              error
				}{
					{"missing", `<xs:element name="v" type="r:Missing"/>`, "", `type="r:Missing"`, "", diagnosticSchemaElementTypeUnresolvedCode, schemaElementTypeSpecRef(profile.version), 1, FailureInvalid, errSchemaElementTypeUnresolved},
					{"wrong kind", `<xs:element name="v" type="r:Wrong"/>`, `<xs:element name="Wrong" type="xs:` + kind + `"/>`, `type="r:Wrong"`, `<xs:element name="Wrong"`, diagnosticSchemaElementTypeWrongKindCode, schemaElementTypeSpecRef(profile.version), 1, FailureInvalid, errSchemaElementTypeWrongKind},
					{"invalid bound", `<xs:element name="v" type="xs:` + kind + `" maxOccurs="maybe"/>`, "", `maxOccurs="maybe"`, "", invalidSchemaCompositionCode, schemaParticleOccurrenceDatatypeSpecRef(profile.version), 1, FailureInvalid, nil},
					{"final", `<xs:element name="v" type="r:Child"/>`, `<xs:simpleType name="Child"><xs:restriction base="r:Parent"/></xs:simpleType><xs:simpleType name="Parent" final="restriction"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`, `base="r:Parent"`, `final="restriction"`, diagnosticSchemaSimpleTypeBaseCode, schemaSimpleTypeRestrictionSpecRef(profile.version), 1, FailureInvalid, errSchemaSimpleTypeInvalidDerivation},
					{"cycle", `<xs:element name="v" type="r:One" minOccurs="0" maxOccurs="0"/>`, `<xs:simpleType name="One"><xs:restriction base="r:Two"/></xs:simpleType><xs:simpleType name="Two"><xs:restriction base="r:One"/></xs:simpleType>`, `base="r:Two"`, `base="r:One"`, diagnosticSchemaSimpleTypeCycleCode, schemaSimpleTypeSpecRef(profile.version), 1, FailureInvalid, errSchemaSimpleTypeBaseCycle},
					{"duplicate member", `<xs:element name="v" type="xs:` + kind + `"/><xs:element name="v" type="r:Named"/>`, `<xs:simpleType name="Named"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`, `<xs:element name="v"`, `<xs:element name="v"`, diagnosticSchemaElementReferenceDuplicateCode, schemaAllLimitedSpecRef(profile.version), 2, FailureInvalid, errSchemaAllMemberDuplicate},
					{"inline builtin", `<xs:element name="v"><xs:simpleType><xs:restriction base="xs:` + kind + `"/></xs:simpleType></xs:element>`, "", `<xs:simpleType>`, "", UnsupportedSchemaSyntaxCode, schemaSyntaxSpecRefForVersion(profile.version), 1, FailureUnsupported, ErrUnsupported},
					{"inline named", `<xs:element name="v"><xs:simpleType><xs:restriction base="r:Named"/></xs:simpleType></xs:element>`, `<xs:simpleType name="Named"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`, `<xs:simpleType>`, "", UnsupportedSchemaSyntaxCode, schemaSyntaxSpecRefForVersion(profile.version), 1, FailureUnsupported, ErrUnsupported},
					{"named facet", `<xs:element name="v" type="r:Named"/>`, `<xs:simpleType name="Named"><xs:restriction base="xs:` + kind + `"><xs:pattern value=".*"/></xs:restriction></xs:simpleType>`, `<xs:pattern`, "", UnsupportedDatatypeFacetCode, tokenDiagnosticSpecRef(profile.version, "decimal"), 1, FailureUnsupported, ErrUnsupported},
					{"ref missing", `<xs:element ref="r:Missing"/>`, "", `ref="r:Missing"`, "", diagnosticSchemaElementReferenceUnresolvedCode, schemaElementReferenceSpecRef(profile.version), 1, FailureInvalid, errSchemaElementReferenceUnresolved},
					{"ref wrong kind", `<xs:element ref="r:Named"/>`, `<xs:simpleType name="Named"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`, `ref="r:Named"`, `<xs:simpleType name="Named"`, diagnosticSchemaElementReferenceWrongKindCode, schemaElementReferenceSpecRef(profile.version), 1, FailureInvalid, errSchemaElementReferenceWrongKind},
				} {
					t.Run(test.name, func(t *testing.T) {
						root := allParticleTestRoot(`<xs:all>`+test.members+`</xs:all>`, test.extra)
						schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
						assertZeroSchema(t, schema)
						d := requireDiagnostic(t, err)
						wantRelated := []Loc(nil)
						if test.related != "" {
							wantRelated = []Loc{allParticleTestTokenLoc(t, "root.xsd", root, test.related, 1)}
						}
						if d.Class() != test.class || d.Code() != test.code || d.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, test.primary, test.primaryIndex) || !reflect.DeepEqual(d.Related(), wantRelated) || d.SpecRef() != test.spec || test.cause != nil && !errors.Is(err, test.cause) {
							t.Fatalf("diagnostic = %s related=%v cause=%v; want %s %s %v %s %v", d, d.Related(), err, test.code, test.primary, wantRelated, test.spec, test.cause)
						}
					})
				}
			})
		}
	}
}

//nolint:gocognit // Excluded local and owner forms must fail at their own boundaries.
func TestDirectAllLanguageAnyURIExcludedShapes(t *testing.T) {
	for _, kind := range []string{"language", "anyURI"} {
		for _, profile := range allLanguageURIProfileTests() {
			for _, target := range []struct{ name, qname, named string }{
				{"builtin", "xs:" + kind, ""},
				{"named", "r:Named", `<xs:simpleType name="Named"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`},
			} {
				for _, owner := range []struct{ name, body, primary string }{
					{"choice", `<xs:complexType name="Record"><xs:choice><xs:element name="v" type="` + target.qname + `"/></xs:choice></xs:complexType>`, `type="` + target.qname + `"`},
					{"sequence", `<xs:complexType name="Record"><xs:sequence><xs:element name="v" type="` + target.qname + `"/></xs:sequence></xs:complexType>`, `type="` + target.qname + `"`},
					{"named group sequence", `<xs:group name="Fields"><xs:sequence><xs:element name="v" type="` + target.qname + `"/></xs:sequence></xs:group><xs:complexType name="Record"><xs:group ref="r:Fields"/></xs:complexType>`, `type="` + target.qname + `"`},
					{"inline all owner", `<xs:element name="root"><xs:complexType><xs:all><xs:element name="v" type="` + target.qname + `"/></xs:all></xs:complexType></xs:element>`, `<xs:all>`},
					{"extension all owner", `<xs:complexType name="Base"/><xs:complexType name="Record"><xs:complexContent><xs:extension base="r:Base"><xs:all><xs:element name="v" type="` + target.qname + `"/></xs:all></xs:extension></xs:complexContent></xs:complexType>`, `<xs:extension`},
				} {
					t.Run(kind+"/"+string(profile.policy)+"/"+target.name+"/"+owner.name, func(t *testing.T) {
						root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:r="urn:all" targetNamespace="urn:all">` + target.named + owner.body + `</xs:schema>`
						schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
						assertZeroSchema(t, schema)
						d := requireDiagnostic(t, err)
						if d.Class() != FailureUnsupported || d.Code() != UnsupportedSchemaSyntaxCode || d.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, owner.primary, 1) || !errors.Is(err, ErrUnsupported) {
							t.Fatalf("excluded owner = %s cause %v", d, err)
						}
					})
				}
			}
			for _, base := range []string{"xs:" + kind, "r:Named"} {
				t.Run(kind+"/"+string(profile.policy)+"/inline member/"+base, func(t *testing.T) {
					root := allParticleTestRoot(`<xs:all><xs:element name="v"><xs:simpleType><xs:restriction base="`+base+`"/></xs:simpleType></xs:element></xs:all>`, `<xs:simpleType name="Named"><xs:restriction base="xs:`+kind+`"/></xs:simpleType>`)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertZeroSchema(t, schema)
					d := requireDiagnostic(t, err)
					if d.Class() != FailureUnsupported || d.Code() != UnsupportedSchemaSyntaxCode || d.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `<xs:simpleType>`, 1) || !errors.Is(err, ErrUnsupported) {
						t.Fatalf("inline member = %s cause %v", d, err)
					}
				})
			}
			for _, variety := range []struct{ name, body string }{
				{"list", `<xs:list itemType="xs:` + kind + `"/>`},
				{"union", `<xs:union memberTypes="xs:` + kind + `"/>`},
			} {
				t.Run(kind+"/"+string(profile.policy)+"/named "+variety.name, func(t *testing.T) {
					root := allParticleTestRoot(`<xs:all><xs:element name="v" type="r:Composite"/></xs:all>`, `<xs:simpleType name="Composite">`+variety.body+`</xs:simpleType>`)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					assertZeroSchema(t, schema)
					d := requireDiagnostic(t, err)
					if d.Class() != FailureUnsupported || d.Code() != UnsupportedSchemaSyntaxCode || d.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `type="r:Composite"`, 1) || !errors.Is(err, ErrUnsupported) {
						t.Fatalf("composite = %s cause %v", d, err)
					}
				})
			}
		}
	}
}

func TestDirectAllLanguageAnyURIInvisibleAndDuplicateTypes(t *testing.T) {
	for _, kind := range []string{"language", "anyURI"} {
		t.Run(kind+"/invisible", func(t *testing.T) { assertAllIntegerHiddenGraphTypeUnresolved(t, kind) })
		for _, profile := range allLanguageURIProfileTests() {
			t.Run(kind+"/"+string(profile.policy)+"/duplicate global", func(t *testing.T) {
				declaration := `<xs:simpleType name="Named"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`
				root := allParticleTestRoot(`<xs:all><xs:element name="v" type="r:Named"/></xs:all>`, declaration+declaration)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				if d.Class() != FailureInvalid || d.Code() != diagnosticSchemaGlobalDuplicateCode || d.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `<xs:simpleType name="Named"`, 2) || !reflect.DeepEqual(d.Related(), []Loc{allParticleTestTokenLoc(t, "root.xsd", root, `<xs:simpleType name="Named"`, 1)}) || d.SpecRef() != schemaGlobalDuplicateSpecRef(profile.version) || !errors.Is(err, errSchemaGlobalDeclarationDuplicate) {
					t.Fatalf("duplicate before type ambiguity = %s cause %v", d, err)
				}
			})
		}
	}
}

func TestDirectAllLanguageAnyURIStrict10MemberBound(t *testing.T) {
	for _, kind := range []string{"language", "anyURI"} {
		for _, target := range []struct{ qname, named string }{
			{"xs:" + kind, ""},
			{"r:Named", `<xs:simpleType name="Named"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`},
		} {
			root := allParticleTestRoot(`<xs:all><xs:element name="v" type="`+target.qname+`" maxOccurs="2"/></xs:all>`, target.named)
			schema, err := discoverTestSchemaWithPolicy(t, root, nil, Strict10)
			assertZeroSchema(t, schema)
			d := requireDiagnostic(t, err)
			if d.Class() != FailureUnsupported || d.Code() != diagnosticSchemaAllOccurrenceVersionCode || d.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `maxOccurs="2"`, 1) || !errors.Is(err, errLanguagePolicyMismatch) {
				t.Fatalf("Strict10 bound = %s cause %v", d, err)
			}
		}
	}
}

//nolint:gocognit // The policy gate and 1.1 mapping have separate public outcomes.
func TestDirectAllLanguageAnyURILocalNamespacePolicy(t *testing.T) {
	for _, kind := range []string{"language", "anyURI"} {
		root := allParticleTestRoot(`<xs:all><xs:element name="qualified" type="xs:`+kind+`" targetNamespace="urn:all"/></xs:all>`, "")
		for _, profile := range allLanguageURIProfileTests() {
			t.Run(kind+"/"+string(profile.policy), func(t *testing.T) {
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if profile.policy == Strict10 {
					assertZeroSchema(t, schema)
					d := requireDiagnostic(t, err)
					if d.Class() != FailureUnsupported || d.Code() != UnsupportedSchemaSyntaxCode || d.Loc() != allParticleTestTokenLoc(t, "root.xsd", root, `targetNamespace="urn:all"`, 2) || d.SpecRef() != schemaSyntaxSpecRefForVersion(XSDVersion11) || len(d.Related()) != 0 || !errors.Is(err, errLanguagePolicyMismatch) {
						t.Fatalf("Strict10 namespace = %s code=%s loc=%s wantLoc=%s spec=%s related=%v cause=%v", d, d.Code(), d.Loc(), allParticleTestTokenLoc(t, "root.xsd", root, `targetNamespace="urn:all"`, 2), d.SpecRef(), d.Related(), err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				member, ok := directAllFromSchema(t, schema).Members()[0].(ElementParticle)
				if !ok || member.Name() != mustTestQName(t, "urn:all", "qualified") {
					t.Fatalf("qualified = %#v", member)
				}
			})
		}
	}
}

//nolint:gocognit // Each newly queryable type form must stop at both consumer boundaries.
func TestDirectAllLanguageAnyURIConsumersByTypeForm(t *testing.T) {
	for _, kind := range []string{"language", "anyURI"} {
		for _, profile := range allLanguageURIProfileTests() {
			for _, target := range []struct{ name, qname, named string }{
				{"builtin", "xs:" + kind, ""},
				{"named", "r:Named", `<xs:simpleType name="Named"><xs:restriction base="xs:` + kind + `"/></xs:simpleType>`},
			} {
				t.Run(kind+"/"+string(profile.policy)+"/"+target.name, func(t *testing.T) {
					root := allParticleTestRoot(`<xs:all><xs:element name="v" type="`+target.qname+`"/></xs:all>`, `<xs:element name="root" type="r:Record"/>`+target.named)
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					if err != nil {
						t.Fatal(err)
					}
					all := directAllFromSchema(t, schema)
					owner := allParticleTestTokenLoc(t, "root.xsd", root, `<xs:complexType name="Record"`, 1)
					element := allParticleTestTokenLoc(t, "root.xsd", root, `<xs:element name="root"`, 1)
					validationErr := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<r:root xmlns:r="urn:all"/>`)))
					validation := requireDiagnostic(t, validationErr)
					if validation.Class() != FailureUnsupported || validation.Code() != UnsupportedInstanceValidationCode || validation.Loc() != all.Loc() || !reflect.DeepEqual(validation.Related(), []Loc{element, owner, all.Loc()}) || validation.SpecRef() != instanceValidationSpecRef(profile.version) || !errors.Is(validationErr, ErrUnsupported) || !errors.Is(validationErr, errInstanceChoiceParticle) {
						t.Fatalf("validator = %s related=%v cause=%v", validation, validation.Related(), validationErr)
					}
					output, generationErr := GenerateGo(schema, "generated")
					generation := requireDiagnostic(t, generationErr)
					if output != nil || generation.Class() != FailureUnsupported || generation.Code() != diagnosticCodegenUnsupported || generation.Loc() != all.Loc() || !reflect.DeepEqual(generation.Related(), []Loc{owner}) || generation.SpecRef() != codegenDirectSequenceSpecReference(profile.version, codegenDirectSequenceParticlesReference) || !errors.Is(generationErr, ErrUnsupported) || !errors.Is(generationErr, errCodegenUnsupported) {
						t.Fatalf("generator = %s related=%v cause=%v", generation, generation.Related(), generationErr)
					}
				})
			}
		}
	}
}
