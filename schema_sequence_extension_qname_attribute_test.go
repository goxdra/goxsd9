package goxsd9

import (
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func sequenceQNameTypes() string {
	return `<xs:simpleType name="Parent"><xs:restriction base="xs:QName"/></xs:simpleType><xs:simpleType name="Child"><xs:restriction base="t:Parent"/></xs:simpleType>`
}

//nolint:gocognit // One public view checks copied identities, locations, bounds, and order.
func TestSequenceExtensionQNamePublicFacts(t *testing.T) {
	uses := `<xs:attribute name="before" type="xs:boolean"/>` +
		`<xs:attribute name="named" type="t:Child" use="required" form="unqualified"/>` +
		`<xs:attribute name="builtin" type="xs:QName"/>` +
		`<xs:attribute name="gone" type="t:Child" use="prohibited"/>` +
		`<xs:attribute name="after" type="xs:integer"/>`
	for _, profile := range tokenPolicyProfiles() {
		for _, edition := range []string{"1.0", "1.1"} {
			for _, omitted := range []bool{false, true} {
				t.Run(profile.name+"/"+edition+"/omitted="+map[bool]string{false: "false", true: "true"}[omitted], func(t *testing.T) {
					bounds := ` minOccurs="2" maxOccurs="5"`
					if omitted {
						bounds = ` minOccurs="0" maxOccurs="0"`
					}
					root := sequenceAttributeExtensionSchema(edition, bounds, sequenceLanguageAnyURIMembers(), uses, "")
					root = strings.Replace(root, `</xs:schema>`, sequenceQNameTypes()+`</xs:schema>`, 1)
					first, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					if err != nil {
						t.Fatal(err)
					}
					second, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					if err != nil || !reflect.DeepEqual(first.Components(), second.Components()) {
						t.Fatalf("unstable schema: %v", err)
					}
					owner := modelGroupReferenceTestComplexTypeNamed(t, first, "urn:root", "Derived")
					base, hasBase := owner.BaseReference()
					baseID, hasBaseID := base.ComponentID()
					if !hasBase || !hasBaseID || baseID != first.FindKind(ComponentKindComplexTypeDefinition, mustTestQName(t, "urn:root", "Base"))[0].ID() || owner.BaseLoc() != complexContentTestLoc(t, root, `base="t:Base"`) || owner.DerivationLoc() != complexContentTestLoc(t, root, `<xs:extension`) {
						t.Fatalf("base = %v", base)
					}
					if omitted && owner.Particle() != nil {
						t.Fatalf("0/0 particle = %v", owner.Particle())
					}
					if !omitted {
						sequence, ok := owner.Particle().(SequenceParticle)
						if !ok || sequence.Occurrences().String() != "2/5" || sequence.Loc() != complexContentTestLoc(t, root, `<xs:sequence`) || len(sequence.Particles()) != 2 || sequence.Particles()[0].Occurrences().String() != "2/3" || sequence.Particles()[1].Occurrences().String() != "0/4" {
							t.Fatalf("sequence = %v", owner.Particle())
						}
						minimum := sequence.Occurrences().Minimum()
						minimum.value.SetInt64(99)
						if sequence.Occurrences().String() != "2/5" {
							t.Fatal("caller changed occurrence bounds")
						}
					}
					ordered := owner.AttributeUses()
					if len(ordered) != 4 || ordered[0].Name().Local() != "before" || ordered[1].Name().Local() != "named" || ordered[2].Name().Local() != "builtin" || ordered[3].Name().Local() != "after" {
						t.Fatalf("use order/omission = %v", ordered)
					}
					named, ok := ordered[1].(LocalAttributeUse)
					if !ok || named.Name() != mustTestQName(t, "", "named") || named.Loc() != complexContentTestLoc(t, root, `<xs:attribute name="named"`) || named.NameLoc() != complexContentTestLoc(t, root, `name="named"`) || named.TypeLoc() != complexContentTestLoc(t, root, `type="t:Child"`) || named.FormLoc() != complexContentTestLoc(t, root, `form="unqualified"`) || named.Use() != AttributeUseRequired || named.UseLoc() != complexContentTestLoc(t, root, `use="required"`) || named.DeclaredType() != mustTestQName(t, "urn:root", "Child") {
						t.Fatalf("named use = %v", ordered[1])
					}
					ref, hasRef := named.TypeReference()
					id, hasID := named.TypeID()
					refID, hasRefID := ref.ComponentID()
					if !hasRef || !hasID || !hasRefID || !ref.IsNamed() || ref.Kind() != SimpleTypeReferenceNamed || ref.Variety() != SimpleTypeVarietyAtomicRestriction || ref.Name() != named.DeclaredType() || ref.QName() != named.DeclaredType() || ref.Loc() != named.TypeLoc() || ref.VarietyLoc() != complexContentTestLoc(t, root, `<xs:restriction base="t:Parent"`) || id != refID || id != first.FindKind(ComponentKindSimpleTypeDefinition, mustTestQName(t, "urn:root", "Child"))[0].ID() {
						t.Fatalf("named type = %v/%v", ref, id)
					}
					builtin, ok := ordered[2].(LocalAttributeUse)
					builtRef, hasBuiltRef := builtin.TypeReference()
					builtID, hasBuiltID := builtin.TypeID()
					if !ok || !hasBuiltRef || !builtRef.IsBuiltin() || builtRef.QName() != mustTestQName(t, testXSDNamespace, "QName") || builtRef.Loc() != complexContentTestLoc(t, root, `type="xs:QName"`) || hasBuiltID || !builtID.IsZero() {
						t.Fatalf("builtin type = %v/%v", builtin, builtRef)
					}
					for _, candidate := range []SimpleTypeReference{ref, builtRef} {
						_, white := candidate.StringWhiteSpaceFacet()
						if white || candidate.StringEnumerationFacets().HasEnumeration() {
							t.Fatalf("facet-free QName = %v", candidate)
						}
					}
					ordered[1] = nil
					components := first.Components()
					components[0] = Component{}
					if owner.AttributeUses()[1] == nil || !reflect.DeepEqual(first.Components(), second.Components()) {
						t.Fatal("caller changed completed schema")
					}
					var walked []ComponentID
					if walkErr := first.Walk(func(component Component) error { walked = append(walked, component.ID()); return nil }); walkErr != nil {
						t.Fatal(walkErr)
					}
					if !reflect.DeepEqual(walked, componentIDs(first.Components())) {
						t.Fatalf("walk order = %v", walked)
					}
				})
			}
		}
	}
}

//nolint:gocognit // Public graph facts span all source edge forms.
func TestSequenceExtensionQNameGraphSources(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, graph := range []string{"forward", "included", "imported", "chameleon"} {
			t.Run(profile.name+"/"+graph, func(t *testing.T) {
				fixture := emptyComplexContentExtensionGraph(t, "1.0", graph)
				fixture.root = strings.Replace(fixture.root, `<xs:extension base="`+fixture.baseLexical+`"/>`, `<xs:extension base="`+fixture.baseLexical+`"><xs:sequence><xs:element name="value" type="xs:integer"/></xs:sequence><xs:attribute name="selected" type="xs:QName"/></xs:extension>`, 1)
				schema, err := discoverTestSchemaWithPolicy(t, fixture.root, fixture.fixtures, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				owner := modelGroupReferenceTestComplexTypeNamed(t, schema, "urn:root", "Derived")
				base, hasBase := owner.BaseReference()
				id, hasID := base.ComponentID()
				uses := owner.AttributeUses()
				if len(uses) != 1 {
					t.Fatalf("graph uses = %v", uses)
				}
				use, ok := uses[0].(LocalAttributeUse)
				if !ok {
					t.Fatalf("graph use = %T", uses[0])
				}
				if !hasBase || !hasID || id.Source() != fixture.baseSource || base.Loc() != complexContentTestLoc(t, fixture.root, `base="`+fixture.baseLexical+`"`) || use.TypeLoc() != complexContentTestLoc(t, fixture.root, `type="xs:QName"`) {
					t.Fatalf("graph facts = %v/%v", base, use)
				}
			})
		}
	}
}

//nolint:gocognit // Consumer diagnostics are independent public boundaries.
func TestSequenceExtensionQNameConsumersReject(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, kind := range []string{"builtin", "named"} {
			t.Run(profile.name+"/"+kind, func(t *testing.T) {
				lexical, extra := "xs:QName", ""
				if kind == "named" {
					lexical, extra = "t:Child", sequenceQNameTypes()
				}
				root := sequenceAttributeExtensionSchema("1.0", ` minOccurs="0" maxOccurs="0"`, `<xs:element ref="t:target"/>`, `<xs:attribute name="selected" type="`+lexical+`"/>`, "")
				root = strings.Replace(root, `</xs:schema>`, extra+`</xs:schema>`, 1)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				instanceErr := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<root xmlns="urn:root"/>`)))
				vd := requireDiagnostic(t, instanceErr)
				useLoc := complexContentTestLoc(t, root, `<xs:attribute name="selected"`)
				if vd.Class() != FailureUnsupported || vd.Code() != UnsupportedInstanceValidationCode || vd.Loc() != useLoc || vd.SpecRef() != instanceValidationSpecRef(profile.version) || !reflect.DeepEqual(vd.Related(), []Loc{complexContentTestLoc(t, root, `<xs:element name="root"`), complexContentTestLoc(t, root, `<xs:complexType name="Derived"`), useLoc}) || !errors.Is(instanceErr, errInstanceAttributes) {
					t.Fatalf("validation = %v", instanceErr)
				}
				output, generationErr := GenerateGo(schema, "generated")
				gd := requireDiagnostic(t, generationErr)
				if output != nil || gd.Class() != FailureUnsupported || gd.Code() != diagnosticCodegenUnsupported || gd.Loc() != useLoc || gd.SpecRef() != codegenDirectSequenceSpecReference(profile.version, codegenDirectSequenceParticlesReference) || !reflect.DeepEqual(gd.Related(), []Loc{complexContentTestLoc(t, root, `<xs:complexType name="Derived"`), useLoc}) || !errors.Is(generationErr, errCodegenUnsupported) {
					t.Fatalf("generation = %v/%v", output, generationErr)
				}
			})
		}
	}
}

//nolint:gocognit // Each excluded use shape is a separate public diagnostic boundary.
func TestSequenceExtensionQNameExcludedUses(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, test := range []struct {
			name, use, extra, marker, related string
			cause                             error
			useSpec                           bool
		}{
			{"inline restriction", `<xs:attribute name="a"><xs:simpleType><xs:restriction base="t:Child"/></xs:simpleType></xs:attribute>`, "", `<xs:simpleType><xs:restriction`, "", errSchemaAttributeUseUnsupported, false},
			{"inline list", `<xs:attribute name="a"><xs:simpleType><xs:list itemType="t:Child"/></xs:simpleType></xs:attribute>`, "", `<xs:simpleType><xs:list`, `<xs:list`, errSchemaAttributeUseUnsupported, true},
			{"inline union", `<xs:attribute name="a"><xs:simpleType><xs:union memberTypes="t:Child"/></xs:simpleType></xs:attribute>`, "", `<xs:simpleType><xs:union`, `<xs:union`, errSchemaAttributeUseUnsupported, true},
			{"named list", `<xs:attribute name="a" type="t:Broader"/>`, `<xs:simpleType name="Broader"><xs:list itemType="t:Child"/></xs:simpleType>`, `type="t:Broader"`, `<xs:simpleType name="Broader"`, errSchemaAttributeUseUnsupported, true},
			{"named union", `<xs:attribute name="a" type="t:Broader"/>`, `<xs:simpleType name="Broader"><xs:union memberTypes="t:Child"/></xs:simpleType>`, `type="t:Broader"`, `<xs:simpleType name="Broader"`, errSchemaAttributeUseUnsupported, true},
			{"ref named", `<xs:attribute ref="t:a"/>`, `<xs:attribute name="a" type="t:Child"/>`, `ref="t:a"`, `<xs:attribute name="a" type="t:Child"`, errSchemaAttributeReferenceUnsupported, true},
			{"ref builtin", `<xs:attribute ref="t:a"/>`, `<xs:attribute name="a" type="xs:QName"/>`, `ref="t:a"`, `<xs:attribute name="a" type="xs:QName"`, errSchemaAttributeReferenceUnsupported, true},
			{"ref inline", `<xs:attribute ref="t:a"/>`, `<xs:attribute name="a"><xs:simpleType><xs:restriction base="t:Child"/></xs:simpleType></xs:attribute>`, `<xs:simpleType><xs:restriction base="t:Child"`, "", errSchemaAttributeTypeUnsupported, false},
			{"named default", `<xs:attribute name="a" type="t:Child" default="t:v"/>`, "", `default="t:v"`, "", errSchemaAttributeUseUnsupported, true},
			{"named fixed", `<xs:attribute name="a" type="t:Child" fixed="t:v"/>`, "", `fixed="t:v"`, "", errSchemaAttributeUseUnsupported, true},
			{"builtin default", `<xs:attribute name="a" type="xs:QName" default="t:v"/>`, "", `default="t:v"`, "", errSchemaAttributeUseUnsupported, true},
			{"builtin fixed", `<xs:attribute name="a" type="xs:QName" fixed="t:v"/>`, "", `fixed="t:v"`, "", errSchemaAttributeUseUnsupported, true},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedSequenceLanguageAnyURIRoot("QName", test.use, test.extra)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				spec := schemaAttributeTypeSpecRef(profile.version)
				if test.useSpec {
					spec = schemaAttributeUseSpecRef(profile.version)
				}
				if strings.Contains(test.name, "default") || strings.Contains(test.name, "fixed") {
					spec = schemaComplexTypeExtensionSpecRef(profile.version)
				}
				var related []Loc
				if test.related != "" {
					related = []Loc{complexContentTestLoc(t, root, test.related)}
				}
				if test.name == "named list" {
					related = append(related, complexContentTestLoc(t, root, `<xs:list`))
				}
				if test.name == "named union" {
					related = append(related, complexContentTestLoc(t, root, `<xs:union`))
				}
				assertNCNameDiagnostic(t, schema, err, FailureUnsupported, UnsupportedSchemaSyntaxCode, complexContentTestLoc(t, root, test.marker), related, spec, test.cause)
				if !errors.Is(err, ErrUnsupported) || d.Class() != FailureUnsupported {
					t.Fatalf("unsupported exclusion = %v", err)
				}
			})
		}
	}
}

//nolint:gocognit // The newly admitted owner must preserve earlier dependency and facet failures.
func TestSequenceExtensionQNameAlternateExits(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, test := range []struct {
			name, use, replaceOld, replaceNew, marker, related, code, spec string
			class                                                          FailureClass
			cause                                                          error
		}{
			{"invalid bounds", `<xs:attribute name="a" type="t:Child"/>`, `<xs:sequence minOccurs="2" maxOccurs="5">`, `<xs:sequence minOccurs="5" maxOccurs="2">`, `<xs:sequence minOccurs="5"`, `minOccurs="5"`, invalidSchemaCompositionCode, schemaParticleCorrectSpecRef(profile.version), FailureInvalid, errParticleOccurrenceMinimumExceedsMaximum},
			{"missing type", `<xs:attribute name="a" type="t:Missing" use="prohibited"/>`, "", "", `type="t:Missing"`, "", diagnosticSchemaAttributeTypeUnresolvedCode, schemaAttributeTypeSpecRef(profile.version), FailureInvalid, errSchemaAttributeTypeUnresolved},
			{"wrong type kind", `<xs:attribute name="a" type="t:target"/>`, "", "", `type="t:target"`, `<xs:element name="target"`, diagnosticSchemaAttributeTypeWrongKindCode, schemaAttributeTypeSpecRef(profile.version), FailureInvalid, errSchemaAttributeTypeWrongKind},
			{"type cycle", `<xs:attribute name="a" type="t:Direct"/>`, `<xs:restriction base="xs:QName"/>`, `<xs:restriction base="t:Child"/>`, `type="t:Direct"`, "", diagnosticSchemaAttributeTypeCycleCode, schemaAttributeTypeSpecRef(profile.version), FailureInvalid, errSchemaSimpleTypeBaseCycle},
			{"duplicate use", `<xs:attribute name="a" type="t:Child"/><xs:attribute name="a" type="xs:QName"/>`, "", "", `<xs:attribute name="a" type="xs:QName"`, `<xs:attribute name="a" type="t:Child"`, diagnosticSchemaAttributeUseDuplicateCode, schemaAttributeUseSpecRef(profile.version), FailureInvalid, errSchemaAttributeUseDuplicate},
			{"missing particle target", `<xs:attribute name="a" type="t:Child"/>`, `ref="t:target"`, `ref="t:Missing"`, `ref="t:Missing"`, "", diagnosticSchemaElementReferenceUnresolvedCode, schemaElementReferenceSpecRef(profile.version), FailureInvalid, errSchemaElementReferenceUnresolved},
			{"missing base", `<xs:attribute name="a" type="t:Child"/>`, `base="t:Base"`, `base="t:Missing"`, `base="t:Missing"`, "", invalidSchemaCompositionCode, schemaComplexTypeExtensionSpecRef(profile.version), FailureInvalid, errSchemaComplexTypeBaseUnresolved},
			{"wrong base kind", `<xs:attribute name="a" type="t:Child"/>`, `base="t:Base"`, `base="t:Direct"`, `base="t:Direct"`, `<xs:simpleType name="Direct"`, invalidSchemaCompositionCode, schemaComplexTypeExtensionSpecRef(profile.version), FailureInvalid, errSchemaComplexTypeBaseWrongKind},
			{"base cycle", `<xs:attribute name="a" type="t:Child"/>`, `base="t:Base"`, `base="t:Derived"`, `base="t:Derived"`, "", invalidSchemaCompositionCode, schemaComplexTypeExtensionSpecRef(profile.version), FailureInvalid, errSchemaComplexTypeBaseCycle},
			{"base final", `<xs:attribute name="a" type="t:Child"/>`, `<xs:complexType name="Base">`, `<xs:complexType name="Base" final="extension">`, `base="t:Base"`, `final="extension"`, invalidSchemaCompositionCode, schemaComplexTypeExtensionSpecRef(profile.version), FailureInvalid, errSchemaComplexTypeBaseUnsupported},
			{"nonempty base", `<xs:attribute name="a" type="t:Child"/>`, `<xs:complexContent><xs:restriction base="xs:anyType"><xs:anyAttribute namespace="##other" processContents="lax"/></xs:restriction></xs:complexContent>`, `<xs:sequence><xs:element name="baseValue" type="xs:integer"/></xs:sequence>`, `base="t:Base"`, `<xs:sequence><xs:element name="baseValue"`, UnsupportedSchemaSyntaxCode, schemaComplexTypeExtensionSpecRef(profile.version), FailureUnsupported, errSchemaComplexTypeBaseNonEmpty},
			{"used base", `<xs:attribute name="a" type="t:Child"/>`, `<xs:complexContent><xs:restriction base="xs:anyType"><xs:anyAttribute namespace="##other" processContents="lax"/></xs:restriction></xs:complexContent>`, `<xs:attribute name="inherited" type="xs:boolean"/>`, `base="t:Base"`, `<xs:complexType name="Base"`, UnsupportedSchemaSyntaxCode, schemaComplexTypeExtensionSpecRef(profile.version), FailureUnsupported, errSchemaComplexTypeBaseUnsupported},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedSequenceLanguageAnyURIRoot("QName", test.use, "")
				if test.name == "missing particle target" {
					root = strings.Replace(root, `<xs:element name="local" type="xs:integer" minOccurs="2" maxOccurs="3"/>`, `<xs:element ref="t:target"/>`, 1)
				}
				if test.replaceOld != "" {
					root = strings.Replace(root, test.replaceOld, test.replaceNew, 1)
				}
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				var related []Loc
				if test.related != "" {
					related = []Loc{complexContentTestLoc(t, root, test.related)}
				}
				if test.name == "invalid bounds" {
					related = append(related, complexContentTestLoc(t, root, `maxOccurs="2"`))
				}
				if test.name == "nonempty base" {
					related = []Loc{complexContentTestLoc(t, root, `<xs:complexType name="Base"`), complexContentTestLoc(t, root, test.related)}
				}
				if test.name == "type cycle" {
					related = []Loc{complexContentTestLoc(t, root, `<xs:attribute name="a"`), complexContentTestLoc(t, root, `base="t:Child"`), complexContentTestLoc(t, root, `base="t:Direct"`), complexContentTestLoc(t, root, `<xs:simpleType name="Direct"`), complexContentTestLoc(t, root, `<xs:simpleType name="Child"`)}
				}
				assertNCNameDiagnostic(t, schema, err, test.class, test.code, complexContentTestLoc(t, root, test.marker), related, test.spec, test.cause)
			})
		}
	}
}

func TestSequenceExtensionQNameAcquisitionCause(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		root := sequenceAttributeExtensionSchema("1.0", "", `<xs:element ref="t:target"/>`, `<xs:attribute name="a" type="xs:QName"/>`, "")
		root = strings.Replace(root, `<xs:element name="root"`, `<xs:include schemaLocation="missing.xsd"/><xs:element name="root"`, 1)
		source, sourceErr := NewResolvedSource(context.Background(), "root.xsd", io.NopCloser(strings.NewReader(root)))
		if sourceErr != nil {
			t.Fatal(sourceErr)
		}
		cause := errors.New("QName graph source unavailable")
		schema, err := ParseSchemaWithPolicy(source, &discoveryResolver{failures: map[string]error{"missing.xsd": cause}}, profile.policy)
		assertNCNameDiagnostic(t, schema, err, FailureResolution, SourceResolveCode, complexContentTestLoc(t, root, `<xs:include`), nil, "", cause)
	}
}

func TestSequenceExtensionQNameInvalidTypeLexical(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, lexical := range []string{"t:bad:QName", "bad:QName"} {
			t.Run(profile.name+"/"+lexical, func(t *testing.T) {
				root := sequenceAttributeExtensionSchema("1.0", ` minOccurs="0" maxOccurs="0"`, `<xs:element ref="t:target"/>`, `<xs:attribute name="a" type="`+lexical+`" use="prohibited"/>`, "")
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertZeroSchema(t, schema)
				d := requireDiagnostic(t, err)
				if d.Class() != FailureInvalid || d.Code() != invalidSchemaConditionalCode || d.Loc() != complexContentTestLoc(t, root, `type="`+lexical+`"`) || d.SpecRef() != schemaAttributeUseSpecRef(profile.version) || len(d.Related()) != 0 {
					t.Fatalf("invalid lexical QName = %v related=%v", err, d.Related())
				}
			})
		}
	}
}

//nolint:gocognit // Named QName identities cross all supported graph edge kinds.
func TestSequenceExtensionQNameNamedTypeGraph(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		t.Run(profile.name, func(t *testing.T) {
			root, fixtures := namedLanguageAnyURIGraph("QName", "empty")
			root = strings.Replace(root, `<xs:complexType name="Record">`, `<xs:complexType name="Base"/><xs:complexType name="Record"><xs:complexContent><xs:extension base="r:Base"><xs:sequence minOccurs="1" maxOccurs="3"><xs:element ref="r:root" minOccurs="0" maxOccurs="2"/></xs:sequence>`, 1)
			root = strings.Replace(root, `<xs:attribute name="after" type="xs:boolean"/></xs:complexType>`, `<xs:attribute name="after" type="xs:boolean"/></xs:extension></xs:complexContent></xs:complexType>`, 1)
			schema, err := parseIDUseSchema(t, root, fixtures, profile.policy)
			if err != nil {
				t.Fatal(err)
			}
			owner := modelGroupReferenceTestComplexTypeNamed(t, schema, "urn:root", "Record")
			base, hasBase := owner.BaseReference()
			baseID, hasBaseID := base.ComponentID()
			if !hasBase || !hasBaseID || baseID != schema.FindKind(ComponentKindComplexTypeDefinition, mustTestQName(t, "urn:root", "Base"))[0].ID() || base.Loc() != elementReferenceTestAttributeLoc(t, root, `base="r:Base"`) {
				t.Fatalf("base facts = %v", base)
			}
			particle, ok := owner.Particle().(SequenceParticle)
			if !ok || particle.Occurrences().String() != "1/3" || len(particle.Particles()) != 1 || particle.Particles()[0].Occurrences().String() != "0/2" || particle.Particles()[0].Loc() != elementReferenceTestAttributeLoc(t, root, `<xs:element ref="r:root"`) {
				t.Fatalf("particle facts = %v", owner.Particle())
			}
			uses := owner.AttributeUses()
			if len(uses) != 6 || uses[5].Name().Local() != "after" {
				t.Fatalf("use order = %v", uses)
			}
			for index, want := range []struct{ lexical, namespace, local, source string }{
				{"r:Direct", "urn:root", "Direct", "root.xsd"},
				{"r:Child", "urn:root", "Child", "root.xsd"},
				{"r:Included", "urn:root", "Included", "included.xsd"},
				{"r:Adopted", "urn:root", "Adopted", "chameleon.xsd"},
				{"o:Imported", "urn:other", "Imported", "other.xsd"},
			} {
				use, ok := uses[index].(LocalAttributeUse)
				if !ok || use.DeclaredType() != mustTestQName(t, want.namespace, want.local) || use.TypeLoc() != elementReferenceTestAttributeLoc(t, root, `type="`+want.lexical+`"`) {
					t.Fatalf("use %d = %v", index, uses[index])
				}
				ref, hasRef := use.TypeReference()
				id, hasID := use.TypeID()
				if !hasRef || !hasID || !ref.IsNamed() || ref.QName() != use.DeclaredType() || ref.Loc() != use.TypeLoc() || ref.Variety() != SimpleTypeVarietyAtomicRestriction || id.Source() != SourceID(want.source) || id != componentIDForName(t, schema, use.DeclaredType()) {
					t.Fatalf("named type %d = %v/%v", index, ref, id)
				}
			}
			wantSources := []SourceID{"root.xsd", "included.xsd", "chameleon.xsd", "other.xsd"}
			for index, document := range schema.Documents() {
				if index >= len(wantSources) || document.Source() != wantSources[index] {
					t.Fatalf("document order = %v", schema.Documents())
				}
			}
			if len(schema.Documents()) != len(wantSources) {
				t.Fatalf("documents = %v", schema.Documents())
			}
		})
	}
}

func TestSequenceExtensionQNameFacetAndVisibility(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, facet := range []struct{ name, declaration, marker string }{
			{"direct pattern", `<xs:simpleType name="Bad"><xs:restriction base="xs:QName"><xs:pattern value=".*"/></xs:restriction></xs:simpleType>`, `<xs:pattern`},
			{"inherited enumeration", `<xs:simpleType name="Parent"><xs:restriction base="xs:QName"><xs:enumeration value="t:v"/></xs:restriction></xs:simpleType><xs:simpleType name="Bad"><xs:restriction base="t:Parent"/></xs:simpleType>`, `<xs:enumeration`},
		} {
			t.Run(profile.name+"/"+facet.name, func(t *testing.T) {
				root := sequenceAttributeExtensionSchema("1.0", ` minOccurs="0" maxOccurs="0"`, `<xs:element ref="t:target"/>`, `<xs:attribute name="a" type="t:Bad" use="prohibited"/>`, "")
				root = strings.Replace(root, `</xs:schema>`, facet.declaration+`</xs:schema>`, 1)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNCNameDiagnostic(t, schema, err, FailureUnsupported, UnsupportedDatatypeFacetCode, complexContentTestLoc(t, root, facet.marker), nil, qnameFacetSpecRef(profile.version), ErrUnsupported)
			})
		}
		t.Run(profile.name+"/invisible", func(t *testing.T) {
			root := sequenceAttributeExtensionSchema("1.0", ` minOccurs="0" maxOccurs="0"`, `<xs:element ref="t:target"/>`, `<xs:attribute name="a" type="o:Hidden" use="prohibited"/>`, "")
			root = strings.Replace(root, `xmlns:t="urn:root"`, `xmlns:t="urn:root" xmlns:o="urn:other"`, 1)
			root = strings.Replace(root, `<xs:element name="root"`, `<xs:include schemaLocation="bridge.xsd"/><xs:element name="root"`, 1)
			fixtures := map[string]discoveryFixture{
				"bridge.xsd": {id: "bridge.xsd", contents: `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:root"><xs:import namespace="urn:other" schemaLocation="other.xsd"/></xs:schema>`},
				"other.xsd":  {id: "other.xsd", contents: `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:other"><xs:simpleType name="Hidden"><xs:restriction base="xs:QName"/></xs:simpleType></xs:schema>`},
			}
			schema, err := discoverTestSchemaWithPolicy(t, root, fixtures, profile.policy)
			assertNCNameDiagnostic(t, schema, err, FailureInvalid, diagnosticSchemaAttributeTypeUnresolvedCode, complexContentTestLoc(t, root, `type="o:Hidden"`), nil, schemaAttributeTypeSpecRef(profile.version), errSchemaAttributeTypeUnresolved)
		})
	}
}

