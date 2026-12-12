package goxsd9

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func directGroupQNameTypes() string {
	return `<xs:simpleType name="Child"><xs:restriction base="r:Parent"/></xs:simpleType><xs:simpleType name="Parent"><xs:restriction base="xs:QName"/></xs:simpleType>`
}

//nolint:gocognit,funlen // One public view ties group bounds, ordered uses, and QName type provenance together.
func TestDirectGroupQNamePublicFacts(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, target := range []string{"choice", "sequence"} {
			for _, omitted := range []bool{false, true} {
				t.Run(profile.name+"/"+target+"/omitted="+map[bool]string{false: "false", true: "true"}[omitted], func(t *testing.T) {
					group := `<xs:group ref="r:Fields" minOccurs="2" maxOccurs="5"/>`
					if omitted {
						group = `<xs:group ref="r:Fields" minOccurs="0" maxOccurs="0"/>`
					}
					uses := `<xs:attribute name="before" type="xs:boolean"/><xs:attribute name="named" type="r:Child" use="required" form="unqualified"/><xs:attribute name="builtin" type="xs:QName"/><xs:attribute name="gone" type="r:Child" use="prohibited"/><xs:attribute name="after" type="xs:integer"/>`
					root := directGroupTokenRoot(target, group, uses, directGroupQNameTypes())
					root = strings.Replace(root, `attributeFormDefault="qualified"`, `attributeFormDefault="qualified" version="`+map[XSDVersion]string{XSDVersion10: "1.0", XSDVersion11: "1.1"}[profile.version]+`"`, 1)
					first, err := parseIDUseSchema(t, root, nil, profile.policy)
					if err != nil {
						t.Fatal(err)
					}
					second, err := parseIDUseSchema(t, root, nil, profile.policy)
					if err != nil || !reflect.DeepEqual(first.Components(), second.Components()) {
						t.Fatalf("unstable components: %v", err)
					}
					if first.LanguagePolicy() != profile.policy || len(first.Documents()) != 1 || first.Documents()[0].RootLoc() != elementReferenceTestAttributeLoc(t, root, `<xs:schema`) {
						t.Fatalf("policy/documents = %s/%v", first.LanguagePolicy(), first.Documents())
					}
					owner := modelGroupReferenceTestComplexTypeNamed(t, first, "urn:root", "Record")
					if owner.Loc() != elementReferenceTestAttributeLoc(t, root, `<xs:complexType name="Record"`) {
						t.Fatalf("owner Loc = %s", owner.Loc())
					}
					groups := first.FindKind(ComponentKindModelGroupDefinition, mustTestQName(t, "urn:root", "Fields"))
					if len(groups) != 1 || groups[0].Loc() != elementReferenceTestAttributeLoc(t, root, `<xs:group name="Fields"`) {
						t.Fatalf("group target = %v", groups)
					}
					if omitted {
						if owner.Particle() != nil {
							t.Fatalf("0/0 group = %T", owner.Particle())
						}
					}
					if !omitted {
						particle, ok := owner.Particle().(ModelGroupReferenceParticle)
						if !ok || particle.Ref() != mustTestQName(t, "urn:root", "Fields") || particle.TargetID() != groups[0].ID() || particle.Occurrences().String() != "2/5" || particle.Loc() != elementReferenceTestAttributeLoc(t, root, `<xs:group ref="r:Fields"`) || particle.RefLoc() != elementReferenceTestAttributeLoc(t, root, `ref="r:Fields"`) {
							t.Fatalf("group particle = %v", owner.Particle())
						}
						minimum := particle.Occurrences().Minimum()
						maximum, finite := particle.Occurrences().Maximum().Finite()
						if !finite {
							t.Fatal("finite group bound became unbounded")
						}
						minimum.value.SetInt64(9)
						maximum.value.SetInt64(9)
						if particle.Occurrences().String() != "2/5" || owner.Particle().Occurrences().String() != "2/5" {
							t.Fatal("caller mutated group bounds")
						}
					}
					ordered := owner.AttributeUses()
					if len(ordered) != 4 || ordered[0].Name().Local() != "before" || ordered[1].Name().Local() != "named" || ordered[2].Name().Local() != "builtin" || ordered[3].Name().Local() != "after" {
						t.Fatalf("use order/omission = %v", ordered)
					}
					named, ok := ordered[1].(LocalAttributeUse)
					if !ok || named.Name() != mustTestQName(t, "", "named") || named.Loc() != elementReferenceTestAttributeLoc(t, root, `<xs:attribute name="named"`) || named.NameLoc() != elementReferenceTestAttributeLoc(t, root, `name="named"`) || named.TypeLoc() != elementReferenceTestAttributeLoc(t, root, `type="r:Child"`) || named.Use() != AttributeUseRequired || named.UseLoc() != elementReferenceTestAttributeLoc(t, root, `use="required"`) || named.FormLoc() != elementReferenceTestAttributeLoc(t, root, `form="unqualified"`) || named.DeclaredType() != mustTestQName(t, "urn:root", "Child") {
						t.Fatalf("named use = %v", ordered[1])
					}
					ref, hasRef := named.TypeReference()
					id, hasID := named.TypeID()
					refID, hasRefID := ref.ComponentID()
					child := first.FindKind(ComponentKindSimpleTypeDefinition, mustTestQName(t, "urn:root", "Child"))
					if !hasRef || !hasID || !hasRefID || len(child) != 1 || !ref.IsNamed() || ref.Kind() != SimpleTypeReferenceNamed || ref.Variety() != SimpleTypeVarietyAtomicRestriction || ref.Name() != named.DeclaredType() || ref.QName() != named.DeclaredType() || ref.Loc() != named.TypeLoc() || ref.VarietyLoc() != elementReferenceTestAttributeLoc(t, root, `<xs:restriction base="r:Parent"`) || id != refID || id != child[0].ID() || child[0].Loc() != elementReferenceTestAttributeLoc(t, root, `<xs:simpleType name="Child"`) {
						t.Fatalf("named type = %v/%v", ref, id)
					}
					builtin, ok := ordered[2].(LocalAttributeUse)
					builtinRef, hasBuiltinRef := builtin.TypeReference()
					builtinID, hasBuiltinID := builtin.TypeID()
					if !ok || !hasBuiltinRef || !builtinRef.IsBuiltin() || builtinRef.Name() != mustTestQName(t, testXSDNamespace, "QName") || builtinRef.QName() != builtin.DeclaredType() || builtinRef.Loc() != builtin.TypeLoc() || builtin.TypeLoc() != elementReferenceTestAttributeLoc(t, root, `type="xs:QName"`) || hasBuiltinID || !builtinID.IsZero() {
						t.Fatalf("builtin type = %v/%v", builtin, builtinRef)
					}
					for _, candidate := range []SimpleTypeReference{ref, builtinRef} {
						_, white := candidate.StringWhiteSpaceFacet()
						if white || candidate.StringEnumerationFacets().HasEnumeration() {
							t.Fatalf("QName exposed string facets: %v", candidate)
						}
					}
					ordered[1] = nil
					components := first.Components()
					components[0] = Component{}
					if owner.AttributeUses()[1] == nil || first.Components()[0].Name().Local() != "Record" || !reflect.DeepEqual(first.Components(), second.Components()) {
						t.Fatal("caller mutated completed facts")
					}
					var walked []ComponentID
					if walkErr := first.Walk(func(c Component) error { walked = append(walked, c.ID()); return nil }); walkErr != nil {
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

//nolint:gocognit // Both consumers have separate located exits for each new type and target shape.
func TestDirectGroupQNameConsumersReject(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, target := range []string{"choice", "sequence"} {
			for _, kind := range []string{"builtin", "named"} {
				t.Run(profile.name+"/"+target+"/"+kind, func(t *testing.T) {
					lexical, extra := "xs:QName", ""
					if kind == "named" {
						lexical, extra = "r:Child", directGroupQNameTypes()
					}
					root := directGroupTokenRoot(target, `<xs:group ref="r:Fields"/>`, `<xs:attribute name="selected" type="`+lexical+`"/>`, extra)
					root = strings.Replace(root, `</xs:schema>`, `<xs:element name="root" type="r:Record"/></xs:schema>`, 1)
					schema, err := parseIDUseSchema(t, root, nil, profile.policy)
					if err != nil {
						t.Fatal(err)
					}
					useLoc := elementReferenceTestAttributeLoc(t, root, `<xs:attribute name="selected"`)
					ownerLoc := elementReferenceTestAttributeLoc(t, root, `<xs:complexType name="Record"`)
					rootLoc := elementReferenceTestAttributeLoc(t, root, `<xs:element name="root"`)
					instanceErr := ValidateInstance(schema, "instance.xml", io.NopCloser(strings.NewReader(`<r:root xmlns:r="urn:root"/>`)))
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
}

//nolint:gocognit // Each source graph must preserve written QNames and resolved identities.
func TestDirectGroupQNameGraphSources(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, target := range []string{"choice", "sequence"} {
			t.Run(profile.name+"/"+target, func(t *testing.T) {
				root, fixtures := namedLanguageAnyURIGraph("QName", "empty")
				root = strings.Replace(root, `<xs:complexType name="Record">`, `<xs:complexType name="Record"><xs:group ref="r:Fields" minOccurs="1" maxOccurs="3"/>`, 1)
				root = strings.Replace(root, `</xs:schema>`, `<xs:group name="Fields"><xs:`+target+`><xs:element ref="r:root"/></xs:`+target+`></xs:group></xs:schema>`, 1)
				schema, err := parseIDUseSchema(t, root, fixtures, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				owner := modelGroupReferenceTestComplexTypeNamed(t, schema, "urn:root", "Record")
				group, ok := owner.Particle().(ModelGroupReferenceParticle)
				groups := schema.FindKind(ComponentKindModelGroupDefinition, mustTestQName(t, "urn:root", "Fields"))
				if !ok || len(groups) != 1 || group.TargetID() != groups[0].ID() || group.Ref() != mustTestQName(t, "urn:root", "Fields") || group.RefLoc() != elementReferenceTestAttributeLoc(t, root, `ref="r:Fields"`) || group.Occurrences().String() != "1/3" {
					t.Fatalf("group facts = %v", owner.Particle())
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
				uses := owner.AttributeUses()
				if len(uses) != 6 || uses[5].Name().Local() != "after" {
					t.Fatalf("uses = %v", uses)
				}
				for index, want := range []struct{ lexical, namespace, local, source string }{
					{"r:Direct", "urn:root", "Direct", "root.xsd"},
					{"r:Child", "urn:root", "Child", "root.xsd"},
					{"r:Included", "urn:root", "Included", "included.xsd"},
					{"r:Adopted", "urn:root", "Adopted", "chameleon.xsd"},
					{"o:Imported", "urn:other", "Imported", "other.xsd"},
				} {
					use, ok := uses[index].(LocalAttributeUse)
					if !ok || use.TypeLoc() != elementReferenceTestAttributeLoc(t, root, `type="`+want.lexical+`"`) || use.DeclaredType() != mustTestQName(t, want.namespace, want.local) {
						t.Fatalf("use %d = %v", index, uses[index])
					}
					ref, hasRef := use.TypeReference()
					id, hasID := use.TypeID()
					if !hasRef || !hasID || !ref.IsNamed() || ref.QName() != use.DeclaredType() || ref.Loc() != use.TypeLoc() || id.Source() != SourceID(want.source) || ref.Variety() != SimpleTypeVarietyAtomicRestriction {
						t.Fatalf("type %d = %v/%v", index, ref, id)
					}
				}
				var walk []ComponentID
				if walkErr := schema.Walk(func(c Component) error { walk = append(walk, c.ID()); return nil }); walkErr != nil {
					t.Fatal(walkErr)
				}
				if !reflect.DeepEqual(walk, componentIDs(schema.Components())) {
					t.Fatalf("walk = %v", walk)
				}
			})
		}
	}
}

//nolint:gocognit // Group and use failures are checked before both omission paths.
func TestDirectGroupQNameGroupAndUseExits(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, target := range []string{"choice", "sequence"} {
			for _, test := range []struct {
				name, group, use, extra, marker, related, code, spec string
				cause                                                error
			}{
				{"missing group", `<xs:group ref="r:Missing" minOccurs="0" maxOccurs="0"/>`, `<xs:attribute name="a" type="xs:QName"/>`, "", `ref="r:Missing"`, "", diagnosticSchemaModelGroupReferenceUnresolvedCode, schemaModelGroupReferenceSpecRef(profile.version), errSchemaModelGroupReferenceUnresolved},
				{"wrong group kind", `<xs:group ref="r:value" minOccurs="0" maxOccurs="0"/>`, `<xs:attribute name="a" type="xs:QName"/>`, "", `ref="r:value"`, `<xs:element name="value"`, diagnosticSchemaModelGroupReferenceWrongKindCode, schemaModelGroupReferenceSpecRef(profile.version), errSchemaModelGroupReferenceWrongKind},
				{"bad group bounds", `<xs:group ref="r:Fields" minOccurs="2" maxOccurs="1"/>`, `<xs:attribute name="a" type="xs:QName"/>`, "", `<xs:group ref="r:Fields"`, `minOccurs="2"`, invalidSchemaCompositionCode, schemaParticleCorrectSpecRef(profile.version), errParticleOccurrenceMinimumExceedsMaximum},
				{"missing prohibited type", `<xs:group ref="r:Fields" minOccurs="0" maxOccurs="0"/>`, `<xs:attribute name="a" type="r:Missing" use="prohibited"/>`, "", `type="r:Missing"`, "", diagnosticSchemaAttributeTypeUnresolvedCode, schemaAttributeTypeSpecRef(profile.version), errSchemaAttributeTypeUnresolved},
				{"wrong prohibited type kind", `<xs:group ref="r:Fields" minOccurs="0" maxOccurs="0"/>`, `<xs:attribute name="a" type="r:Fields" use="prohibited"/>`, "", `type="r:Fields"`, `<xs:group name="Fields"`, diagnosticSchemaAttributeTypeWrongKindCode, schemaAttributeTypeSpecRef(profile.version), errSchemaAttributeTypeWrongKind},
				{"duplicate use", `<xs:group ref="r:Fields"/>`, `<xs:attribute name="a" type="xs:QName"/><xs:attribute name="a" type="xs:QName" use="required"/>`, "", `<xs:attribute name="a" type="xs:QName" use="required"`, `<xs:attribute name="a" type="xs:QName"/>`, diagnosticSchemaAttributeUseDuplicateCode, schemaAttributeUseSpecRef(profile.version), errSchemaAttributeUseDuplicate},
			} {
				t.Run(profile.name+"/"+target+"/"+test.name, func(t *testing.T) {
					root := directGroupTokenRoot(target, test.group, test.use, test.extra)
					failed, failure := parseIDUseSchema(t, root, nil, profile.policy)
					var related []Loc
					if test.related != "" {
						related = []Loc{elementReferenceTestAttributeLoc(t, root, test.related)}
					}
					if test.name == "bad group bounds" {
						related = append(related, elementReferenceTestAttributeLoc(t, root, `maxOccurs="1"`))
					}
					assertNCNameDiagnostic(t, failed, failure, FailureInvalid, test.code, elementReferenceTestAttributeLoc(t, root, test.marker), related, test.spec, test.cause)
				})
			}
		}
	}
}

func TestDirectGroupQNameGraphVisibilityAndCycle(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		t.Run(profile.name+"/cycle", func(t *testing.T) {
			root := languageUseRoot(`<xs:complexType name="Record"><xs:group ref="r:Fields"/><xs:attribute name="a" type="xs:QName"/></xs:complexType><xs:group name="Fields"><xs:choice><xs:group ref="r:Fields"/></xs:choice></xs:group>`)
			failed, failure := parseIDUseSchema(t, root, nil, profile.policy)
			assertNCNameDiagnostic(t, failed, failure, FailureInvalid, diagnosticSchemaModelGroupReferenceCycleCode, elementReferenceTestAttributeLoc(t, root, `ref="r:Fields"/></xs:choice>`), []Loc{elementReferenceTestAttributeLoc(t, root, `<xs:group name="Fields"`)}, directGroupCycleSpecRef(profile.version), errSchemaModelGroupReferenceCycle)
		})
		t.Run(profile.name+"/invisible", func(t *testing.T) {
			foreign := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:other"><xs:group name="Fields"><xs:choice/></xs:group></xs:schema>`
			bridge := `<xs:schema xmlns:xs="` + testXSDNamespace + `" targetNamespace="urn:root"><xs:import namespace="urn:other" schemaLocation="other.xsd"/></xs:schema>`
			root := languageUseRoot(`<xs:include schemaLocation="bridge.xsd"/><xs:complexType name="Record"><xs:group ref="o:Fields" minOccurs="0" maxOccurs="0"/><xs:attribute name="a" type="xs:QName"/></xs:complexType>`)
			root = strings.Replace(root, `xmlns:r="urn:root"`, `xmlns:r="urn:root" xmlns:o="urn:other"`, 1)
			fixtures := map[string]discoveryFixture{"bridge.xsd": {id: "bridge.xsd", contents: bridge}, "other.xsd": {id: "other.xsd", contents: foreign}}
			failed, failure := parseIDUseSchema(t, root, fixtures, profile.policy)
			assertNCNameDiagnostic(t, failed, failure, FailureInvalid, diagnosticSchemaModelGroupReferenceNamespaceCode, elementReferenceTestAttributeLoc(t, root, `ref="o:Fields"`), []Loc{complexContentTestSourceLoc(t, "other.xsd", foreign, `<xs:group name="Fields"`)}, schemaModelGroupReferenceImportSpecRef(profile.version), errSchemaModelGroupReferenceNamespace)
		})
		t.Run(profile.name+"/anonymous direct group", func(t *testing.T) {
			root := languageUseRoot(`<xs:element name="root"><xs:complexType><xs:group ref="r:Fields"/><xs:attribute name="a" type="xs:QName"/></xs:complexType></xs:element><xs:group name="Fields"><xs:choice/></xs:group>`)
			failed, failure := parseIDUseSchema(t, root, nil, profile.policy)
			assertNCNameDiagnostic(t, failed, failure, FailureUnsupported, UnsupportedSchemaSyntaxCode, elementReferenceTestAttributeLoc(t, root, `ref="r:Fields"`), nil, "xsd10-structures#schema-document", ErrUnsupported)
		})
	}
}

//nolint:gocognit // The group target and QName type share each graph's resolved source identity.
func TestDirectGroupQNameGroupTargetGraphs(t *testing.T) {
	for _, profile := range tokenPolicyProfiles() {
		for _, target := range []string{"choice", "sequence"} {
			for _, graph := range []struct{ name, directive, prefix, namespace, source string }{
				{"forward", "", "r", "urn:root", "root.xsd"},
				{"include", `<xs:include schemaLocation="part.xsd"/>`, "r", "urn:root", "part.xsd"},
				{"import", `<xs:import namespace="urn:other" schemaLocation="part.xsd"/>`, "o", "urn:other", "part.xsd"},
				{"chameleon", `<xs:include schemaLocation="part.xsd"/>`, "r", "urn:root", "part.xsd"},
			} {
				t.Run(profile.name+"/"+target+"/"+graph.name, func(t *testing.T) {
					definitions := `<xs:group name="Fields"><xs:` + target + `><xs:element ref="` + graph.prefix + `:value"/></xs:` + target + `></xs:group><xs:element name="value" type="xs:integer"/><xs:simpleType name="Alias"><xs:restriction base="xs:QName"/></xs:simpleType>`
					if graph.name == "chameleon" {
						definitions = strings.ReplaceAll(definitions, `r:value`, `value`)
					}
					root := languageUseRoot(graph.directive + `<xs:complexType name="Record"><xs:group ref="` + graph.prefix + `:Fields" minOccurs="1" maxOccurs="3"/><xs:attribute name="q" type="` + graph.prefix + `:Alias"/></xs:complexType>`)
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
					owner := modelGroupReferenceTestComplexTypeNamed(t, schema, "urn:root", "Record")
					group, ok := owner.Particle().(ModelGroupReferenceParticle)
					groupName := mustTestQName(t, graph.namespace, "Fields")
					groups := schema.FindKind(ComponentKindModelGroupDefinition, groupName)
					if !ok || len(groups) != 1 || group.Ref() != groupName || group.TargetID() != groups[0].ID() || group.TargetID().Source() != SourceID(graph.source) || group.Occurrences().String() != "1/3" || group.RefLoc() != elementReferenceTestAttributeLoc(t, root, `ref="`+graph.prefix+`:Fields"`) || groups[0].Loc() != complexContentTestSourceLoc(t, SourceID(graph.source), contents, `<xs:group name="Fields"`) {
						t.Fatalf("group = %v/%v", group, groups)
					}
					uses := owner.AttributeUses()
					if len(uses) != 1 {
						t.Fatalf("uses = %v", uses)
					}
					use, ok := uses[0].(LocalAttributeUse)
					ref, hasRef := use.TypeReference()
					id, hasID := use.TypeID()
					if !ok || !hasRef || !hasID || use.DeclaredType() != mustTestQName(t, graph.namespace, "Alias") || use.TypeLoc() != elementReferenceTestAttributeLoc(t, root, `type="`+graph.prefix+`:Alias"`) || ref.QName() != use.DeclaredType() || ref.Loc() != use.TypeLoc() || ref.VarietyLoc() != complexContentTestSourceLoc(t, SourceID(graph.source), contents, `<xs:restriction base="xs:QName"`) || id.Source() != SourceID(graph.source) {
						t.Fatalf("QName use = %v/%v/%v", use, ref, id)
					}
				})
			}
		}
	}
}
