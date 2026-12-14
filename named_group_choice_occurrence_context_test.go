package goxsd9

import "testing"

func namedGroupRepeatedLocalSchema(version, innerModel, middleModel, outerModel string) string {
	leaf := `<xs:element name="v" type="xs:integer"/><xs:element name="v" type="xs:integer" minOccurs="0"/>`
	return `<xs:schema xmlns:xs="` + testXSDNamespace + `" xmlns:g="urn:choice-local" targetNamespace="urn:choice-local" version="` + version + `" elementFormDefault="qualified">` +
		`<xs:group name="Inner">` + innerModel + leaf + namedGroupRepeatedLocalClose(innerModel) + `</xs:group>` + middleModel +
		`<xs:group name="Outer">` + outerModel + `</xs:group></xs:schema>`
}

func namedGroupRepeatedLocalClose(model string) string {
	if model == `<xs:choice><xs:sequence>` {
		return `</xs:sequence></xs:choice>`
	}
	return `</xs:sequence>`
}

func TestNamedGroupChoiceRepeatedLocalReferenceContext(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct {
			name, inner, middle, outer, marker string
		}{
			{"choice nested sequence reference max two", `<xs:choice><xs:sequence>`, "", `<xs:choice><xs:group ref="g:Inner" maxOccurs="2"/></xs:choice>`, `ref="g:Inner"`},
			{"direct sequence reference max two", `<xs:sequence>`, "", `<xs:choice><xs:group ref="g:Inner" maxOccurs="2"/></xs:choice>`, `ref="g:Inner"`},
			{"optional repeated reference", `<xs:choice><xs:sequence>`, "", `<xs:choice><xs:group ref="g:Inner" minOccurs="0" maxOccurs="2"/></xs:choice>`, `ref="g:Inner"`},
			{"mandatory repeated reference", `<xs:choice><xs:sequence>`, "", `<xs:choice><xs:group ref="g:Inner" minOccurs="2" maxOccurs="2"/></xs:choice>`, `ref="g:Inner"`},
			{"unbounded reference", `<xs:choice><xs:sequence>`, "", `<xs:choice><xs:group ref="g:Inner" maxOccurs="unbounded"/></xs:choice>`, `ref="g:Inner"`},
			{"indirect outer reference", `<xs:choice><xs:sequence>`, `<xs:group name="Middle"><xs:choice><xs:group ref="g:Inner"/></xs:choice></xs:group>`, `<xs:choice><xs:group ref="g:Middle" maxOccurs="2"/></xs:choice>`, `ref="g:Middle"`},
			{"indirect middle reference", `<xs:choice><xs:sequence>`, `<xs:group name="Middle"><xs:choice><xs:group ref="g:Inner" maxOccurs="2"/></xs:choice></xs:group>`, `<xs:choice><xs:group ref="g:Middle"/></xs:choice>`, `ref="g:Inner"`},
			{"nested compositor repeat", `<xs:choice><xs:sequence>`, "", `<xs:choice><xs:sequence maxOccurs="2"><xs:group ref="g:Inner"/></xs:sequence></xs:choice>`, `ref="g:Inner"`},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedGroupRepeatedLocalSchema(profile.version, test.inner, test.middle, test.outer)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				assertNamedGroupLocalFailure(t, schema, err, UnsupportedSchemaSyntaxCode, FailureUnsupported,
					namedGroupChoiceLoc(t, root, test.marker),
					[]Loc{namedGroupChoiceLoc(t, root, `<xs:element name="v" type="xs:integer"/>`)},
					schemaGroupNonAmbiguousSpecRef(profile.factVersion), ErrUnsupported)
			})
		}
	}
}

func TestNamedGroupChoiceRepeatedLocalReferenceControls(t *testing.T) {
	for _, profile := range nestedGroupChoiceProfiles {
		for _, test := range []struct {
			name, bounds string
			want         int
		}{
			{"default", "", 1},
			{"optional once", ` minOccurs="0" maxOccurs="1"`, 1},
			{"omitted", ` minOccurs="0" maxOccurs="0"`, 0},
		} {
			t.Run(profile.name+"/"+test.name, func(t *testing.T) {
				root := namedGroupRepeatedLocalSchema(profile.version, `<xs:choice><xs:sequence>`, "", `<xs:choice><xs:group ref="g:Inner"`+test.bounds+`/></xs:choice>`)
				schema, err := discoverTestSchemaWithPolicy(t, root, nil, profile.policy)
				if err != nil {
					t.Fatal(err)
				}
				choice := namedGroupChoiceLocal(t, schema, "Outer")
				if len(choice.Alternatives()) != test.want {
					t.Fatalf("outer alternatives = %d, want %d", len(choice.Alternatives()), test.want)
				}
				inner := namedGroupChoiceLocal(t, schema, "Inner")
				if len(inner.Alternatives()) != 1 {
					t.Fatalf("inner alternatives = %d", len(inner.Alternatives()))
				}
			})
		}
	}
}