//nolint:gocognit // The owner exclusions remain distinct even with the same QName attribute.
func TestSequenceExtensionQNameExcludedOwners(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, lexical := range []string{"xs:QName", "t:Child"} {
			for _, shape := range []string{"attribute-only", "choice", "grouped", "anonymous"} {
				t.Run(profile.name+"/"+lexical+"/"+shape, func(t *testing.T) {
					root := sequenceAttributeExtensionSchema("1.0", "", `<xs:element ref="t:target"/>`, `<xs:attribute name="selected" type="`+lexical+`"/>`, "")
					root = strings.Replace(root, `</xs:schema>`, sequenceQNameTypes()+`</xs:schema>`, 1)
					switch shape {
					case "attribute-only":
						root = strings.Replace(root, `<xs:sequence><xs:element ref="t:target"/></xs:sequence>`, "", 1)
					case "choice":
						root = strings.Replace(root, `<xs:sequence><xs:element ref="t:target"/></xs:sequence>`, `<xs:choice><xs:element ref="t:target"/></xs:choice>`, 1)
					case "grouped":
						root = strings.Replace(root, `<xs:sequence><xs:element ref="t:target"/></xs:sequence>`, `<xs:group ref="t:Fields"/>`, 1)
						root = strings.Replace(root, `</xs:schema>`, `<xs:group name="Fields"><xs:sequence><xs:element ref="t:target"/></xs:sequence></xs:group></xs:schema>`, 1)
					case "anonymous":
						root = strings.Replace(root, `<xs:complexType name="Derived">`, `<xs:element name="wrapper"><xs:complexType>`, 1)
						root = strings.Replace(root, `</xs:complexContent></xs:complexType>`, `</xs:complexContent></xs:complexType></xs:element>`, 1)
						root = strings.Replace(root, `<xs:element name="root" type="t:Derived"/>`, "", 1)
					}
					schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
					marker := `type="` + lexical + `"`
					code, spec, cause := UnsupportedSchemaSyntaxCode, schemaAttributeTypeSpecRef(profile.version), errSchemaAttributeUseUnsupported
					if shape == "attribute-only" {
						marker, spec, cause = `<xs:attribute name="selected"`, schemaComplexContentExtensionSpecRef(profile.version), ErrUnsupported
					}
					if shape == "choice" {
						marker, spec, cause = `<xs:attribute name="selected"`, schemaComplexTypeExtensionSpecRef(profile.version), ErrUnsupported
					}
					assertNCNameDiagnostic(t, schema, err, FailureUnsupported, code, complexContentTestLoc(t, root, marker), nil, spec, cause)
				})
			}
		}
	}
}
