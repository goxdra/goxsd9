package goxsd9

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func groupedQNameRoot(group, uses, extra string) string {
	root := groupedExtensionSchema("1.1", group, uses)
	return strings.Replace(root, `</xs:schema>`, extra+`</xs:schema>`, 1)
}

//nolint:gocognit,funlen // The admitted view couples ordered uses to base, group, and named-type identities.
func TestGroupedQNamePublicFacts(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, omitted := range []bool{false, true} {
			name := profile.name + "/present"
			group := ` minOccurs="2" maxOccurs="3"`
			if omitted {
				name = profile.name + "/omitted"
				group = ` minOccurs="0" maxOccurs="0"`
			}
			t.Run(name, func(t *testing.T) {
				uses := `<xs:attribute name="before" type="xs:boolean"/>` +
					`<xs:attribute name="built" type="xs:QName" use="required" form="unqualified"/>` +
					`<xs:attribute name="named" type="t:Child"/>` +
					`<xs:attribute name="gone" type="xs:QName" use="prohibited"/>` +
					`<xs:attribute name="after" type="xs:integer"/>`
				root := groupedQNameRoot(group, uses, `<xs:simpleType name="Child"><xs:restriction base="t:Parent"/></xs:simpleType><xs:simpleType name="Parent"><xs:restriction base="xs:QName"/></xs:simpleType>`)
				first, err := parseIDUseSchema(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				second, err := parseIDUseSchema(t, root, nil, profile.policy)
				if err != nil || !reflect.DeepEqual(first.Components(), second.Components()) {
					t.Fatalf("repeated parse = %v", err)
				}
				owner := modelGroupReferenceTestComplexTypeNamed(t, first, "urn:root", "Derived")
				base, hasBase := owner.BaseReference()
				baseID, hasBaseID := base.ComponentID()
				bases := first.FindKind(ComponentKindComplexTypeDefinition, mustTestQName(t, "urn:root", "Base"))
				if owner.Loc() != complexContentTestLoc(t, root, `<xs:complexType name="Derived"`) || owner.Derivation() != ComplexTypeDerivationExtension || owner.DerivationLoc() != complexContentTestLoc(t, root, `<xs:extension`) || owner.Base() != mustTestQName(t, "urn:root", "Base") || owner.BaseLoc() != complexContentTestLoc(t, root, `base="t:Base"`) || !hasBase || !hasBaseID || len(bases) != 1 || baseID != bases[0].ID() || base.Loc() != owner.BaseLoc() {
					t.Fatalf("owner/base = %v/%v", owner, base)
				}
				groups := first.FindKind(ComponentKindModelGroupDefinition, mustTestQName(t, "urn:root", "Fields"))
				if len(groups) != 1 {
					t.Fatalf("group = %v", groups)
				}
				if omitted {
					if owner.Particle() != nil {
						t.Fatalf("0/0 group = %v", owner.Particle())
					}
				}
				if !omitted {
					particle, ok := owner.Particle().(ModelGroupReferenceParticle)
					if !ok || particle.Ref() != mustTestQName(t, "urn:root", "Fields") || particle.TargetID() != groups[0].ID() || particle.Occurrences().String() != "2/3" || particle.Loc() != complexContentTestLoc(t, root, `<xs:group ref="t:Fields"`) || particle.RefLoc() != complexContentTestLoc(t, root, `ref="t:Fields"`) {
						t.Fatalf("group particle = %v", owner.Particle())
					}
					minimum := particle.Occurrences().Minimum()
					maximum, finite := particle.Occurrences().Maximum().Finite()
					if !finite {
						t.Fatal("finite bound lost")
					}
					minimum.value.SetInt64(9)
					maximum.value.SetInt64(9)
					if owner.Particle().Occurrences().String() != "2/3" {
						t.Fatal("caller mutated group bounds")
					}
				}
				usesFound := owner.AttributeUses()
				if len(usesFound) != 4 || usesFound[0].Name().Local() != "before" || usesFound[1].Name().Local() != "built" || usesFound[2].Name().Local() != "named" || usesFound[3].Name().Local() != "after" {
					t.Fatalf("ordered uses = %v", usesFound)
				}
				built, ok := usesFound[1].(LocalAttributeUse)
				builtRef, hasRef := built.TypeReference()
				builtID, hasID := built.TypeID()
				if !ok || !hasRef || !builtRef.IsBuiltin() || builtRef.Variety() != SimpleTypeVarietyAtomicRestriction || built.Name() != mustTestQName(t, "", "built") || built.DeclaredType() != mustTestQName(t, testXSDNamespace, "QName") || built.Loc() != complexContentTestLoc(t, root, `<xs:attribute name="built"`) || built.NameLoc() != complexContentTestLoc(t, root, `name="built"`) || built.TypeLoc() != complexContentTestLoc(t, root, `type="xs:QName"`) || built.Use() != AttributeUseRequired || built.UseLoc() != complexContentTestLoc(t, root, `use="required"`) || built.FormLoc() != complexContentTestLoc(t, root, `form="unqualified"`) || builtRef.Loc() != built.TypeLoc() || builtRef.QName() != built.DeclaredType() || hasID || !builtID.IsZero() {
					t.Fatalf("built use = %v/%v", built, builtRef)
				}
				named, ok := usesFound[2].(LocalAttributeUse)
				namedRef, hasRef := named.TypeReference()
				namedID, hasID := named.TypeID()
				refID, hasRefID := namedRef.ComponentID()
				child := first.FindKind(ComponentKindSimpleTypeDefinition, mustTestQName(t, "urn:root", "Child"))
				if !ok || !hasRef || !hasID || !hasRefID || len(child) != 1 || !namedRef.IsNamed() || named.Name() != mustTestQName(t, "urn:root", "named") || named.DeclaredType() != mustTestQName(t, "urn:root", "Child") || named.TypeLoc() != complexContentTestLoc(t, root, `type="t:Child"`) || namedRef.Loc() != named.TypeLoc() || namedRef.VarietyLoc() != complexContentTestLoc(t, root, `<xs:restriction base="t:Parent"`) || namedRef.Variety() != SimpleTypeVarietyAtomicRestriction || namedRef.QName() != named.DeclaredType() || namedID != refID || namedID != child[0].ID() {
					t.Fatalf("named use = %v/%v", named, namedRef)
				}
				for _, reference := range []SimpleTypeReference{builtRef, namedRef} {
					_, hasWhite := reference.StringWhiteSpaceFacet()
					if hasWhite || reference.StringEnumerationFacets().HasEnumeration() {
						t.Fatalf("QName string facets = %v", reference)
					}
				}
				usesFound[1] = nil
				components := first.Components()
				components[0] = Component{}
				if owner.AttributeUses()[1] == nil || !reflect.DeepEqual(first.Components(), second.Components()) {
					t.Fatal("caller mutated schema")
				}
				var walk []ComponentID
				if err := first.Walk(func(c Component) error { walk = append(walk, c.ID()); return nil }); err != nil || !reflect.DeepEqual(walk, componentIDs(first.Components())) {
					t.Fatalf("walk order = %v/%v", walk, err)
				}
			})
		}
	}
}

