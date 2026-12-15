package goxsd9_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/goxdra/goxsd9"
)

type exampleParseResolver struct{}

func (exampleParseResolver) Resolve(
	ctx context.Context,
	namespaceURN, schemaLocation string,
) (goxsd9.ResolvedSource, error) {
	if schemaLocation != "child.xsd" || namespaceURN != "urn:child" {
		return goxsd9.ResolvedSource{}, fmt.Errorf("unexpected schema reference %q (%q)", namespaceURN, schemaLocation)
	}
	return goxsd9.NewResolvedSource(ctx, "child.xsd", io.NopCloser(strings.NewReader(
		`<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:child"><xs:element name="child"/></xs:schema>`,
	)))
}

func ExampleParseSchema() {
	root, err := goxsd9.NewResolvedSource(context.Background(), "root.xsd", io.NopCloser(strings.NewReader(
		`<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:root"><xs:import namespace="urn:child" schemaLocation="child.xsd"/><xs:element name="root"/></xs:schema>`,
	)))
	if err != nil {
		fmt.Println("NewResolvedSource:", err)
		return
	}
	schema, err := goxsd9.ParseSchema(root, exampleParseResolver{})
	if err != nil {
		fmt.Println("ParseSchema:", err)
		return
	}
	childName, err := goxsd9.NewQName("urn:child", "child")
	if err != nil {
		fmt.Println("NewQName:", err)
		return
	}
	found := schema.Find(childName)
	fmt.Println("child components:", len(found))
	if err := schema.Walk(func(component goxsd9.Component) error {
		fmt.Println(component.Document(), component.Name())
		return nil
	}); err != nil {
		fmt.Println("Walk:", err)
		return
	}
	// Output:
	// child components: 1
	// root.xsd {urn:root}root
	// child.xsd {urn:child}child
}

//nolint:gocognit // Keep all three public policy outcomes visible in one executable example.
func ExampleParseSchemaWithPolicy() {
	// The version label is user-authored; the policy selects whether this
	// optional precisionDecimal processor extension is available.
	const source = `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" version="1.0">
  <xs:element name="amount" type="xs:precisionDecimal"/>
</xs:schema>`
	for _, policy := range []goxsd9.LanguagePolicy{
		goxsd9.Compatibility, goxsd9.Strict10, goxsd9.Strict11,
	} {
		root, err := goxsd9.NewResolvedSource(context.Background(), "policy.xsd", io.NopCloser(strings.NewReader(source)))
		if err != nil {
			if _, printErr := fmt.Println("NewResolvedSource:", err); printErr != nil {
				return
			}
			return
		}
		schema, err := goxsd9.ParseSchemaWithPolicy(root, nil, policy)
		if policy == goxsd9.Strict10 {
			var diagnostic goxsd9.Diagnostic
			if !errors.As(err, &diagnostic) || !errors.Is(err, goxsd9.ErrUnsupported) ||
				diagnostic.Class() != goxsd9.FailureUnsupported || diagnostic.Code() != "XSD3030" ||
				diagnostic.Feature() != goxsd9.FeatureDatatypeFacets ||
				diagnostic.Loc().Source() != "policy.xsd" || diagnostic.Loc().Line() != 2 ||
				diagnostic.Loc().Column() != 29 || diagnostic.SpecRef() != "xsd11-datatypes#dt-primitive" ||
				!reflect.DeepEqual(schema, goxsd9.Schema{}) {
				if _, printErr := fmt.Println("Strict10:", err); printErr != nil {
					return
				}
				return
			}
			if _, printErr := fmt.Printf("Strict10: %s at %s; no schema\n", diagnostic.Code(), diagnostic.Loc()); printErr != nil {
				return
			}
			continue
		}
		if err != nil {
			if _, printErr := fmt.Println(policy+":", err); printErr != nil {
				return
			}
			return
		}
		if schema.LanguagePolicy() != policy || len(schema.Components()) != 1 {
			if _, printErr := fmt.Println(policy + ": unexpected schema"); printErr != nil {
				return
			}
			return
		}
		if _, printErr := fmt.Println(policy + ": 1 element"); printErr != nil {
			return
		}
	}
	// Output:
	// Compatibility: 1 element
	// Strict10: XSD3030 at policy.xsd:2:29; no schema
	// Strict11: 1 element
}
