package goxsd9

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

//nolint:gocognit // All members, uses, and their omission have separate public bounds and locations.
func TestQNameDirectAllMembersAndOmission(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, model := range []struct {
			name, xml, outer, member string
			memberCount              int
		}{
			{"empty", `<xs:all/>`, "1/1", "", 0},
			{"members", `<xs:all minOccurs="0"><xs:element name="local" type="xs:integer" minOccurs="0"/><xs:element ref="r:neighbor"/></xs:all>`, "0/1", "0/1", 2},
			{"outer omitted", `<xs:all minOccurs="0" maxOccurs="0"><xs:element ref="r:neighbor"/></xs:all>`, "", "", 0},
		} {
			t.Run(profile.name+"/"+model.name, func(t *testing.T) {
				if profile.policy == Strict10 && model.name == "outer omitted" {
					root := languageUseRoot(languageAnyURIAllOwner(model.xml, `<xs:attribute name="q" type="xs:QName"/>`))
					schema, err := parseIDUseSchema(t, root, nil, profile.policy)
					assertZeroSchema(t, schema)
					d := requireDiagnostic(t, err)
					if d.Class() != FailureUnsupported || d.Code() != UnsupportedSchemaSyntaxCode || d.Loc() != elementReferenceTestAttributeLoc(t, root, `maxOccurs="0"`) || d.SpecRef() != schemaSyntaxSpecRefForVersion(XSDVersion11) || len(d.Related()) != 0 || !errors.Is(err, errLanguagePolicyMismatch) {
						t.Fatalf("Strict10 omitted all = %v", err)
					}
					return
				}
				uses := `<xs:attribute name="before" type="xs:boolean"/><xs:attribute name="q" type="xs:QName" use="required" form="unqualified"/><xs:attribute name="gone" type="r:Alias" use="prohibited"/><xs:attribute name="after" type="r:Alias"/>`
				root := languageUseRoot(languageAnyURIAllOwner(model.xml, uses) + `<xs:element name="neighbor" type="xs:integer"/><xs:simpleType name="Alias"><xs:restriction base="xs:QName"/></xs:simpleType>`)
				schema, err := parseIDUseSchema(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				again, err := parseIDUseSchema(t, root, nil, profile.policy)
				if err != nil || !reflect.DeepEqual(schema.Components(), again.Components()) {
					t.Fatalf("unstable components: %v", err)
				}
				owner := requireTestComplexTypeDefinition(t, schema.FindKind(ComponentKindComplexTypeDefinition, mustTestQName(t, "urn:root", "Record"))[0], "Record")
				attributes := owner.AttributeUses()
				if len(attributes) != 3 || attributes[0].Name().Local() != "before" || attributes[1].Name().Local() != "q" || attributes[2].Name().Local() != "after" {
					t.Fatalf("use order and prohibited omission = %v", attributes)
				}
				q, ok := attributes[1].(LocalAttributeUse)
				if !ok || q.Name() != mustTestQName(t, "", "q") || q.Loc() != elementReferenceTestAttributeLoc(t, root, `<xs:attribute name="q"`) || q.NameLoc() != elementReferenceTestAttributeLoc(t, root, `name="q"`) || q.TypeLoc() != elementReferenceTestAttributeLoc(t, root, `type="xs:QName"`) || q.FormLoc() != elementReferenceTestAttributeLoc(t, root, `form="unqualified"`) || q.UseLoc() != elementReferenceTestAttributeLoc(t, root, `use="required"`) || q.Use() != AttributeUseRequired {
					t.Fatalf("QName use = %#v", attributes[1])
				}
				ref, hasRef := q.TypeReference()
				if !hasRef {
					t.Fatal("missing built-in QName reference")
				}
				assertQNameBuiltin(t, ref, q.TypeLoc())
				attributes[1] = nil
				if owner.AttributeUses()[1] == nil {
					t.Fatal("mutated QName attribute use")
				}
				if model.name == "outer omitted" {
					if owner.Particle() != nil {
						t.Fatalf("outer 0/0 retained particle %v", owner.Particle())
					}
					return
				}
				all, ok := owner.Particle().(AllParticle)
				if !ok || all.Loc() != elementReferenceTestAttributeLoc(t, root, `<xs:all`) || all.Occurrences().String() != model.outer || len(all.Members()) != model.memberCount {
					t.Fatalf("all facts = %#v", owner.Particle())
				}
				if model.name == "members" {
					local, localOK := all.Members()[0].(ElementParticle)
					neighbor, refOK := all.Members()[1].(ElementReferenceParticle)
					if !localOK || !refOK || local.Occurrences().String() != model.member || local.Loc() != elementReferenceTestAttributeLoc(t, root, `<xs:element name="local"`) || neighbor.RefLoc() != elementReferenceTestAttributeLoc(t, root, `ref="r:neighbor"`) || neighbor.TargetID() != schema.FindKind(ComponentKindElementDeclaration, mustTestQName(t, "urn:root", "neighbor"))[0].ID() {
						t.Fatalf("all members = %v", all.Members())
					}
				}
				members := all.Members()
				if len(members) > 0 {
					members[0] = nil
					if all.Members()[0] == nil {
						t.Fatal("mutated all member")
					}
				}
			})
		}
	}
}