//nolint:gocognit // Both consumers need independent located exits for each type form.
func TestGroupedQNameConsumersReject(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, kind := range []string{"builtin", "named"} {
			t.Run(profile.name+"/"+kind, func(t *testing.T) {
				lexical, extra := "xs:QName", ""
				if kind == "named" {
					lexical, extra = "t:Alias", `<xs:simpleType name="Alias"><xs:restriction base="xs:QName"/></xs:simpleType>`
				}
				root := groupedQNameRoot("", `<xs:attribute name="selected" type="`+lexical+`"/>`, extra)
				schema, err := parseIDUseSchema(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				useLoc := complexContentTestLoc(t, root, `<xs:attribute name="selected"`)
				ownerLoc := complexContentTestLoc(t, root, `<xs:complexType name="Derived"`)
				rootLoc := complexContentTestLoc(t, root, `<xs:element name="root"`)
				instanceErr := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<root xmlns="urn:root"/>`)))
				vd := requireDiagnostic(t, instanceErr)
				if vd.Class() != FailureUnsupported || vd.Code() != UnsupportedInstanceValidationCode || vd.Loc() != useLoc || vd.SpecRef() != instanceValidationSpecRef(profile.version) || !reflect.DeepEqual(vd.Related(), []Loc{rootLoc, ownerLoc, useLoc}) || !errors.Is(instanceErr, errInstanceAttributes) {
					t.Fatalf("validation = %v", instanceErr)
				}
				output, generationErr := GenerateGo(schema, "generated")
				gd := requireDiagnostic(t, generationErr)
				if output != nil || gd.Class() != FailureUnsupported || gd.Code() != diagnosticCodegenUnsupported || gd.Loc() != useLoc || gd.SpecRef() != codegenDirectSequenceSpecReference(profile.version, codegenDirectSequenceParticlesReference) || !reflect.DeepEqual(gd.Related(), []Loc{ownerLoc, useLoc}) || !errors.Is(generationErr, errCodegenUnsupported) {
					t.Fatalf("generation = %v/%v", output, generationErr)
				}
			})
		}
	}
}

func TestGroupedQNameExcludedForms(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, test := range []struct {
			name, use, extra, marker, spec string
			cause                          error
		}{
			{"inline", `<xs:attribute name="a"><xs:simpleType><xs:restriction base="xs:QName"/></xs:simpleType></xs:attribute>`, "", `<xs:simpleType`, schemaAttributeTypeSpecRef(profile.version), errSchemaAttributeTypeUnsupported},
			{"inline list", `<xs:attribute name="a"><xs:simpleType><xs:list itemType="xs:QName"/></xs:simpleType></xs:attribute>`, "", `<xs:simpleType`, schemaAttributeTypeSpecRef(profile.version), errSchemaAttributeTypeUnsupported},
			{"inline union", `<xs:attribute name="a"><xs:simpleType><xs:union memberTypes="xs:QName"/></xs:simpleType></xs:attribute>`, "", `<xs:simpleType`, schemaAttributeTypeSpecRef(profile.version), errSchemaAttributeTypeUnsupported},
			{"named list", `<xs:attribute name="a" type="t:List"/>`, `<xs:simpleType name="List"><xs:list itemType="xs:QName"/></xs:simpleType>`, `type="t:List"`, schemaAttributeTypeSpecRef(profile.version), errSchemaAttributeTypeUnsupported},
			{"named union", `<xs:attribute name="a" type="t:Union"/>`, `<xs:simpleType name="Union"><xs:union memberTypes="xs:QName"/></xs:simpleType>`, `type="t:Union"`, schemaAttributeTypeSpecRef(profile.version), errSchemaAttributeTypeUnsupported},
			{"builtin default", `<xs:attribute name="a" type="xs:QName" default="t:v"/>`, "", `default="t:v"`, schemaComplexTypeExtensionSpecRef(profile.version), errSchemaAttributeUseUnsupported},
			{"builtin fixed", `<xs:attribute name="a" type="xs:QName" fixed="t:v"/>`, "", `fixed="t:v"`, schemaComplexTypeExtensionSpecRef(profile.version), errSchemaAttributeUseUnsupported},
			{"named default", `<xs:attribute name="a" type="t:Alias" default="t:v"/>`, `<xs:simpleType name="Alias"><xs:restriction base="xs:QName"/></xs:simpleType>`, `default="t:v"`, schemaComplexTypeExtensionSpecRef(profile.version), errSchemaAttributeUseUnsupported},
			{"named fixed", `<xs:attribute name="a" type="t:Alias" fixed="t:v"/>`, `<xs:simpleType name="Alias"><xs:restriction base="xs:QName"/></xs:simpleType>`, `fixed="t:v"`, schemaComplexTypeExtensionSpecRef(profile.version), errSchemaAttributeUseUnsupported},
			{"ref builtin", `<xs:attribute ref="t:a"/>`, `<xs:attribute name="a" type="xs:QName"/>`, `ref="t:a"`, schemaAttributeUseSpecRef(profile.version), errSchemaAttributeReferenceUnsupported},
			{"ref named", `<xs:attribute ref="t:a"/>`, `<xs:attribute name="a" type="t:Alias"/><xs:simpleType name="Alias"><xs:restriction base="xs:QName"/></xs:simpleType>`, `ref="t:a"`, schemaAttributeUseSpecRef(profile.version), errSchemaAttributeReferenceUnsupported},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := groupedQNameRoot("", test.use, test.extra)
				schema, err := parseIDUseSchema(t, root, nil, profile.policy)
				var related []Loc
				if strings.HasPrefix(test.name, "ref") {
					related = []Loc{complexContentTestLoc(t, root, `<xs:attribute name="a"`)}
				}
				assertNCNameDiagnostic(t, schema, err, FailureUnsupported, UnsupportedSchemaSyntaxCode, complexContentTestLoc(t, root, test.marker), related, test.spec, test.cause)
			})
		}
	}
}

//nolint:gocognit // Cross-document type, base, and group identities share the same completed owner.
func TestGroupedQNameGraphFacts(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, graph := range []struct{ name, directive, prefix, namespace, source string }{
			{"forward", "", "r", "urn:root", "root.xsd"},
			{"include", `<xs:include schemaLocation="part.xsd"/>`, "r", "urn:root", "part.xsd"},
			{"import", `<xs:import namespace="urn:other" schemaLocation="part.xsd"/>`, "o", "urn:other", "part.xsd"},
			{"chameleon", `<xs:include schemaLocation="part.xsd"/>`, "r", "urn:root", "part.xsd"},
		} {
			t.Run(profile.name+"/"+graph.name, func(t *testing.T) {
				definitions := `<xs:group name="Fields"><xs:sequence><xs:element ref="` + graph.prefix + `:value"/></xs:sequence></xs:group><xs:element name="value" type="xs:integer"/><xs:simpleType name="Alias"><xs:restriction base="xs:QName"/></xs:simpleType><xs:complexType name="Base"/>`
				if graph.name == "chameleon" {
					definitions = strings.ReplaceAll(definitions, `r:value`, `value`)
				}
				root := languageUseRoot(graph.directive + `<xs:complexType name="Derived"><xs:complexContent><xs:extension base="` + graph.prefix + `:Base"><xs:group ref="` + graph.prefix + `:Fields" minOccurs="1" maxOccurs="3"/><xs:attribute name="q" type="` + graph.prefix + `:Alias"/></xs:extension></xs:complexContent></xs:complexType>`)
				root = strings.Replace(root, `xmlns:r="urn:root"`, `xmlns:r="urn:root" xmlns:o="urn:other"`, 1)
				fixtures := map[string]discoveryFixture{}
				contents := root
				if graph.name == "forward" {
					root = strings.Replace(root, `</xs:schema>`, definitions+`</xs:schema>`, 1)
					contents = root
				}
				if graph.name != "forward" {
					declaredNS := ` targetNamespace="` + graph.namespace + `"`
					if graph.name == "chameleon" {
						declaredNS = ""
					}
					contents = `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:r="urn:root" xmlns:o="urn:other"` + declaredNS + `>` + definitions + `</xs:schema>`
					fixtures["part.xsd"] = discoveryFixture{id: "part.xsd", contents: contents}
				}
				schema, err := parseIDUseSchema(t, root, fixtures, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				owner := modelGroupReferenceTestComplexTypeNamed(t, schema, "urn:root", "Derived")
				base, hasBase := owner.BaseReference()
				baseID, hasBaseID := base.ComponentID()
				bases := schema.FindKind(ComponentKindComplexTypeDefinition, mustTestQName(t, graph.namespace, "Base"))
				group, hasGroup := owner.Particle().(ModelGroupReferenceParticle)
				groups := schema.FindKind(ComponentKindModelGroupDefinition, mustTestQName(t, graph.namespace, "Fields"))
				uses := owner.AttributeUses()
				if !hasBase || !hasBaseID || len(bases) != 1 || baseID != bases[0].ID() || baseID.Source() != SourceID(graph.source) || base.Name() != mustTestQName(t, graph.namespace, "Base") || base.Loc() != complexContentTestLoc(t, root, `base="`+graph.prefix+`:Base"`) || !hasGroup || len(groups) != 1 || group.Ref() != mustTestQName(t, graph.namespace, "Fields") || group.TargetID() != groups[0].ID() || group.TargetID().Source() != SourceID(graph.source) || group.Occurrences().String() != "1/3" || group.RefLoc() != complexContentTestLoc(t, root, `ref="`+graph.prefix+`:Fields"`) || len(uses) != 1 {
					t.Fatalf("graph base/group/uses = %v/%v/%v", base, group, uses)
				}
				use, ok := uses[0].(LocalAttributeUse)
				ref, hasRef := use.TypeReference()
				id, hasID := use.TypeID()
				aliases := schema.FindKind(ComponentKindSimpleTypeDefinition, mustTestQName(t, graph.namespace, "Alias"))
				if !ok || !hasRef || !hasID || len(aliases) != 1 || use.DeclaredType() != mustTestQName(t, graph.namespace, "Alias") || use.TypeLoc() != complexContentTestLoc(t, root, `type="`+graph.prefix+`:Alias"`) || ref.QName() != use.DeclaredType() || ref.Loc() != use.TypeLoc() || ref.VarietyLoc() != complexContentTestSourceLoc(t, SourceID(graph.source), contents, `<xs:restriction base="xs:QName"`) || id != aliases[0].ID() || id.Source() != SourceID(graph.source) {
					t.Fatalf("graph QName = %v/%v/%v", use, ref, id)
				}
			})
		}
	}
}

//nolint:gocognit // Competing failures at the grouped boundary must remain located and classified.
func TestGroupedQNameDependencyExits(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, test := range []struct {
			name, old, replacement, marker, related, code, spec string
			class                                               FailureClass
			cause                                               error
		}{
			{"missing group", `ref="t:Fields"`, `ref="t:Missing"`, `ref="t:Missing"`, "", diagnosticSchemaModelGroupReferenceUnresolvedCode, schemaModelGroupReferenceSpecRef(profile.version), FailureInvalid, errSchemaModelGroupReferenceUnresolved},
			{"wrong group kind", `ref="t:Fields"`, `ref="t:root"`, `ref="t:root"`, `<xs:element name="root"`, diagnosticSchemaModelGroupReferenceWrongKindCode, schemaModelGroupReferenceSpecRef(profile.version), FailureInvalid, errSchemaModelGroupReferenceWrongKind},
			{"bad group bounds", `minOccurs="1" maxOccurs="3"`, `minOccurs="4" maxOccurs="3"`, `<xs:group ref="t:Fields"`, `minOccurs="4"`, invalidSchemaCompositionCode, schemaParticleCorrectSpecRef(profile.version), FailureInvalid, errParticleOccurrenceMinimumExceedsMaximum},
			{"missing type", `type="t:Alias"`, `type="t:Missing"`, `type="t:Missing"`, "", diagnosticSchemaAttributeTypeUnresolvedCode, schemaAttributeTypeSpecRef(profile.version), FailureInvalid, errSchemaAttributeTypeUnresolved},
			{"wrong type kind", `type="t:Alias"`, `type="t:Fields"`, `type="t:Fields"`, `<xs:group name="Fields"`, diagnosticSchemaAttributeTypeWrongKindCode, schemaAttributeTypeSpecRef(profile.version), FailureInvalid, errSchemaAttributeTypeWrongKind},
			{"type cycle", `base="xs:QName"`, `base="t:Alias"`, `type="t:Alias"`, "", diagnosticSchemaAttributeTypeCycleCode, schemaAttributeTypeSpecRef(profile.version), FailureInvalid, errSchemaSimpleTypeBaseCycle},
			{"QName facet", `<xs:restriction base="xs:QName"/>`, `<xs:restriction base="xs:QName"><xs:pattern value=".*"/></xs:restriction>`, `<xs:pattern`, "", UnsupportedDatatypeFacetCode, qnameFacetSpecRef(profile.version), FailureUnsupported, ErrUnsupported},
			{"missing base", `base="t:Base"`, `base="t:Missing"`, `base="t:Missing"`, "", invalidSchemaCompositionCode, schemaComplexTypeExtensionSpecRef(profile.version), FailureInvalid, errSchemaComplexTypeBaseUnresolved},
			{"wrong base kind", `base="t:Base"`, `base="t:Alias"`, `base="t:Alias"`, `<xs:simpleType name="Alias"`, invalidSchemaCompositionCode, schemaComplexTypeExtensionSpecRef(profile.version), FailureInvalid, errSchemaComplexTypeBaseWrongKind},
			{"base cycle", `base="t:Base"`, `base="t:Derived"`, `base="t:Derived"`, "", invalidSchemaCompositionCode, schemaComplexTypeExtensionSpecRef(profile.version), FailureInvalid, errSchemaComplexTypeBaseCycle},
			{"base final", `<xs:complexType name="Base"/>`, `<xs:complexType name="Base" final="extension"/>`, `base="t:Base"`, `final="extension"`, invalidSchemaCompositionCode, schemaComplexTypeExtensionSpecRef(profile.version), FailureInvalid, errSchemaComplexTypeBaseUnsupported},
			{"nonempty base", `<xs:complexType name="Base"/>`, `<xs:complexType name="Base"><xs:sequence><xs:element name="x" type="xs:integer"/></xs:sequence></xs:complexType>`, `base="t:Base"`, `<xs:sequence><xs:element name="x"`, UnsupportedSchemaSyntaxCode, schemaComplexTypeExtensionSpecRef(profile.version), FailureUnsupported, errSchemaComplexTypeBaseNonEmpty},
			{"used base", `<xs:complexType name="Base"/>`, `<xs:complexType name="Base"><xs:attribute name="inherited" type="xs:boolean"/></xs:complexType>`, `base="t:Base"`, `<xs:complexType name="Base"`, UnsupportedSchemaSyntaxCode, schemaComplexTypeExtensionSpecRef(profile.version), FailureUnsupported, errSchemaComplexTypeBaseUnsupported},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := groupedQNameRoot(` minOccurs="1" maxOccurs="3"`, `<xs:attribute name="q" type="t:Alias"/>`, `<xs:simpleType name="Alias"><xs:restriction base="xs:QName"/></xs:simpleType>`)
				root = strings.Replace(root, test.old, test.replacement, 1)
				schema, err := parseIDUseSchema(t, root, nil, profile.policy)
				var related []Loc
				if test.related != "" {
					related = []Loc{complexContentTestLoc(t, root, test.related)}
				}
				if test.name == "bad group bounds" {
					related = append(related, complexContentTestLoc(t, root, `maxOccurs="3"`))
				}
				if test.name == "nonempty base" {
					related = []Loc{complexContentTestLoc(t, root, `<xs:complexType name="Base"`), complexContentTestLoc(t, root, test.related)}
				}
				if test.name == "type cycle" {
					related = []Loc{
						complexContentTestLoc(t, root, `<xs:attribute name="q"`),
						complexContentTestLoc(t, root, `base="t:Alias"`),
						complexContentTestLoc(t, root, `<xs:simpleType name="Alias"`),
					}
				}
				assertNCNameDiagnostic(t, schema, err, test.class, test.code, complexContentTestLoc(t, root, test.marker), related, test.spec, test.cause)
			})
		}
	}
}

func TestGroupedQNameInheritedIDBaseBoundary(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, lexical := range []string{"t:Alias", "xs:QName"} {
			t.Run(profile.name+"/"+lexical, func(t *testing.T) {
				root := groupedNamedBoundedInheritedSchema(boundedLocalFamilies()[0], false, false)
				root = strings.Replace(root, `base="xs:short"`, `base="xs:QName"`, 1)
				root = strings.Replace(root, `name="bounded" type="t:Alias"`, `name="q" type="`+lexical+`"`, 1)
				schema, err := parseIDUseSchema(t, root, nil, profile.policy)
				assertNCNameDiagnostic(t, schema, err, FailureUnsupported, UnsupportedSchemaSyntaxCode, complexContentTestLoc(t, root, `base="t:Annotated"`), []Loc{complexContentTestLoc(t, root, `<xs:complexType name="Annotated"`), complexContentTestLoc(t, root, `<xs:attribute name="q"`)}, schemaComplexTypeExtensionSpecRef(profile.version), errSchemaComplexTypeBaseUnsupported)
				missing := strings.Replace(root, `ref="t:Derivation"`, `ref="t:Missing"`, 1)
				schema, err = parseIDUseSchema(t, missing, nil, profile.policy)
				assertNCNameDiagnostic(t, schema, err, FailureInvalid, diagnosticSchemaModelGroupReferenceUnresolvedCode, complexContentTestLoc(t, missing, `ref="t:Missing"`), nil, schemaModelGroupReferenceSpecRef(profile.version), errSchemaModelGroupReferenceUnresolved)
				missing = strings.Replace(root, `base="t:Annotated"`, `base="t:Missing"`, 1)
				schema, err = parseIDUseSchema(t, missing, nil, profile.policy)
				assertNCNameDiagnostic(t, schema, err, FailureInvalid, invalidSchemaCompositionCode, complexContentTestLoc(t, missing, `base="t:Missing"`), nil, schemaComplexTypeExtensionSpecRef(profile.version), errSchemaComplexTypeBaseUnresolved)
				final := strings.Replace(root, `<xs:complexType name="Annotated">`, `<xs:complexType name="Annotated" final="extension">`, 1)
				schema, err = parseIDUseSchema(t, final, nil, profile.policy)
				assertNCNameDiagnostic(t, schema, err, FailureInvalid, invalidSchemaCompositionCode, complexContentTestLoc(t, final, `base="t:Annotated"`), []Loc{complexContentTestLoc(t, final, `final="extension"`)}, schemaComplexTypeExtensionSpecRef(profile.version), errSchemaComplexTypeBaseUnsupported)
				duplicate := strings.Replace(root, `name="q" type="`+lexical+`"`, `name="id" type="`+lexical+`"`, 1)
				schema, err = parseIDUseSchema(t, duplicate, nil, profile.policy)
				assertNCNameDiagnostic(t, schema, err, FailureInvalid, diagnosticSchemaAttributeUseDuplicateCode, complexContentTestLoc(t, duplicate, `<xs:attribute name="id" type="`+lexical+`"`), []Loc{allParticleTestTokenLoc(t, "root.xsd", duplicate, `<xs:attribute name="id"`, 2)}, schemaAttributeUseSpecRef(profile.version), errSchemaAttributeUseDuplicate)
			})
		}
	}
}

func TestGroupedQNameAnonymousOwnerExcluded(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, lexical := range []string{"xs:QName", "t:Alias"} {
			t.Run(profile.name+"/"+lexical, func(t *testing.T) {
				root := anonymousGroupedExtensionSchema("1.1", "", `<xs:attribute name="q" type="`+lexical+`"/>`)
				root = strings.Replace(root, `</xs:schema>`, `<xs:simpleType name="Alias"><xs:restriction base="xs:QName"/></xs:simpleType></xs:schema>`, 1)
				schema, err := parseIDUseSchema(t, root, nil, profile.policy)
				assertNCNameDiagnostic(t, schema, err, FailureUnsupported, UnsupportedSchemaSyntaxCode, complexContentTestLoc(t, root, `type="`+lexical+`"`), nil, schemaAttributeTypeSpecRef(profile.version), errSchemaAttributeUseUnsupported)
			})
		}
	}
}

func TestGroupedQNameDuplicateAndCycles(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		t.Run(profile.name+"/duplicate use", func(t *testing.T) {
			root := groupedQNameRoot("", `<xs:attribute name="q" type="xs:QName"/><xs:attribute name="q" type="xs:QName" use="required"/>`, "")
			schema, err := parseIDUseSchema(t, root, nil, profile.policy)
			assertNCNameDiagnostic(t, schema, err, FailureInvalid, diagnosticSchemaAttributeUseDuplicateCode, complexContentTestLoc(t, root, `<xs:attribute name="q" type="xs:QName" use="required"`), []Loc{complexContentTestLoc(t, root, `<xs:attribute name="q" type="xs:QName"/>`)}, schemaAttributeUseSpecRef(profile.version), errSchemaAttributeUseDuplicate)
		})
		t.Run(profile.name+"/group cycle", func(t *testing.T) {
			root := groupedQNameRoot(` minOccurs="0" maxOccurs="0"`, `<xs:attribute name="q" type="xs:QName"/>`, "")
			root = strings.Replace(root, `<xs:group name="Fields"><xs:sequence/></xs:group>`, `<xs:group name="Fields"><xs:choice><xs:group ref="t:Fields"/></xs:choice></xs:group>`, 1)
			schema, err := parseIDUseSchema(t, root, nil, profile.policy)
			assertNCNameDiagnostic(t, schema, err, FailureInvalid, diagnosticSchemaModelGroupReferenceCycleCode, complexContentTestLoc(t, root, `ref="t:Fields"/></xs:choice>`), []Loc{complexContentTestLoc(t, root, `<xs:group name="Fields"`)}, directGroupCycleSpecRef(profile.version), errSchemaModelGroupReferenceCycle)
		})
		t.Run(profile.name+"/type cycle", func(t *testing.T) {
			root := groupedQNameRoot("", `<xs:attribute name="q" type="t:Alias"/>`, `<xs:simpleType name="Alias"><xs:restriction base="t:Alias"/></xs:simpleType>`)
			schema, err := parseIDUseSchema(t, root, nil, profile.policy)
			assertNCNameDiagnostic(t, schema, err, FailureInvalid, diagnosticSchemaAttributeTypeCycleCode, complexContentTestLoc(t, root, `type="t:Alias"`), []Loc{complexContentTestLoc(t, root, `<xs:attribute name="q"`), complexContentTestLoc(t, root, `base="t:Alias"`), complexContentTestLoc(t, root, `<xs:simpleType name="Alias"`)}, schemaAttributeTypeSpecRef(profile.version), errSchemaSimpleTypeBaseCycle)
		})
		t.Run(profile.name+"/duplicate type", func(t *testing.T) {
			root := groupedQNameRoot("", `<xs:attribute name="q" type="t:Alias"/>`, `<xs:simpleType name="Alias"><xs:restriction base="xs:QName"/></xs:simpleType><xs:simpleType name="Alias" id="second"><xs:restriction base="xs:QName"/></xs:simpleType>`)
			schema, err := parseIDUseSchema(t, root, nil, profile.policy)
			assertNCNameDiagnostic(t, schema, err, FailureInvalid, diagnosticSchemaGlobalDuplicateCode, complexContentTestLoc(t, root, `<xs:simpleType name="Alias" id="second"`), []Loc{complexContentTestLoc(t, root, `<xs:simpleType name="Alias"><xs:restriction`)}, schemaGlobalDuplicateSpecRef(profile.version), errSchemaGlobalDeclarationDuplicate)
		})
		t.Run(profile.name+"/prohibited missing type", func(t *testing.T) {
			root := groupedQNameRoot(` minOccurs="0" maxOccurs="0"`, `<xs:attribute name="q" type="t:Missing" use="prohibited"/>`, "")
			schema, err := parseIDUseSchema(t, root, nil, profile.policy)
			assertNCNameDiagnostic(t, schema, err, FailureInvalid, diagnosticSchemaAttributeTypeUnresolvedCode, complexContentTestLoc(t, root, `type="t:Missing"`), nil, schemaAttributeTypeSpecRef(profile.version), errSchemaAttributeTypeUnresolved)
		})
		t.Run(profile.name+"/malformed type QName", func(t *testing.T) {
			root := groupedQNameRoot("", `<xs:attribute name="q" type="t:bad:QName"/>`, "")
			schema, err := parseIDUseSchema(t, root, nil, profile.policy)
			assertZeroSchema(t, schema)
			d := requireDiagnostic(t, err)
			if d.Class() != FailureInvalid || d.Code() != invalidSchemaConditionalCode || d.Loc() != complexContentTestLoc(t, root, `type="t:bad:QName"`) || d.SpecRef() != schemaAttributeUseSpecRef(profile.version) || len(d.Related()) != 0 {
				t.Fatalf("malformed QName = %v", err)
			}
		})
	}
}

func TestGroupedQNameInvisibleType(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		root := groupedQNameRoot("", `<xs:attribute name="q" type="o:Hidden"/>`, "")
		root = strings.Replace(root, `xmlns:t="urn:root"`, `xmlns:t="urn:root" xmlns:o="urn:other"`, 1)
		root = strings.Replace(root, `<xs:element name="root"`, `<xs:include schemaLocation="bridge.xsd"/><xs:element name="root"`, 1)
		fixtures := map[string]discoveryFixture{
			"bridge.xsd": {id: "bridge.xsd", contents: `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:root"><xs:import namespace="urn:other" schemaLocation="other.xsd"/></xs:schema>`},
			"other.xsd":  {id: "other.xsd", contents: `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:other"><xs:simpleType name="Hidden"><xs:restriction base="xs:QName"/></xs:simpleType></xs:schema>`},
		}
		schema, err := parseIDUseSchema(t, root, fixtures, profile.policy)
		assertNCNameDiagnostic(t, schema, err, FailureInvalid, diagnosticSchemaAttributeTypeUnresolvedCode, complexContentTestLoc(t, root, `type="o:Hidden"`), nil, schemaAttributeTypeSpecRef(profile.version), errSchemaAttributeTypeUnresolved)
	}
}

func TestGroupedQNameEditionLabelsAndOmission(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, label := range []string{"1.0", "1.1"} {
			t.Run(profile.name+"/"+label, func(t *testing.T) {
				root := groupedQNameRoot(` minOccurs="0" maxOccurs="0"`, `<xs:attribute name="q" type="xs:QName" use="prohibited"/>`, "")
				root = strings.Replace(root, `version="1.1"`, `version="`+label+`"`, 1)
				schema, err := parseIDUseSchema(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				owner := modelGroupReferenceTestComplexTypeNamed(t, schema, "urn:root", "Derived")
				if owner.Particle() != nil || len(owner.AttributeUses()) != 0 || schema.LanguagePolicy() != profile.policy {
					t.Fatalf("omitted facts = %v/%v/%s", owner.Particle(), owner.AttributeUses(), schema.LanguagePolicy())
				}
			})
		}
	}
}

func TestGroupedQNameChoiceGroup(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		root := groupedQNameRoot(` minOccurs="1" maxOccurs="2"`, `<xs:attribute name="q" type="xs:QName"/>`, "")
		root = strings.Replace(root, `<xs:group name="Fields"><xs:sequence/></xs:group>`, `<xs:group name="Fields"><xs:choice/></xs:group>`, 1)
		schema, err := parseIDUseSchema(t, root, nil, profile.policy)
		if err != nil {
			t.Fatal(err)
		}
		owner := modelGroupReferenceTestComplexTypeNamed(t, schema, "urn:root", "Derived")
		group, ok := owner.Particle().(ModelGroupReferenceParticle)
		targets := schema.FindKind(ComponentKindModelGroupDefinition, mustTestQName(t, "urn:root", "Fields"))
		if !ok || len(targets) != 1 || group.TargetID() != targets[0].ID() || group.Occurrences().String() != "1/2" || len(owner.AttributeUses()) != 1 || owner.AttributeUses()[0].Name() != mustTestQName(t, "urn:root", "q") {
			t.Fatalf("choice group/uses = %v/%v", group, owner.AttributeUses())
		}
	}
}

func TestGroupedQNameInvisibleGroupAndBase(t *testing.T) {
	bridge := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:bridge"><xs:import namespace="urn:foreign" schemaLocation="foreign.xsd"/></xs:schema>`
	foreign := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:foreign"><xs:group name="Fields"><xs:sequence/></xs:group><xs:complexType name="Base"/></xs:schema>`
	fixtures := map[string]discoveryFixture{"bridge.xsd": {id: "bridge.xsd", contents: bridge}, "foreign.xsd": {id: "foreign.xsd", contents: foreign}}
	for _, profile := range tokenPolicyProfiles() {
		for _, test := range []struct {
			name, base, group, marker, related, code, spec string
			cause                                          error
		}{
			{"group", "xs:anyType", "f:Fields", `ref="f:Fields"`, `<xs:group name="Fields"`, diagnosticSchemaModelGroupReferenceNamespaceCode, schemaModelGroupReferenceImportSpecRef(profile.version), errSchemaModelGroupReferenceNamespace},
			{"base", "f:Base", "r:Fields", `base="f:Base"`, `<xs:complexType name="Base"`, invalidSchemaCompositionCode, schemaComplexTypeExtensionSpecRef(profile.version), errSchemaComplexTypeBaseUnresolved},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:r="urn:root" xmlns:f="urn:foreign" targetNamespace="urn:root"><xs:import namespace="urn:bridge" schemaLocation="bridge.xsd"/><xs:group name="Fields"><xs:sequence/></xs:group><xs:complexType name="Derived"><xs:complexContent><xs:extension base="` + test.base + `"><xs:group ref="` + test.group + `"/><xs:attribute name="q" type="xs:QName"/></xs:extension></xs:complexContent></xs:complexType></xs:schema>`
				schema, err := parseIDUseSchema(t, root, fixtures, profile.policy)
				assertNCNameDiagnostic(t, schema, err, FailureInvalid, test.code, complexContentTestLoc(t, root, test.marker), []Loc{complexContentTestSourceLoc(t, "foreign.xsd", foreign, test.related)}, test.spec, test.cause)
			})
		}
	}
}