func TestQNameDirectAllMemberFailurePrecedesProhibitedUse(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		root := languageUseRoot(languageAnyURIAllOwner(`<xs:all minOccurs="0"><xs:element ref="r:Missing"/></xs:all>`, `<xs:attribute name="gone" type="r:MissingType" use="prohibited"/>`))
		schema, err := parseIDUseSchema(t, root, nil, profile.policy)
		assertZeroSchema(t, schema)
		d := requireDiagnostic(t, err)
		if d.Class() != FailureInvalid || d.Code() != diagnosticSchemaElementReferenceUnresolvedCode || d.Loc() != elementReferenceTestAttributeLoc(t, root, `ref="r:Missing"`) || d.SpecRef() != schemaElementReferenceSpecRef(profile.version) || len(d.Related()) != 0 || !errors.Is(err, errSchemaElementReferenceUnresolved) {
			t.Fatalf("member failure = %v", err)
		}
	}
}

func TestQNameDirectAllDuplicateUse(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		root := languageUseRoot(languageAnyURIAllOwner(`<xs:all/>`, `<xs:attribute name="a" type="xs:QName"/><xs:attribute name="a" type="xs:QName" use="required"/>`))
		schema, err := parseIDUseSchema(t, root, nil, profile.policy)
		assertZeroSchema(t, schema)
		d := requireDiagnostic(t, err)
		first := allParticleTestTokenLoc(t, "root.xsd", root, `<xs:attribute name="a"`, 1)
		second := allParticleTestTokenLoc(t, "root.xsd", root, `<xs:attribute name="a"`, 2)
		if d.Class() != FailureInvalid || d.Code() != diagnosticSchemaAttributeUseDuplicateCode || d.Loc() != second || !reflect.DeepEqual(d.Related(), []Loc{first}) || d.SpecRef() != schemaAttributeUseSpecRef(profile.version) || !errors.Is(err, errSchemaAttributeUseDuplicate) {
			t.Fatalf("duplicate QName use = %v", err)
		}
	}
}

func TestQNameDirectAllOmittedParticleConsumers(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		if profile.policy == Strict10 {
			continue
		}
		root := languageUseRoot(languageAnyURIAllOwner(`<xs:all minOccurs="0" maxOccurs="0"><xs:element name="child" type="xs:integer"/></xs:all>`, `<xs:attribute name="q" type="xs:QName"/>`) + `<xs:element name="root" type="r:Record"/>`)
		schema, err := parseIDUseSchema(t, root, nil, profile.policy)
		if err != nil {
			t.Fatal(err)
		}
		ownerLoc := elementReferenceTestAttributeLoc(t, root, `<xs:complexType name="Record"`)
		rootLoc := elementReferenceTestAttributeLoc(t, root, `<xs:element name="root"`)
		useLoc := elementReferenceTestAttributeLoc(t, root, `<xs:attribute name="q"`)
		validationErr := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<r:root xmlns:r="urn:root" q="r:value"/>`)))
		vd := requireDiagnostic(t, validationErr)
		if vd.Class() != FailureUnsupported || vd.Code() != UnsupportedInstanceValidationCode || vd.Loc() != useLoc || !reflect.DeepEqual(vd.Related(), []Loc{rootLoc, ownerLoc, useLoc}) || vd.SpecRef() != instanceValidationSpecRef(profile.version) || !errors.Is(validationErr, errInstanceAttributes) {
			t.Fatalf("omitted all validation = %v", validationErr)
		}
		output, generationErr := GenerateGo(schema, "generated")
		gd := requireDiagnostic(t, generationErr)
		if output != nil || gd.Class() != FailureUnsupported || gd.Code() != diagnosticCodegenUnsupported || gd.Loc() != useLoc || !reflect.DeepEqual(gd.Related(), []Loc{ownerLoc, useLoc}) || gd.SpecRef() != codegenDirectSequenceSpecReference(profile.version, codegenDirectSequenceParticlesReference) || !errors.Is(generationErr, errCodegenUnsupported) {
			t.Fatalf("omitted all generation = %v/%v", output, generationErr)
		}
	}
}

func TestQNameDirectAllRepeatedMemberPolicy(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		root := languageUseRoot(languageAnyURIAllOwner(`<xs:all><xs:element name="child" type="xs:integer" minOccurs="2" maxOccurs="3"/></xs:all>`, `<xs:attribute name="q" type="xs:QName"/>`))
		schema, err := parseIDUseSchema(t, root, nil, profile.policy)
		if profile.policy == Strict10 {
			assertZeroSchema(t, schema)
			d := requireDiagnostic(t, err)
			if d.Class() != FailureUnsupported || d.Code() != diagnosticSchemaAllOccurrenceVersionCode || d.Loc() != elementReferenceTestAttributeLoc(t, root, `minOccurs="2"`) || len(d.Related()) != 0 || d.SpecRef() != schemaSyntaxSpecRefForVersion(XSDVersion11) || !errors.Is(err, errLanguagePolicyMismatch) {
				t.Fatalf("Strict10 member occurrence = %v", err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		owner := requireTestComplexTypeDefinition(t, schema.FindKind(ComponentKindComplexTypeDefinition, mustTestQName(t, "urn:root", "Record"))[0], "Record")
		all, ok := owner.Particle().(AllParticle)
		uses := owner.AttributeUses()
		if len(uses) != 1 {
			t.Fatalf("uses = %v", uses)
		}
		use, useOK := uses[0].(LocalAttributeUse)
		if !ok || len(all.Members()) != 1 || all.Members()[0].Occurrences().String() != "2/3" || !useOK || use.DeclaredType() != mustTestQName(t, testXSDNamespace, "QName") {
			t.Fatalf("repeated member/QName use = %v/%v", owner.Particle(), owner.AttributeUses())
		}
	}
}

func TestQNameDirectAllOtherPlacementsRemainUnsupported(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, typeName := range []string{"xs:QName", "r:Alias"} {
			attribute := `<xs:attribute name="q" type="` + typeName + `"/>`
			alias := `<xs:simpleType name="Alias"><xs:restriction base="xs:QName"/></xs:simpleType>`
			for _, test := range []struct{ name, body, marker, spec string }{
				{"anonymous all", `<xs:element name="root"><xs:complexType><xs:all/>` + attribute + `</xs:complexType></xs:element>`, `<xs:all`, schemaSyntaxSpecRefForVersion(XSDVersion10)},
				{"all extension", `<xs:complexType name="Base"/><xs:complexType name="Record"><xs:complexContent><xs:extension base="r:Base"><xs:all/>` + attribute + `</xs:extension></xs:complexContent></xs:complexType>`, `<xs:attribute name="q"`, extensionSpecForNormalizedAll(profile.version)},
			} {
				t.Run(profile.name+"/"+typeName+"/"+test.name, func(t *testing.T) {
					root := languageUseRoot(test.body + alias)
					schema, err := parseIDUseSchema(t, root, nil, profile.policy)
					assertZeroSchema(t, schema)
					d := requireDiagnostic(t, err)
					if d.Class() != FailureUnsupported || d.Code() != UnsupportedSchemaSyntaxCode || d.Loc() != elementReferenceTestAttributeLoc(t, root, test.marker) || len(d.Related()) != 0 || d.SpecRef() != test.spec || !errors.Is(err, ErrUnsupported) {
						t.Fatalf("excluded placement = %v", err)
					}
				})
			}
		}
	}
}

func TestQNameDirectAllMemberQNameRemainsUnsupported(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		root := languageUseRoot(languageAnyURIAllOwner(`<xs:all><xs:element name="member" type="xs:QName"/></xs:all>`, `<xs:attribute name="q" type="xs:QName"/>`))
		schema, err := parseIDUseSchema(t, root, nil, profile.policy)
		assertZeroSchema(t, schema)
		d := requireDiagnostic(t, err)
		if d.Class() != FailureUnsupported || d.Code() != UnsupportedSchemaSyntaxCode || d.Loc() != elementReferenceTestAttributeLoc(t, root, `type="xs:QName"`) || len(d.Related()) != 0 || d.SpecRef() != schemaSyntaxSpecRefForVersion(profile.version) || !errors.Is(err, ErrUnsupported) {
			t.Fatalf("QName all member = %v class %s code %s loc %s spec %s", err, d.Class(), d.Code(), d.Loc(), d.SpecRef())
		}
	}
}
