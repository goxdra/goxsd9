package goxsd9

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	invalidSchemaTargetNamespaceCode                  = "XSD3009"
	invalidSchemaCompositionCode                      = "XSD3010"
	invalidSchemaDeclarationNameCode                  = "XSD3011"
	diagnosticSchemaSimpleTypeUnresolvedCode          = "XSD3014"
	diagnosticSchemaSimpleTypeWrongKindCode           = "XSD3015"
	diagnosticSchemaSimpleTypeAmbiguousCode           = "XSD3016"
	diagnosticSchemaSimpleTypeCycleCode               = "XSD3017"
	diagnosticSchemaSimpleTypeBaseCode                = "XSD3018"
	diagnosticSchemaElementTypeUnresolvedCode         = "XSD3019"
	diagnosticSchemaElementTypeWrongKindCode          = "XSD3020"
	diagnosticSchemaElementTypeAmbiguousCode          = "XSD3021"
	diagnosticSchemaElementTypeUnsupportedCode        = "XSD3022"
	diagnosticSchemaGlobalDuplicateCode               = "XSD3023"
	diagnosticSchemaElementDuplicateCode              = diagnosticSchemaGlobalDuplicateCode
	diagnosticSchemaElementReferenceUnresolvedCode    = "XSD3024"
	diagnosticSchemaElementReferenceWrongKindCode     = "XSD3025"
	diagnosticSchemaElementReferenceAmbiguousCode     = "XSD3026"
	diagnosticSchemaElementReferenceNamespaceCode     = "XSD3027"
	diagnosticSchemaElementReferenceDuplicateCode     = "XSD3028"
	diagnosticSchemaPrecisionDecimalVersionCode       = "XSD3030"
	diagnosticSchemaAllOccurrenceVersionCode          = diagnosticSchemaPrecisionDecimalVersionCode
	diagnosticSchemaNotationCode                      = "XSD3031"
	diagnosticSchemaAttributeTypeUnresolvedCode       = "XSD3032"
	diagnosticSchemaAttributeTypeWrongKindCode        = "XSD3033"
	diagnosticSchemaAttributeTypeAmbiguousCode        = "XSD3034"
	diagnosticSchemaAttributeTypeCycleCode            = "XSD3035"
	diagnosticSchemaAttributeValueConstraintCode      = "XSD3036"
	diagnosticSchemaSubstitutionUnresolvedCode        = "XSD3037"
	diagnosticSchemaSubstitutionWrongKindCode         = "XSD3038"
	diagnosticSchemaSubstitutionAmbiguousCode         = "XSD3039"
	diagnosticSchemaSubstitutionSelfCode              = "XSD3040"
	diagnosticSchemaSubstitutionImportCode            = "XSD3042"
	diagnosticSchemaSubstitutionTypeCode              = "XSD3043"
	diagnosticSchemaSubstitutionCycleCode             = "XSD3044"
	diagnosticSchemaBlockCode                         = "XSD3045"
	diagnosticSchemaElementReferenceBlockCode         = "XSD3046"
	diagnosticSchemaModelGroupReferenceUnresolvedCode = "XSD3047"
	diagnosticSchemaModelGroupReferenceWrongKindCode  = "XSD3048"
	diagnosticSchemaModelGroupReferenceAmbiguousCode  = "XSD3049"
	diagnosticSchemaModelGroupReferenceNamespaceCode  = "XSD3050"
	diagnosticSchemaBridgeInvariantCode               = "GOXSD9025"
	// Attribute-reference and simple-content diagnostics share the model-group
	// code family; their causes and locations preserve the distinctions.
	diagnosticSchemaAttributeReferenceUnresolvedCode = diagnosticSchemaBlockCode
	diagnosticSchemaAttributeReferenceWrongKindCode  = diagnosticSchemaElementReferenceBlockCode
	diagnosticSchemaAttributeReferenceAmbiguousCode  = diagnosticSchemaModelGroupReferenceUnresolvedCode
	diagnosticSchemaAttributeReferenceNamespaceCode  = diagnosticSchemaModelGroupReferenceWrongKindCode
	diagnosticSchemaSimpleContentBaseUnresolvedCode  = diagnosticSchemaModelGroupReferenceAmbiguousCode
	diagnosticSchemaSimpleContentBaseWrongKindCode   = diagnosticSchemaModelGroupReferenceNamespaceCode
	diagnosticSchemaSimpleContentBaseAmbiguousCode   = "XSD3051"
	diagnosticSchemaAttributeUseDuplicateCode        = "XSD3052"
	diagnosticSchemaAttributeUseIDDuplicateCode      = "XSD3061"
	diagnosticSchemaModelGroupReferenceCycleCode     = "XSD3062"
	diagnosticSchemaGroupElementConsistencyCode      = "XSD3063"
)

const (
	schemaSimpleTypeXSD10SpecRef                = "xsd10-structures#Simple_Type_Definitions"
	schemaSimpleTypeXSD11SpecRef                = "xsd11-structures#Simple_Type_Definition"
	schemaSimpleTypeRestrictionXSD10SpecRef     = "xsd10-structures#cos-st-restricts"
	schemaSimpleTypeRestrictionXSD11SpecRef     = "xsd11-structures#cos-st-restricts"
	schemaElementTypeXSD10SpecRef               = "xsd10-structures#Element_Declaration_details"
	schemaElementTypeXSD11SpecRef               = "xsd11-structures#Element_Declaration_details"
	schemaElementTargetNamespaceXSD11SpecRef    = "xsd11-structures#dcl.elt.local"
	schemaBooleanDatatypeXSD10SpecRef           = "xsd10-datatypes#boolean"
	schemaBooleanDatatypeXSD11SpecRef           = "xsd11-datatypes#boolean"
	schemaGlobalDuplicateXSD10SpecRef           = "xsd10-structures#c-nmd"
	schemaGlobalDuplicateXSD11SpecRef           = "xsd11-structures#c-nmd"
	schemaElementDuplicateXSD10SpecRef          = schemaGlobalDuplicateXSD10SpecRef
	schemaElementDuplicateXSD11SpecRef          = schemaGlobalDuplicateXSD11SpecRef
	schemaElementReferenceXSD10SpecRef          = "xsd10-structures#src-resolve"
	schemaElementReferenceXSD11SpecRef          = "xsd11-structures#src-resolve"
	schemaElementReferenceBlockXSD10SpecRef     = "xsd10-structures#src-element"
	schemaElementReferenceBlockXSD11SpecRef     = "xsd11-structures#anchor8458"
	schemaElementReferenceDuplicateXSD10SpecRef = "xsd10-structures#coss-particle"
	schemaElementReferenceDuplicateXSD11SpecRef = "xsd11-structures#coss-particle"
	schemaElementReferenceImportXSD10SpecRef    = "xsd10-structures#composition-importLicenseReferences"
	schemaElementReferenceImportXSD11SpecRef    = "xsd11-structures#composition-importLicenseReferences"
	schemaModelGroupReferenceXSD10SpecRef       = "xsd10-structures#src-model_group"
	schemaModelGroupReferenceXSD11SpecRef       = "xsd11-structures#sec-src-model_group"
	schemaModelGroupReferenceImportXSD10SpecRef = "xsd10-structures#src-import"
	schemaModelGroupReferenceImportXSD11SpecRef = "xsd11-structures#src-import"
	schemaAttributeTypeXSD10SpecRef             = "xsd10-structures#Attribute_Declaration_details"
	schemaAttributeTypeXSD11SpecRef             = "xsd11-structures#Attribute_Declaration_details"
	schemaAttributeValueConstraintXSD10SpecRef  = "xsd10-structures#a-value_constraint"
	schemaAttributeValueConstraintXSD11SpecRef  = "xsd11-structures#ad-value_constraint"
	schemaAttributeValueXSD10SpecRef            = "xsd10-structures#element-attribute"
	schemaAttributeValueXSD11SpecRef            = "xsd11-structures#vc_a"
	schemaNotationXSD10SpecRef                  = "xsd10-structures#Notation_Declaration_details"
	schemaNotationXSD11SpecRef                  = "xsd11-structures#Notation_Declaration_details"
	schemaSubstitutionAffiliationXSD10SpecRef   = "xsd10-structures#Element_Declaration_details"
	schemaSubstitutionAffiliationXSD11SpecRef   = "xsd11-structures#ed-substitution_group_affiliations"
	schemaSubstitutionQNameXSD10SpecRef         = "xsd10-structures#src-qname"
	schemaSubstitutionQNameXSD11SpecRef         = "xsd11-structures#src-resolve"
	schemaSubstitutionResolveXSD10SpecRef       = "xsd10-structures#src-resolve"
	schemaSubstitutionResolveXSD11SpecRef       = "xsd11-structures#src-resolve"
	schemaSubstitutionConstraintXSD10SpecRef    = "xsd10-structures#coss-element"
	schemaSubstitutionConstraintXSD11SpecRef    = "xsd11-structures#coss-element"
	schemaBlockComplexXSD10SpecRef              = "xsd10-structures#Complex_Type_Definition_details"
	schemaBlockComplexXSD11SpecRef              = "xsd11-structures#Complex_Type_Definition_details"
	schemaBlockDefaultXSD10SpecRef              = "xsd10-structures#element-schema"
	schemaBlockDefaultXSD11SpecRef              = "xsd11-structures#element-schema"
	schemaAnyAttributeXSD10SpecRef              = "xsd10-structures#element-anyAttribute"
	schemaAnyAttributeXSD11SpecRef              = "xsd11-structures#element-anyAttribute"
	schemaAnyParticleXSD10SpecRef               = "xsd10-structures#element-any"
	schemaAnyParticleXSD11SpecRef               = "xsd11-structures#element-any"
	schemaWildcardQNameDatatypeXSD11SpecRef     = "xsd11-datatypes#QName"
	schemaWildcardQNameNamespaceXSD11SpecRef    = "xsd11-structures#w-props-correct"
	schemaComplexTypeDerivationXSD10SpecRef     = "xsd10-structures#derivation-ok-restriction"
	schemaComplexTypeDerivationXSD11SpecRef     = "xsd11-structures#derivation-ok-restriction"
	schemaAttributeUseXSD10SpecRef              = "xsd10-structures#AU_details"
	schemaAttributeUseXSD11SpecRef              = "xsd11-structures#AU_details"
	schemaAttributeUseResolveXSD10SpecRef       = "xsd10-structures#coss-attruse"
	schemaAttributeUseResolveXSD11SpecRef       = "xsd11-structures#coss-attruse"
	schemaSimpleContentXSD10SpecRef             = "xsd10-structures#element-simpleContent..extension"
	schemaSimpleContentXSD11SpecRef             = "xsd11-structures#element-simpleContent..extension"
	schemaComplexContentExtensionXSD10SpecRef   = "xsd10-structures#element-complexContent..extension"
	schemaComplexContentExtensionXSD11SpecRef   = "xsd11-structures#element-complexContent..extension"
	schemaGroupParticleXSD10SpecRef             = "xsd10-structures#element-group"
	schemaGroupParticleXSD11SpecRef             = "xsd11-structures#element-group"
	schemaComplexTypeRepresentationXSD10SpecRef = "xsd10-structures#element-complexType"
	schemaComplexTypeRepresentationXSD11SpecRef = "xsd11-structures#element-complexType"
	schemaComplexTypeExtensionXSD10SpecRef      = "xsd10-structures#cos-ct-extends"
	schemaComplexTypeExtensionXSD11SpecRef      = "xsd11-structures#cos-ct-extends"
	schemaComplexParticleExtensionXSD10SpecRef  = "xsd10-structures#cos-particle-extend"
	schemaComplexParticleExtensionXSD11SpecRef  = "xsd11-structures#cos-particle-extend"
)

var (
	errSchemaSimpleTypeBaseUnresolved            = errors.New("simple type base is unresolved")
	errSchemaSimpleTypeBaseWrongKind             = errors.New("simple type base has the wrong kind")
	errSchemaSimpleTypeBaseAmbiguous             = errors.New("simple type base is ambiguous")
	errSchemaSimpleTypeBaseCycle                 = errors.New("simple type base is cyclic")
	errSchemaSimpleTypeInvalidDerivation         = errors.New("simple type derivation is invalid")
	errSchemaNMTOKENValueViolation               = errors.New("NMTOKEN value is invalid")
	errSchemaNCNameValueViolation                = errors.New("NCName value is invalid")
	errSchemaSimpleTypeRestrictionUnsupported    = errors.New("simple type restriction variety is not implemented")
	errSchemaElementTypeUnresolved               = errors.New("element type is unresolved")
	errSchemaElementTypeWrongKind                = errors.New("element type has the wrong kind")
	errSchemaElementTypeAmbiguous                = errors.New("element type is ambiguous")
	errSchemaElementReferenceUnresolved          = errors.New("element reference is unresolved")
	errSchemaElementReferenceWrongKind           = errors.New("element reference has the wrong target kind")
	errSchemaElementReferenceAmbiguous           = errors.New("element reference is ambiguous")
	errSchemaElementReferenceNamespace           = errors.New("element reference namespace is not imported")
	errSchemaElementReferenceDuplicate           = errors.New("element reference particle is duplicated")
	errSchemaGroupElementConsistency             = errors.New("named model-group element declarations are inconsistent")
	errSchemaAllMemberDuplicate                  = errors.New("all particle member has a duplicate expanded name")
	errSchemaAllMemberScalar                     = errors.New("all particle member has an unsupported scalar type")
	errSchemaUnsignedLong10FacetLexical          = errors.New("XSD 1.0 unsignedLong facet has a signed lexical value")
	errSchemaAllMemberInlineComplex              = errors.New("all particle member has an unsupported inline complex type")
	errSchemaElementReferenceBlock               = errors.New("element reference cannot specify block")
	errSchemaModelGroupReferenceUnresolved       = errors.New("model-group reference is unresolved")
	errSchemaModelGroupReferenceWrongKind        = errors.New("model-group reference has the wrong target kind")
	errSchemaModelGroupReferenceAmbiguous        = errors.New("model-group reference is ambiguous")
	errSchemaModelGroupReferenceNamespace        = errors.New("model-group reference namespace is not imported")
	errSchemaModelGroupReferenceCycle            = errors.New("model-group reference is cyclic")
	errSchemaAttributeTypeUnresolved             = errors.New("attribute type is unresolved")
	errSchemaAttributeTypeWrongKind              = errors.New("attribute type has the wrong kind")
	errSchemaAttributeTypeAmbiguous              = errors.New("attribute type is ambiguous")
	errSchemaAttributeTypeUnsupported            = errors.New("attribute type is unsupported")
	errSchemaAttributeInlineTypeConflict         = errors.New("global attribute combines type attribute with inline simple type")
	errSchemaAttributeInlineTypeDuplicate        = errors.New("global attribute has duplicate inline simple types")
	errSchemaAttributeInlineTypeMalformed        = errors.New("global attribute inline simple type is malformed")
	errSchemaAttributeUseUnsupported             = errors.New("attribute use is unsupported")
	errSchemaAttributeReferenceUnresolved        = errors.New("attribute reference is unresolved")
	errSchemaAttributeReferenceWrongKind         = errors.New("attribute reference has the wrong target kind")
	errSchemaAttributeReferenceAmbiguous         = errors.New("attribute reference is ambiguous")
	errSchemaAttributeReferenceNamespace         = errors.New("attribute reference namespace is not imported")
	errSchemaAttributeReferenceUnsupported       = errors.New("attribute reference target is unsupported")
	errSchemaAttributeUseDuplicate               = errors.New("attribute use is duplicated")
	errSchemaAttributeUseIDDuplicate             = errors.New("XSD 1.0 complex type has multiple ID attribute uses")
	errSchemaSimpleContentBaseUnresolved         = errors.New("simpleContent base is unresolved")
	errSchemaSimpleContentBaseWrongKind          = errors.New("simpleContent base has the wrong kind")
	errSchemaSimpleContentBaseAmbiguous          = errors.New("simpleContent base is ambiguous")
	errSchemaSimpleContentBaseUnsupported        = errors.New("simpleContent base is unsupported")
	errSchemaAttributeTargetNamespace            = errors.New("local attribute targetNamespace is not representable in the supported model")
	errSchemaAttributeValueConstraintInvalid     = errors.New("attribute value constraint is invalid")
	errSchemaAttributeValueConstraintConflict    = errors.New("attribute value constraints are mutually exclusive")
	errSchemaAttributeValueConstraintUnsupported = errors.New("attribute value constraint is unsupported")
	errSchemaGlobalDeclarationDuplicate          = errors.New("global declaration is duplicated")
	errSchemaElementDuplicate                    = errors.New("global element declaration is duplicated")
	errSchemaElementTargetNamespace              = errors.New("local element targetNamespace has no matching containing schema targetNamespace")
	errSchemaPrecisionDecimalVersion             = errors.New("precisionDecimal is unavailable in the selected XSD version policy")
	errSchemaNotationPublic                      = errors.New("notation public identifier is invalid")
	errSchemaNotationSystem                      = errors.New("notation system identifier is invalid")
	errSchemaSubstitutionQName                   = errors.New("substitution-group affiliation QName is invalid")
	errSchemaSubstitutionCardinality             = errors.New("substitutionGroup has invalid cardinality")
	errSchemaSubstitutionUnresolved              = errors.New("substitution-group head is unresolved")
	errSchemaSubstitutionWrongKind               = errors.New("substitution-group head has the wrong kind")
	errSchemaSubstitutionAmbiguous               = errors.New("substitution-group head is ambiguous")
	errSchemaSubstitutionSelf                    = errors.New("element affiliates with itself")
	errSchemaSubstitutionImport                  = errors.New("substitution-group head namespace is not directly imported")
	errSchemaSubstitutionTypeInvalid             = errors.New("substitution-group type derivation is invalid")
	errSchemaSubstitutionTypeUnsupported         = errors.New("substitution-group type derivation is not implemented")
	errSchemaSubstitutionCycle                   = errors.New("substitution-group affiliations form a cycle")
	errSchemaBlock                               = errors.New("schema block value is invalid")
	errSchemaEmptyComplexBlockUnsupported        = errors.New("nonempty block on an empty complex type is not implemented")
	errSchemaAnyAttributeUnsupported             = errors.New("anyAttribute wildcard is not implemented")
	errSchemaAnyParticleUnsupported              = errors.New("any wildcard particle is not implemented")
	errSchemaWildcardQNameNamespace              = errors.New("wildcard notQName contains a QName outside the namespace constraint")
	errSchemaComplexTypeBaseUnresolved           = errors.New("complex type base is unresolved")
	errSchemaComplexTypeBaseWrongKind            = errors.New("complex type base has the wrong kind")
	errSchemaComplexTypeBaseAmbiguous            = errors.New("complex type base is ambiguous")
	errSchemaComplexTypeBaseUnsupported          = errors.New("complex type named base is not implemented")
	errSchemaComplexTypeBaseRequired             = errors.New("complex type base is required")
	errSchemaComplexTypeBaseCycle                = errors.New("complex type bases form a cycle")
	errSchemaComplexTypeBaseNonEmpty             = errors.New("complex type base has nonempty content")
	errSchemaComplexTypeWildcardRestriction      = errors.New("complex type wildcard restriction violates its base")
	errLanguagePolicyMismatch                    = errors.New("recognized XSD 1.1 behavior is outside the selected XSD 1.0 policy")
)

const schemaInstanceNamespaceURI = "http://www.w3.org/2001/XMLSchema-instance"

type schemaTargetNamespace struct {
	value   string
	present bool
	loc     Loc
}

type schemaDocumentFacts struct {
	xpathDefaultNamespace         string
	targetNamespace               schemaTargetNamespace
	elementFormDefaultQualified   bool
	attributeFormDefaultQualified bool
	blockDefault                  schemaBlockPolicy
	simpleTypeFinalDefault        schemaSimpleTypeFinalPolicy
	chameleon                     bool
}

type schemaBlockSet uint8

const (
	schemaBlockExtension schemaBlockSet = 1 << iota
	schemaBlockRestriction
	schemaBlockSubstitution
	schemaBlockAll = schemaBlockExtension | schemaBlockRestriction | schemaBlockSubstitution
)

const (
	schemaBlockElementMask = schemaBlockAll
	schemaBlockComplexMask = schemaBlockExtension | schemaBlockRestriction
)

type schemaBlockPolicy struct {
	set     schemaBlockSet
	loc     Loc
	present bool
}

type schemaSimpleTypeFinalSet uint8

const (
	schemaSimpleTypeFinalExtension schemaSimpleTypeFinalSet = 1 << iota
	schemaSimpleTypeFinalRestriction
	schemaSimpleTypeFinalList
	schemaSimpleTypeFinalUnion
)

var schemaSimpleTypeFinalValueOrder = [...]struct {
	bit   schemaSimpleTypeFinalSet
	value string
}{
	{bit: schemaSimpleTypeFinalExtension, value: "extension"},
	{bit: schemaSimpleTypeFinalRestriction, value: "restriction"},
	{bit: schemaSimpleTypeFinalList, value: "list"},
	{bit: schemaSimpleTypeFinalUnion, value: "union"},
}

func (set schemaSimpleTypeFinalSet) values() []string {
	if set == 0 {
		return nil
	}
	values := make([]string, 0, len(schemaSimpleTypeFinalValueOrder))
	for _, item := range schemaSimpleTypeFinalValueOrder {
		if set&item.bit != 0 {
			values = append(values, item.value)
		}
	}
	return values
}

type schemaSimpleTypeFinalPolicy struct {
	set schemaSimpleTypeFinalSet
	loc Loc
}

type schemaComplexTypeFinalSet uint8

const (
	schemaComplexTypeFinalExtension schemaComplexTypeFinalSet = 1 << iota
	schemaComplexTypeFinalRestriction
)

var schemaComplexTypeFinalValueOrder = [...]struct {
	bit   schemaComplexTypeFinalSet
	value string
}{
	{bit: schemaComplexTypeFinalExtension, value: "extension"},
	{bit: schemaComplexTypeFinalRestriction, value: "restriction"},
}

func (set schemaComplexTypeFinalSet) values() []string {
	if set == 0 {
		return nil
	}
	values := make([]string, 0, len(schemaComplexTypeFinalValueOrder))
	for _, item := range schemaComplexTypeFinalValueOrder {
		if set&item.bit == 0 {
			continue
		}
		values = append(values, item.value)
	}
	return values
}

type schemaComplexTypeFinalPolicy struct {
	set schemaComplexTypeFinalSet
	loc Loc
}

func schemaSimpleTypeFinalPolicyFromAttribute(attribute syntaxAttribute, version XSDVersion) (schemaSimpleTypeFinalPolicy, error) {
	return schemaSimpleTypeFinalPolicyFromAttributeMode(attribute, version, false)
}

func schemaSimpleTypeFinalPolicyFromRootAttribute(attribute syntaxAttribute, version XSDVersion) (schemaSimpleTypeFinalPolicy, error) {
	return schemaSimpleTypeFinalPolicyFromAttributeMode(attribute, version, true)
}

//nolint:gocognit // Keep final lexical validation and canonicalization together.
func schemaSimpleTypeFinalPolicyFromAttributeMode(attribute syntaxAttribute, version XSDVersion, rootDefault bool) (schemaSimpleTypeFinalPolicy, error) {
	lexeme := collapseXMLWhitespace(attribute.value)
	if lexeme == "" {
		return schemaSimpleTypeFinalPolicy{}, nil
	}
	tokens := strings.Split(lexeme, " ")
	if len(tokens) == 1 && tokens[0] == "#all" {
		set := schemaSimpleTypeFinalRestriction | schemaSimpleTypeFinalList | schemaSimpleTypeFinalUnion
		if version == XSDVersion11 {
			set |= schemaSimpleTypeFinalExtension
		}
		return schemaSimpleTypeFinalPolicy{set: set, loc: attribute.loc}, nil
	}
	for _, token := range tokens {
		if token == "#all" {
			return schemaSimpleTypeFinalPolicy{}, newSchemaCompositionDiagnostic(attribute.loc, fmt.Sprintf("attribute %q cannot combine #all with other values", attribute.name.local))
		}
	}
	var set schemaSimpleTypeFinalSet
	for _, token := range tokens {
		var bit schemaSimpleTypeFinalSet
		switch token {
		case "extension":
			bit = schemaSimpleTypeFinalExtension
		case "restriction":
			bit = schemaSimpleTypeFinalRestriction
		case "list":
			bit = schemaSimpleTypeFinalList
		case "union":
			bit = schemaSimpleTypeFinalUnion
		default:
			return schemaSimpleTypeFinalPolicy{}, newSchemaCompositionDiagnostic(attribute.loc, fmt.Sprintf("attribute %q has an invalid final value %q", attribute.name.local, token))
		}
		if bit == schemaSimpleTypeFinalExtension && version == XSDVersion10 && !rootDefault {
			return schemaSimpleTypeFinalPolicy{}, newSchemaSimpleTypeFinalEditionMismatch(attribute, token)
		}
		if bit == schemaSimpleTypeFinalExtension && version == XSDVersion10 {
			continue
		}
		if set&bit != 0 {
			continue
		}
		set |= bit
	}
	if set == 0 {
		return schemaSimpleTypeFinalPolicy{}, nil
	}
	return schemaSimpleTypeFinalPolicy{set: set, loc: attribute.loc}, nil
}

func schemaComplexTypeFinalPolicyFromAttribute(attribute syntaxAttribute) (schemaComplexTypeFinalPolicy, error) {
	lexeme := collapseXMLWhitespace(attribute.value)
	if lexeme == "" {
		return schemaComplexTypeFinalPolicy{}, nil
	}
	tokens := strings.Split(lexeme, " ")
	if len(tokens) == 1 && tokens[0] == "#all" {
		return schemaComplexTypeFinalPolicy{
			set: schemaComplexTypeFinalExtension | schemaComplexTypeFinalRestriction,
			loc: attribute.loc,
		}, nil
	}
	for _, token := range tokens {
		if token == "#all" {
			return schemaComplexTypeFinalPolicy{}, newSchemaCompositionDiagnostic(attribute.loc, fmt.Sprintf("attribute %q cannot combine #all with other values", attribute.name.local))
		}
	}
	var set schemaComplexTypeFinalSet
	for _, token := range tokens {
		var bit schemaComplexTypeFinalSet
		switch token {
		case "extension":
			bit = schemaComplexTypeFinalExtension
		case "restriction":
			bit = schemaComplexTypeFinalRestriction
		default:
			return schemaComplexTypeFinalPolicy{}, newSchemaCompositionDiagnostic(attribute.loc, fmt.Sprintf("attribute %q has an invalid final value %q", attribute.name.local, token))
		}
		set |= bit
	}
	return schemaComplexTypeFinalPolicy{set: set, loc: attribute.loc}, nil
}

func schemaComplexTypeFinalPolicyFromCanonicalDefault(policy schemaSimpleTypeFinalPolicy) schemaComplexTypeFinalPolicy {
	set := schemaComplexTypeFinalSet(policy.set & (schemaSimpleTypeFinalExtension | schemaSimpleTypeFinalRestriction))
	if set == 0 {
		return schemaComplexTypeFinalPolicy{}
	}
	return schemaComplexTypeFinalPolicy{set: set, loc: policy.loc}
}

func schemaComplexTypeFinalPolicyFromElement(element *syntaxElement) (schemaComplexTypeFinalPolicy, bool, error) {
	finalAttributes := syntaxAttributesByLocal(element, "final")
	if len(finalAttributes) == 0 {
		return schemaComplexTypeFinalPolicy{}, false, nil
	}
	if len(finalAttributes) != 1 {
		return schemaComplexTypeFinalPolicy{}, true, newSchemaCompositionDiagnostic(
			finalAttributes[1].loc,
			`complexType attribute "final" must be unique`,
		)
	}
	policy, err := schemaComplexTypeFinalPolicyFromAttribute(finalAttributes[0])
	return policy, true, err
}

func schemaComplexTypeInputWithDeclarationFacts(
	input *schemaComplexTypeInput,
	abstract bool,
	hasExplicitFinal bool,
	final schemaComplexTypeFinalPolicy,
) *schemaComplexTypeInput {
	input.abstract = abstract
	input.hasExplicitFinal = hasExplicitFinal
	input.final = final
	return input
}

var schemaBlockValueOrder = [...]struct {
	bit   schemaBlockSet
	value string
}{
	{bit: schemaBlockExtension, value: "extension"},
	{bit: schemaBlockRestriction, value: "restriction"},
	{bit: schemaBlockSubstitution, value: "substitution"},
}

func (set schemaBlockSet) values() []string {
	if set == 0 {
		return nil
	}
	values := make([]string, 0, len(schemaBlockValueOrder))
	for _, item := range schemaBlockValueOrder {
		if set&item.bit == 0 {
			continue
		}
		values = append(values, item.value)
	}
	return values
}

func (policy schemaBlockPolicy) project(mask schemaBlockSet) schemaBlockPolicy {
	policy.set &= mask
	return policy
}

type schemaBlockPolicyScope uint8

const (
	schemaBlockDocumentDefault schemaBlockPolicyScope = iota + 1
	schemaBlockElement
	schemaBlockComplex
)

func schemaBlockSpecRef(version XSDVersion, scope schemaBlockPolicyScope) string {
	switch scope {
	case schemaBlockDocumentDefault:
		if version == XSDVersion10 {
			return schemaBlockDefaultXSD10SpecRef
		}
		if version == XSDVersion11 {
			return schemaBlockDefaultXSD11SpecRef
		}
	case schemaBlockElement:
		if version == XSDVersion10 {
			return schemaElementTypeXSD10SpecRef
		}
		if version == XSDVersion11 {
			return schemaElementTypeXSD11SpecRef
		}
	case schemaBlockComplex:
		if version == XSDVersion10 {
			return schemaBlockComplexXSD10SpecRef
		}
		if version == XSDVersion11 {
			return schemaBlockComplexXSD11SpecRef
		}
	}
	return ""
}

func newSchemaBlockDiagnostic(attribute syntaxAttribute, message string, version XSDVersion, scope schemaBlockPolicyScope, cause error) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    diagnosticSchemaBlockCode,
		loc:     attribute.loc,
		message: message,
		specRef: schemaBlockSpecRef(version, scope),
		cause:   cause,
	}
}

func schemaBlockValueDiagnostic(attribute syntaxAttribute, message string, version XSDVersion, scope schemaBlockPolicyScope) Diagnostic {
	return newSchemaBlockDiagnostic(
		attribute,
		message,
		version,
		scope,
		fmt.Errorf("%w: %s", errSchemaBlock, message),
	)
}

func schemaBlockPolicyFromAttribute(attribute syntaxAttribute, allowed schemaBlockSet, version XSDVersion, scope schemaBlockPolicyScope) (schemaBlockPolicy, error) {
	lexeme := collapseXMLWhitespace(attribute.value)
	if lexeme == "" {
		return schemaBlockPolicy{loc: attribute.loc, present: true}, nil
	}
	tokens := strings.Split(lexeme, " ")
	if len(tokens) != 1 {
		for _, token := range tokens {
			if token != "#all" {
				continue
			}
			return schemaBlockPolicy{}, schemaBlockValueDiagnostic(
				attribute,
				fmt.Sprintf("attribute %q cannot combine #all with other values", attribute.name.local),
				version,
				scope,
			)
		}
	}
	if len(tokens) == 1 && tokens[0] == "#all" {
		return schemaBlockPolicy{set: allowed, loc: attribute.loc, present: true}, nil
	}
	var set schemaBlockSet
	for _, token := range tokens {
		var bit schemaBlockSet
		switch token {
		case "extension":
			bit = schemaBlockExtension
		case "restriction":
			bit = schemaBlockRestriction
		case "substitution":
			bit = schemaBlockSubstitution
		default:
			return schemaBlockPolicy{}, schemaBlockValueDiagnostic(
				attribute,
				fmt.Sprintf("attribute %q has an invalid block value %q", attribute.name.local, token),
				version,
				scope,
			)
		}
		if allowed&bit == 0 {
			return schemaBlockPolicy{}, schemaBlockValueDiagnostic(
				attribute,
				fmt.Sprintf("attribute %q has an invalid block value %q", attribute.name.local, token),
				version,
				scope,
			)
		}
		set |= bit
	}
	return schemaBlockPolicy{set: set, loc: attribute.loc, present: true}, nil
}

func syntaxDocumentBlockDefaultPolicy(document *syntaxDocument, version XSDVersion) (schemaBlockPolicy, error) {
	if document == nil || document.root == nil {
		return schemaBlockPolicy{}, newSchemaBridgeInvariant(Loc{}, "schema document has no root while reading blockDefault")
	}
	attributes := syntaxAttributesByLocal(document.root, "blockDefault")
	if len(attributes) == 0 {
		return schemaBlockPolicy{}, nil
	}
	if len(attributes) != 1 {
		return schemaBlockPolicy{}, schemaBlockValueDiagnostic(
			attributes[1],
			"schema root attribute \"blockDefault\" must be unique",
			version,
			schemaBlockDocumentDefault,
		)
	}
	return schemaBlockPolicyFromAttribute(attributes[0], schemaBlockAll, version, schemaBlockDocumentDefault)
}

func schemaDeclarationBlockPolicy(element *syntaxElement, defaultPolicy schemaBlockPolicy, allowed schemaBlockSet, version XSDVersion, scope schemaBlockPolicyScope) (schemaBlockPolicy, error) {
	attributes := syntaxAttributesByLocal(element, "block")
	if len(attributes) > 1 {
		return schemaBlockPolicy{}, schemaBlockValueDiagnostic(
			attributes[1],
			element.name.local+" attribute \"block\" must be unique",
			version,
			scope,
		)
	}
	if len(attributes) == 1 {
		policy, err := schemaBlockPolicyFromAttribute(attributes[0], allowed, version, scope)
		return policy, err
	}
	return defaultPolicy.project(allowed), nil
}

// discoverSchema completes the internal pipeline used by ParseSchema.
func discoverSchema(root ResolvedSource, resolver Resolver) (Schema, error) {
	return discoverSchemaWithPolicy(root, resolver, Compatibility)
}

func discoverSchemaWithPolicy(root ResolvedSource, resolver Resolver, policy LanguagePolicy) (Schema, error) {
	discovery, err := discoverSyntaxWithPolicy(root, resolver, policy)
	if err != nil {
		return Schema{}, err
	}
	return newSchemaFromDiscoveryWithPolicy(discovery, policy)
}

func newSchemaFromDiscovery(discovery syntaxDiscoveryResult) (Schema, error) {
	return newSchemaFromDiscoveryWithPolicy(discovery, Compatibility)
}

func newSchemaFromDiscoveryWithPolicy(discovery syntaxDiscoveryResult, policy LanguagePolicy) (Schema, error) {
	declaredNamespaces, sourceIndices, err := schemaDiscoveryNamespacesWithPolicy(discovery.documents, policy)
	if err != nil {
		return Schema{}, err
	}

	namespaces, err := schemaEffectiveTargetNamespaces(discovery.edges, sourceIndices, declaredNamespaces)
	if err != nil {
		return Schema{}, err
	}
	err = validateSchemaComposition(discovery.edges, sourceIndices, declaredNamespaces, namespaces)
	if err != nil {
		return Schema{}, err
	}
	visibleSources, err := schemaDocumentVisibleSources(discovery.documents, discovery.edges, sourceIndices)
	if err != nil {
		return Schema{}, err
	}
	version, err := xsdVersionForLanguagePolicy(policy)
	if err != nil {
		return Schema{}, invalidLanguagePolicyDiagnostic(policy, err)
	}
	err = preflightSchemaNegativeWildcardQNameNamespaces(discovery.documents, declaredNamespaces, namespaces, version)
	if err != nil {
		return Schema{}, err
	}
	err = preflightSchemaAnyAttributeQNameNamespaces(discovery.documents, declaredNamespaces, namespaces)
	if err != nil {
		return Schema{}, err
	}
	for _, document := range discovery.documents {
		err = validateSyntaxDocumentStructureWithoutWildcardDeferral(document, policy)
		if err != nil {
			return Schema{}, err
		}
	}
	inputs, err := schemaDocumentInputs(discovery.documents, namespaces, visibleSources, version)
	if err != nil {
		return Schema{}, err
	}

	schema, err := newSchemaWithPolicyAndEdges(inputs, discovery.edges, policy)
	if err != nil {
		return Schema{}, err
	}
	return schema, nil
}

func preflightSchemaNegativeWildcardQNameNamespaces(documents []*syntaxDocument, declared, effective []schemaTargetNamespace, version XSDVersion) error {
	for index, document := range documents {
		facts := schemaDocumentFacts{
			targetNamespace: effective[index],
			chameleon:       !declared[index].present && effective[index].present,
		}
		if err := preflightSchemaNegativeWildcardQNameElement(document.root, nil, nil, facts, version); err != nil {
			return err
		}
	}
	return nil
}

//nolint:gocognit // Check both wildcard kinds before visiting active syntax children in lexical order.
func preflightSchemaNegativeWildcardQNameElement(element, parent, grandparent *syntaxElement, facts schemaDocumentFacts, version XSDVersion) error {
	if !isActiveSchemaSyntaxSubtree(element) {
		return nil
	}
	if isDeferredNegativeExplicitAnyQName(element, parent, grandparent) {
		input, err := schemaWildcardParticleInputFromElement(element, facts, version)
		if err != nil {
			return err
		}
		if _, err := schemaWildcardParticleQNameNamespace(input, facts.targetNamespace.value); err != nil {
			return err
		}
	}
	if isDeferredNegativeExplicitAnyAttributeQName(element, parent) {
		input, err := schemaAnyAttributeInputFromWildcard(element, facts)
		if err != nil {
			return err
		}
		if _, err := schemaAnyAttributeQNameNamespace(input, facts.targetNamespace.value); err != nil {
			return err
		}
	}
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok {
			continue
		}
		if err := preflightSchemaNegativeWildcardQNameElement(child, element, parent, facts, version); err != nil {
			return err
		}
	}
	return nil
}

func schemaDiscoveryNamespacesWithPolicy(documents []*syntaxDocument, policy LanguagePolicy) ([]schemaTargetNamespace, map[SourceID]int, error) {
	err := validateLanguagePolicy(policy)
	if err != nil {
		return nil, nil, invalidLanguagePolicyDiagnostic(policy, err)
	}
	namespaces := make([]schemaTargetNamespace, len(documents))
	sourceIndices := make(map[SourceID]int, len(documents))
	for index, document := range documents {
		if err := validateDiscoveredDocument(document, sourceIndices, policy); err != nil {
			return nil, nil, err
		}
		namespace, err := syntaxDocumentTargetNamespace(document)
		if err != nil {
			return nil, nil, err
		}
		sourceIndices[document.source] = index
		namespaces[index] = namespace
	}
	return namespaces, sourceIndices, nil
}

func preflightSchemaAnyAttributeQNameNamespaces(documents []*syntaxDocument, declared, effective []schemaTargetNamespace) error {
	var pending error
	for index, document := range documents {
		facts := schemaDocumentFacts{
			targetNamespace: effective[index],
			chameleon:       !declared[index].present && effective[index].present,
		}
		if err := preflightSchemaAnyAttributeQNameElement(document.root, nil, facts, &pending); err != nil {
			return err
		}
	}
	return pending
}

func preflightSchemaAnyAttributeQNameElement(element, parent *syntaxElement, facts schemaDocumentFacts, pending *error) error {
	if !isActiveSchemaSyntaxSubtree(element) {
		return nil
	}
	if isDeferredAnyAttributeQNameSyntax(element, parent) {
		input, err := schemaAnyAttributeInputFromWildcard(element, facts)
		if err != nil {
			return err
		}
		if _, err := schemaAnyAttributeQNameNamespace(input, facts.targetNamespace.value); err != nil {
			return err
		}
		if *pending == nil && parent != nil {
			*pending = newSchemaAnyAttributeUnsupported(element.loc, XSDVersion11)
		}
	}
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok {
			continue
		}
		if err := preflightSchemaAnyAttributeQNameElement(child, element, facts, pending); err != nil {
			return err
		}
	}
	return nil
}

func validateDiscoveredDocument(document *syntaxDocument, sourceIndices map[SourceID]int, policy LanguagePolicy) error {
	if document == nil || document.root == nil {
		return newDiagnostic(
			FailureInternal,
			diagnosticSyntaxDocumentNoRootCode,
			Loc{},
			"schema discovery result contains a document without a root",
			nil,
		)
	}
	if document.source == "" {
		return newDiagnostic(
			FailureInternal,
			diagnosticSchemaEmptySourceCode,
			document.root.loc,
			"schema discovery result contains an empty source identity",
			nil,
		)
	}
	if _, exists := sourceIndices[document.source]; exists {
		return newDiagnostic(
			FailureInternal,
			diagnosticSchemaRepeatedSourceCode,
			document.root.loc,
			fmt.Sprintf("schema discovery result repeats source %q", document.source),
			nil,
		)
	}
	return validateSyntaxDocumentStructureWithPolicy(document, policy)
}

func schemaDocumentInputs(documents []*syntaxDocument, namespaces []schemaTargetNamespace, visibleSources map[SourceID][]SourceID, version XSDVersion) ([]schemaDocumentInput, error) {
	inputs := make([]schemaDocumentInput, 0, len(documents))
	for index, document := range documents {
		input, err := schemaDocumentInputAt(document, index, namespaces, visibleSources, version)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, input)
	}
	return inputs, nil
}

func schemaDocumentInputAt(
	document *syntaxDocument,
	index int,
	namespaces []schemaTargetNamespace,
	visibleSources map[SourceID][]SourceID,
	version XSDVersion,
) (schemaDocumentInput, error) {
	if document == nil {
		return schemaDocumentInput{}, newSchemaBridgeInvariant(Loc{}, "schema document input has no root")
	}
	if document.root == nil {
		return schemaDocumentInput{}, newSchemaBridgeInvariant(Loc{}, "schema document input has no root")
	}
	if index >= len(namespaces) {
		return schemaDocumentInput{}, newSchemaBridgeInvariant(document.root.loc, "schema document input has no target namespace")
	}
	declaredNamespace, err := syntaxDocumentTargetNamespace(document)
	if err != nil {
		return schemaDocumentInput{}, err
	}
	elementFormDefaultQualified, err := syntaxDocumentElementFormDefault(document)
	if err != nil {
		return schemaDocumentInput{}, err
	}
	attributeFormDefaultQualified, err := syntaxDocumentAttributeFormDefault(document)
	if err != nil {
		return schemaDocumentInput{}, err
	}
	blockDefault, err := syntaxDocumentBlockDefaultPolicy(document, version)
	if err != nil {
		return schemaDocumentInput{}, err
	}
	simpleTypeFinalDefault, err := syntaxDocumentFinalDefaultPolicy(document, version)
	if err != nil {
		return schemaDocumentInput{}, err
	}
	finalDefault, err := syntaxDocumentCanonicalFinalDefaultPolicy(document)
	if err != nil {
		return schemaDocumentInput{}, err
	}
	facts := schemaDocumentFacts{
		xpathDefaultNamespace:         schemaRootXPathDefaultNamespace(document.root),
		targetNamespace:               namespaces[index],
		elementFormDefaultQualified:   elementFormDefaultQualified,
		attributeFormDefaultQualified: attributeFormDefaultQualified,
		blockDefault:                  blockDefault,
		simpleTypeFinalDefault:        simpleTypeFinalDefault,
		chameleon:                     !declaredNamespace.present && namespaces[index].present,
	}
	declarations, err := schemaDocumentDeclarationsWithFacts(document, facts, version)
	if err != nil {
		return schemaDocumentInput{}, err
	}
	input := schemaDocumentInput{
		source:          document.source,
		rootLoc:         document.root.loc,
		targetNamespace: namespaces[index].value,
		finalDefault:    finalDefault,
		declarations:    declarations,
	}
	if visibleSources == nil {
		return input, nil
	}
	visible, ok := visibleSources[document.source]
	if !ok {
		return schemaDocumentInput{}, newSchemaBridgeInvariant(document.root.loc, "schema document input has no visibility entry")
	}
	input.visibleSources = append([]SourceID(nil), visible...)
	return input, nil
}

func syntaxDocumentElementFormDefault(document *syntaxDocument) (bool, error) {
	if document == nil || document.root == nil {
		return false, newSchemaBridgeInvariant(Loc{}, "schema document has no root while reading elementFormDefault")
	}
	attributes := syntaxAttributesByLocal(document.root, "elementFormDefault")
	if len(attributes) == 0 {
		return false, nil
	}
	if len(attributes) != 1 {
		return false, newSchemaCompositionDiagnostic(attributes[1].loc, "attribute \"elementFormDefault\" must be unique")
	}
	if err := validateSchemaEnum(attributes[0], "qualified", "unqualified"); err != nil {
		return false, err
	}
	return collapseXMLWhitespace(attributes[0].value) == "qualified", nil
}

func syntaxDocumentAttributeFormDefault(document *syntaxDocument) (bool, error) {
	if document == nil || document.root == nil {
		return false, newSchemaBridgeInvariant(Loc{}, "schema document has no root while reading attributeFormDefault")
	}
	attributes := syntaxAttributesByLocal(document.root, "attributeFormDefault")
	if len(attributes) == 0 {
		return false, nil
	}
	if len(attributes) != 1 {
		return false, newSchemaCompositionDiagnostic(attributes[1].loc, "attribute \"attributeFormDefault\" must be unique")
	}
	if err := validateSchemaEnum(attributes[0], "qualified", "unqualified"); err != nil {
		return false, err
	}
	return collapseXMLWhitespace(attributes[0].value) == "qualified", nil
}

func syntaxDocumentFinalDefaultPolicy(document *syntaxDocument, version XSDVersion) (schemaSimpleTypeFinalPolicy, error) {
	if document == nil || document.root == nil {
		return schemaSimpleTypeFinalPolicy{}, newSchemaBridgeInvariant(Loc{}, "schema document has no root while reading finalDefault")
	}
	attributes := syntaxAttributesByLocal(document.root, "finalDefault")
	if len(attributes) == 0 {
		return schemaSimpleTypeFinalPolicy{}, nil
	}
	if len(attributes) != 1 {
		return schemaSimpleTypeFinalPolicy{}, newSchemaCompositionDiagnostic(attributes[1].loc, "schema root attribute \"finalDefault\" must be unique")
	}
	return schemaSimpleTypeFinalPolicyFromRootAttribute(attributes[0], version)
}

func syntaxDocumentCanonicalFinalDefaultPolicy(document *syntaxDocument) (schemaSimpleTypeFinalPolicy, error) {
	if document == nil || document.root == nil {
		return schemaSimpleTypeFinalPolicy{}, newSchemaBridgeInvariant(Loc{}, "schema document has no root while reading finalDefault")
	}
	attributes := syntaxAttributesByLocal(document.root, "finalDefault")
	if len(attributes) == 0 {
		return schemaSimpleTypeFinalPolicy{}, nil
	}
	if len(attributes) != 1 {
		return schemaSimpleTypeFinalPolicy{}, newSchemaCompositionDiagnostic(attributes[1].loc, "schema root attribute \"finalDefault\" must be unique")
	}
	// Keep the full four-token lexical policy here. Simple-type resolution uses
	// the selected edition's projection separately, while complex resolution
	// projects extension/restriction from this canonical document fact.
	return schemaSimpleTypeFinalPolicyFromAttributeMode(attributes[0], XSDVersion11, true)
}

func syntaxDocumentTargetNamespace(document *syntaxDocument) (schemaTargetNamespace, error) {
	attributes := syntaxAttributesByLocal(document.root, "targetNamespace")
	if len(attributes) == 0 {
		return schemaTargetNamespace{}, nil
	}
	if len(attributes) != 1 || attributes[0].name.namespace != "" {
		return schemaTargetNamespace{}, newDiagnostic(
			FailureInvalid,
			invalidSchemaTargetNamespaceCode,
			document.root.loc,
			"schema targetNamespace must be one unqualified non-empty attribute",
			nil,
		)
	}
	attribute := attributes[0]
	value := collapseXMLWhitespace(attribute.value)
	if value == "" {
		return schemaTargetNamespace{}, newDiagnostic(
			FailureInvalid,
			invalidSchemaTargetNamespaceCode,
			attribute.loc,
			"schema targetNamespace cannot be empty when present",
			nil,
		)
	}
	return schemaTargetNamespace{
		value:   value,
		present: true,
		loc:     attribute.loc,
	}, nil
}

func schemaEffectiveTargetNamespaces(
	edges []syntaxDocumentEdge,
	sourceIndices map[SourceID]int,
	declared []schemaTargetNamespace,
) ([]schemaTargetNamespace, error) {
	if len(declared) == 0 {
		return nil, nil
	}
	effective := append([]schemaTargetNamespace(nil), declared...)
	for changed := true; changed; {
		changed = false
		for _, edge := range edges {
			if edge.kind != syntaxReferenceInclude {
				continue
			}
			applied, err := schemaApplyChameleonInclude(edge, sourceIndices, declared, effective)
			if err != nil {
				return nil, err
			}
			changed = changed || applied
		}
	}
	return effective, nil
}

func schemaApplyChameleonInclude(
	edge syntaxDocumentEdge,
	sourceIndices map[SourceID]int,
	declared []schemaTargetNamespace,
	effective []schemaTargetNamespace,
) (bool, error) {
	sourceIndex, targetIndex, err := schemaCompositionEdgeIndices(edge, sourceIndices, len(declared))
	if err != nil {
		return false, err
	}
	if declared[targetIndex].present || !effective[sourceIndex].present {
		return false, nil
	}
	if effective[targetIndex].present {
		if effective[targetIndex].value != effective[sourceIndex].value {
			return false, newSchemaCompositionDiagnostic(
				edge.loc,
				fmt.Sprintf("chameleon include target namespace %q conflicts with including namespace %q", effective[targetIndex].value, effective[sourceIndex].value),
			)
		}
		return false, nil
	}
	effective[targetIndex] = schemaTargetNamespace{
		value:   effective[sourceIndex].value,
		present: true,
		loc:     effective[sourceIndex].loc,
	}
	return true, nil
}

func validateSchemaComposition(
	edges []syntaxDocumentEdge,
	sourceIndices map[SourceID]int,
	declared []schemaTargetNamespace,
	effective []schemaTargetNamespace,
) error {
	for _, edge := range edges {
		if err := validateSchemaCompositionEdge(edge, sourceIndices, declared, effective); err != nil {
			return err
		}
	}
	return nil
}

func validateSchemaCompositionEdge(
	edge syntaxDocumentEdge,
	sourceIndices map[SourceID]int,
	declared []schemaTargetNamespace,
	effective []schemaTargetNamespace,
) error {
	sourceIndex, targetIndex, err := schemaCompositionEdgeIndices(edge, sourceIndices, len(declared))
	if err != nil {
		return err
	}
	if len(effective) != len(declared) {
		return newSchemaBridgeInvariant(edge.loc, "schema composition namespace tables have different lengths")
	}
	parent := effective[sourceIndex]
	child := declared[targetIndex]
	switch edge.kind {
	case syntaxReferenceInclude:
		return validateSchemaInclude(edge, parent, child, effective[targetIndex])
	case syntaxReferenceImport:
		return validateSchemaImport(edge, parent, child)
	default:
		return newSchemaBridgeInvariant(edge.loc, "schema edge has an unknown reference kind")
	}
}

func schemaCompositionEdgeIndices(edge syntaxDocumentEdge, sourceIndices map[SourceID]int, namespaceCount int) (int, int, error) {
	sourceIndex, ok := sourceIndices[edge.source]
	if !ok {
		return 0, 0, newSchemaBridgeInvariant(edge.loc, fmt.Sprintf("schema edge source %q is unknown", edge.source))
	}
	targetIndex, ok := sourceIndices[edge.target]
	if !ok {
		return 0, 0, newSchemaBridgeInvariant(edge.loc, fmt.Sprintf("schema edge target %q is unknown", edge.target))
	}
	if sourceIndex < 0 || targetIndex < 0 || sourceIndex >= namespaceCount || targetIndex >= namespaceCount {
		return 0, 0, newSchemaBridgeInvariant(edge.loc, "schema edge points outside the namespace table")
	}
	return sourceIndex, targetIndex, nil
}

func validateSchemaInclude(
	edge syntaxDocumentEdge,
	parent schemaTargetNamespace,
	declaredChild schemaTargetNamespace,
	effectiveChild schemaTargetNamespace,
) error {
	if !parent.present && declaredChild.present {
		return newSchemaCompositionDiagnostic(edge.loc, "schema include adds a target namespace to a no-namespace document")
	}
	if declaredChild.present && parent.present && parent.value != declaredChild.value {
		return newSchemaCompositionDiagnostic(
			edge.loc,
			fmt.Sprintf("schema include target namespace %q does not match including namespace %q", declaredChild.value, parent.value),
		)
	}
	if parent.present && !effectiveChild.present {
		return newSchemaBridgeInvariant(edge.loc, "chameleon include has no effective target namespace")
	}
	if parent.present && effectiveChild.value != parent.value {
		return newSchemaCompositionDiagnostic(
			edge.loc,
			fmt.Sprintf("chameleon include target namespace %q does not match including namespace %q", effectiveChild.value, parent.value),
		)
	}
	return nil
}

func validateSchemaImport(
	edge syntaxDocumentEdge,
	parent schemaTargetNamespace,
	child schemaTargetNamespace,
) error {
	if edge.hasNamespace {
		if edge.namespaceURN == "" {
			return newSchemaCompositionDiagnostic(edge.loc, "schema import namespace cannot be empty when present")
		}
		if parent.present && edge.namespaceURN == parent.value {
			return newSchemaCompositionDiagnostic(edge.loc, "schema import namespace must differ from the importing target namespace")
		}
		if !child.present || child.value != edge.namespaceURN {
			return newSchemaCompositionDiagnostic(
				edge.loc,
				fmt.Sprintf("schema import namespace %q does not match imported target namespace", edge.namespaceURN),
			)
		}
		return nil
	}
	if !parent.present {
		return newSchemaCompositionDiagnostic(edge.loc, "schema import without a namespace requires an importing target namespace")
	}
	if child.present {
		return newSchemaCompositionDiagnostic(edge.loc, "schema import without a namespace requires a no-namespace document")
	}
	return nil
}

func schemaDocumentVisibleSources(
	documents []*syntaxDocument,
	edges []syntaxDocumentEdge,
	sourceIndices map[SourceID]int,
) (map[SourceID][]SourceID, error) {
	visible := make(map[SourceID][]SourceID, len(documents))
	if len(documents) == 0 {
		return visible, nil
	}
	parents, err := schemaVisibilityParents(documents, edges, sourceIndices)
	if err != nil {
		return nil, err
	}
	members := schemaVisibilityMembers(documents, parents)
	for index, document := range documents {
		available, err := schemaDocumentVisibleSourcesAt(index, members, parents, edges, sourceIndices)
		if err != nil {
			return nil, err
		}
		visible[document.source] = available
	}
	return visible, nil
}

func schemaVisibilityParents(
	documents []*syntaxDocument,
	edges []syntaxDocumentEdge,
	sourceIndices map[SourceID]int,
) ([]int, error) {
	parents := make([]int, len(documents))
	for index, document := range documents {
		if document == nil {
			return nil, newSchemaBridgeInvariant(Loc{}, "schema visibility contains a document without a root")
		}
		if document.root == nil {
			return nil, newSchemaBridgeInvariant(Loc{}, "schema visibility contains a document without a root")
		}
		parents[index] = index
	}
	for _, edge := range edges {
		if edge.kind != syntaxReferenceInclude {
			continue
		}
		sourceIndex, targetIndex, err := schemaCompositionEdgeIndices(edge, sourceIndices, len(documents))
		if err != nil {
			return nil, err
		}
		schemaVisibilityUnion(parents, sourceIndex, targetIndex)
	}
	return parents, nil
}

func schemaVisibilityMembers(documents []*syntaxDocument, parents []int) [][]SourceID {
	members := make([][]SourceID, len(documents))
	for index, document := range documents {
		root := schemaVisibilityFind(parents, index)
		members[root] = append(members[root], document.source)
	}
	return members
}

func schemaDocumentVisibleSourcesAt(
	index int,
	members [][]SourceID,
	parents []int,
	edges []syntaxDocumentEdge,
	sourceIndices map[SourceID]int,
) ([]SourceID, error) {
	root := schemaVisibilityFind(parents, index)
	available := append([]SourceID(nil), members[root]...)
	for _, edge := range edges {
		if edge.kind != syntaxReferenceImport {
			continue
		}
		sourceIndex, targetIndex, err := schemaCompositionEdgeIndices(edge, sourceIndices, len(parents))
		if err != nil {
			return nil, err
		}
		if sourceIndex != index {
			continue
		}
		targetRoot := schemaVisibilityFind(parents, targetIndex)
		for _, source := range members[targetRoot] {
			if sourceIDInList(available, source) {
				continue
			}
			available = append(available, source)
		}
	}
	return available, nil
}

func schemaVisibilityFind(parents []int, index int) int {
	for parents[index] != index {
		parents[index] = parents[parents[index]]
		index = parents[index]
	}
	return index
}

func schemaVisibilityUnion(parents []int, left, right int) {
	leftRoot := schemaVisibilityFind(parents, left)
	rightRoot := schemaVisibilityFind(parents, right)
	if leftRoot == rightRoot {
		return
	}
	if leftRoot < rightRoot {
		parents[rightRoot] = leftRoot
		return
	}
	parents[leftRoot] = rightRoot
}

func sourceIDInList(sources []SourceID, wanted SourceID) bool {
	for _, source := range sources {
		if source == wanted {
			return true
		}
	}
	return false
}

func schemaVisibleCandidates(
	candidates []int,
	referringSource SourceID,
	records []schemaComponentRecord,
	visibleSources map[SourceID][]SourceID,
	loc Loc,
) ([]int, error) {
	available, ok := visibleSources[referringSource]
	if !ok {
		return nil, newSchemaBridgeInvariant(
			loc,
			fmt.Sprintf("schema document %q has no visibility entry", referringSource),
		)
	}
	visible := make([]int, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate < 0 || candidate >= len(records) {
			return nil, newSchemaBridgeInvariant(loc, "schema type lookup has an invalid record index")
		}
		if !sourceIDInList(available, records[candidate].id.Source()) {
			continue
		}
		visible = append(visible, candidate)
	}
	return visible, nil
}

func schemaDocumentDeclarationsWithFacts(document *syntaxDocument, facts schemaDocumentFacts, version XSDVersion) ([]schemaComponentInput, error) {
	declarations := make([]schemaComponentInput, 0)
	for _, node := range document.root.children {
		declaration, present, err := schemaDocumentDeclarationWithFacts(node, facts, version)
		if err != nil {
			return nil, err
		}
		if !present {
			continue
		}
		declarations = append(declarations, declaration)
	}
	return declarations, nil
}

func schemaDocumentDeclaration(node syntaxNode, targetNamespace string, version XSDVersion) (schemaComponentInput, bool, error) {
	facts := schemaDocumentFacts{
		targetNamespace: schemaTargetNamespace{value: targetNamespace, present: targetNamespace != ""},
	}
	return schemaDocumentDeclarationWithFacts(node, facts, version)
}

func schemaDocumentDeclarationWithFacts(node syntaxNode, facts schemaDocumentFacts, version XSDVersion) (schemaComponentInput, bool, error) {
	element, kind, present, err := schemaDocumentDeclarationSyntax(node, version)
	if err != nil {
		return schemaComponentInput{}, false, err
	}
	if !present {
		return schemaComponentInput{}, false, nil
	}
	declaration, err := schemaDocumentDeclarationInput(element, kind, facts, version)
	if err != nil {
		return schemaComponentInput{}, false, err
	}
	return declaration, true, nil
}

func schemaDocumentDeclarationSyntax(node syntaxNode, version XSDVersion) (*syntaxElement, ComponentKind, bool, error) {
	textNode, ok := node.(syntaxText)
	if ok {
		if xmlWhitespace([]byte(textNode.data)) {
			return nil, "", false, nil
		}
		return nil, "", false, newDiagnostic(
			FailureInvalid,
			invalidSchemaCompositionCode,
			textNode.loc,
			"schema root contains non-whitespace character data",
			nil,
		)
	}
	element, ok := node.(*syntaxElement)
	if !ok {
		return nil, "", false, newSchemaBridgeInvariant(Loc{}, "schema root contains an unknown syntax node")
	}
	if element.name.namespace != xsdNamespaceURI {
		return nil, "", false, newSchemaSyntaxUnsupported(element.loc, "schema root contains an unsupported non-XSD construct")
	}
	kind, named := schemaDeclarationKind(element.name.local)
	if !named {
		ignored, err := schemaRootChildIgnored(element, version)
		if err != nil {
			return nil, "", false, err
		}
		if ignored {
			return nil, "", false, nil
		}
		return nil, "", false, newSchemaSyntaxUnsupported(
			element.loc,
			fmt.Sprintf("XSD schema child <%s> is not implemented", element.name.local),
		)
	}
	return element, kind, true, nil
}

func schemaDocumentDeclarationInput(element *syntaxElement, kind ComponentKind, facts schemaDocumentFacts, version XSDVersion) (schemaComponentInput, error) { //nolint:gocognit // Keep declaration-kind dispatch and phase-local input construction together.
	name, err := schemaDeclarationName(element, facts.targetNamespace.value)
	if err != nil {
		return schemaComponentInput{}, err
	}
	declaration := schemaComponentInput{
		kind: kind,
		name: name,
		loc:  element.loc,
	}
	if kind == ComponentKindElementDeclaration {
		elementType, elementErr := schemaElementTypeInput(element, facts, version)
		if elementErr != nil {
			return schemaComponentInput{}, elementErr
		}
		constraints, constraintErr := schemaIdentityConstraintInputs(element, facts, version)
		if constraintErr != nil {
			return schemaComponentInput{}, constraintErr
		}
		if len(constraints) > 0 && (elementType == nil || elementType.untyped) {
			return schemaComponentInput{}, newSchemaIdentityUnsupported(constraints[0].loc, "identity constraints on a global element without a supported declared type are not implemented", version)
		}
		if elementType != nil {
			elementType.identityConstraints = constraints
		}
		declaration.element = elementType
	}
	if kind == ComponentKindAttributeDeclaration {
		attributeType, attributeErr := schemaAttributeTypeInput(element, facts.simpleTypeFinalDefault, version)
		if attributeErr != nil {
			return schemaComponentInput{}, attributeErr
		}
		declaration.attribute = attributeType
	}
	if kind == ComponentKindNotationDeclaration {
		notation, notationErr := schemaNotationInputFromElement(element, version)
		if notationErr != nil {
			return schemaComponentInput{}, notationErr
		}
		declaration.notation = notation
	}
	if kind == ComponentKindComplexTypeDefinition {
		complexType, complexErr := schemaComplexTypeInputFromElementWithFacts(element, facts, version)
		if complexErr != nil {
			return schemaComponentInput{}, complexErr
		}
		declaration.complexType = complexType
	}
	if kind == ComponentKindModelGroupDefinition {
		modelGroup, groupErr := schemaModelGroupInputFromElementWithFacts(element, facts, version)
		if groupErr != nil {
			return schemaComponentInput{}, groupErr
		}
		declaration.modelGroup = modelGroup
	}
	if kind != ComponentKindSimpleTypeDefinition {
		return declaration, nil
	}
	simpleType, err := schemaSimpleTypeInputFromElementWithDefault(element, version, facts.simpleTypeFinalDefault)
	if err != nil {
		return schemaComponentInput{}, err
	}
	declaration.simpleType = simpleType
	return declaration, nil
}

//nolint:gocognit // Keep mutually exclusive global attribute type sources and value facts together.
func schemaAttributeTypeInput(element *syntaxElement, defaultFinal schemaSimpleTypeFinalPolicy, version XSDVersion) (*schemaAttributeInput, error) {
	if element == nil {
		return nil, newSchemaBridgeInvariant(Loc{}, "construct attribute type input from a nil element")
	}
	valueConstraint, err := schemaAttributeValueConstraintInputFromElement(element, version)
	if err != nil {
		return nil, err
	}
	attributes := syntaxAttributesByLocal(element, "type")
	inline := inlineSimpleTypeChild(element)
	if len(attributes) > 1 {
		return nil, newSchemaCompositionDiagnostic(attributes[1].loc, "attribute type attribute must be unique")
	}
	if len(attributes) == 1 && inline != nil {
		return nil, newSchemaAttributeTypeDiagnostic(invalidSchemaCompositionCode, inline.loc, "attribute cannot combine type attribute with an inline simpleType", []Loc{attributes[0].loc}, version, errSchemaAttributeInlineTypeConflict)
	}
	if len(attributes) == 0 {
		if inline == nil {
			if valueConstraint == nil {
				return nil, nil
			}
			return &schemaAttributeInput{valueConstraint: valueConstraint}, nil
		}
		if inlineErr := validateInlineSchemaTypeWithFacetBridge(inline, version, true); inlineErr != nil {
			return nil, decorateMalformedSchemaAttributeInlineType(inlineErr, version)
		}
		simpleType, simpleTypeErr := schemaSimpleTypeInputFromElementWithDefault(inline, version, defaultFinal)
		if simpleTypeErr != nil {
			return nil, decorateMalformedSchemaAttributeInlineType(simpleTypeErr, version)
		}
		inheritSchemaAttributeInlineFinal(simpleType, defaultFinal)
		inheritable, inheritableErr := schemaAttributeInheritableValue(element)
		if inheritableErr != nil {
			return nil, inheritableErr
		}
		return &schemaAttributeInput{
			typeLoc:          inline.loc,
			inlineSimpleType: simpleType,
			inheritable:      inheritable,
			valueConstraint:  valueConstraint,
		}, nil
	}
	inheritable, err := schemaAttributeInheritableValue(element)
	if err != nil {
		return nil, err
	}
	declaredType, err := expandSchemaQName(element, attributes[0])
	if err != nil {
		return nil, err
	}
	return &schemaAttributeInput{
		declaredType:    declaredType,
		typeLoc:         attributes[0].loc,
		inheritable:     inheritable,
		valueConstraint: valueConstraint,
	}, nil
}

func decorateMalformedSchemaAttributeInlineType(err error, version XSDVersion) error {
	var diagnostic Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Class() != FailureInvalid || diagnostic.SpecRef() != "" {
		return err
	}
	if diagnostic.Code() != invalidSchemaCompositionCode && diagnostic.Code() != invalidSchemaConditionalCode {
		return err
	}
	return newSchemaSimpleTypeDiagnostic(
		diagnostic.Code(),
		diagnostic.Loc(),
		diagnostic.Message(),
		diagnostic.Related(),
		version,
		errors.Join(errSchemaAttributeInlineTypeMalformed, err),
	)
}

func inheritSchemaAttributeInlineFinal(input *schemaSimpleTypeInput, defaultFinal schemaSimpleTypeFinalPolicy) {
	for _, reference := range schemaSimpleTypeReferences(input) {
		if reference.kind != schemaSimpleTypeAnonymousReferenceInput || reference.anonymous == nil {
			continue
		}
		reference.anonymous.final = defaultFinal
		inheritSchemaAttributeInlineFinal(reference.anonymous, defaultFinal)
	}
}

func schemaAttributeInheritableValue(element *syntaxElement) (bool, error) {
	attributes := syntaxAttributesByLocal(element, "inheritable")
	if len(attributes) > 1 {
		return false, newSchemaCompositionDiagnostic(attributes[1].loc, "attribute \"inheritable\" must be unique")
	}
	if len(attributes) == 0 {
		return false, nil
	}
	return schemaBooleanValue(attributes[0])
}

func schemaAttributeValueConstraintInputFromElement(element *syntaxElement, version XSDVersion) (*schemaAttributeValueConstraintInput, error) {
	if element == nil {
		return nil, newSchemaBridgeInvariant(Loc{}, "construct attribute value constraint input from a nil element")
	}
	defaults := syntaxAttributesByLocal(element, "default")
	fixed := syntaxAttributesByLocal(element, "fixed")
	if len(defaults) > 0 && len(fixed) > 0 {
		return nil, invalidSchemaAttributeValueConstraintConflict(fixed[0].loc, defaults[0].loc, element.name.local, version)
	}
	if len(defaults) == 1 {
		return &schemaAttributeValueConstraintInput{
			kind:    AttributeValueConstraintDefault,
			lexical: defaults[0].value,
			loc:     defaults[0].loc,
		}, nil
	}
	if len(fixed) == 1 {
		return &schemaAttributeValueConstraintInput{
			kind:    AttributeValueConstraintFixed,
			lexical: fixed[0].value,
			loc:     fixed[0].loc,
		}, nil
	}
	return nil, nil
}

func schemaElementTypeInput(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion) (*schemaElementInput, error) {
	abstract, abstractLoc, err := schemaElementBooleanAttribute(element, "abstract")
	if err != nil {
		return nil, err
	}
	nillable, nillableLoc, err := schemaElementBooleanAttribute(element, "nillable")
	if err != nil {
		return nil, err
	}
	substitutionGroup, err := schemaElementSubstitutionGroupInputs(element, version)
	if err != nil {
		return nil, err
	}
	block, err := schemaDeclarationBlockPolicy(
		element,
		facts.blockDefault,
		schemaBlockElementMask,
		version,
		schemaBlockElement,
	)
	if err != nil {
		return nil, err
	}
	attributes := syntaxAttributesByLocal(element, "type")
	inline := inlineSimpleTypeChild(element)
	inlineComplex := inlineComplexTypeChild(element)
	if len(attributes) > 1 {
		return nil, newSchemaCompositionDiagnostic(element.loc, "element type attribute must be unique")
	}
	if len(attributes) == 0 && inline == nil && inlineComplex == nil {
		return schemaElementTypeInputWithoutDeclaredType(
			element,
			version,
			abstract,
			abstractLoc,
			nillable,
			nillableLoc,
			substitutionGroup,
			block,
		)
	}
	if len(attributes) == 1 && inline != nil {
		return nil, newSchemaCompositionDiagnostic(inline.loc, "element cannot combine type attribute with an inline simpleType")
	}
	if inlineComplex != nil {
		return schemaElementTypeInputForInlineComplex(inlineComplex, facts, version, abstract, abstractLoc, nillable, nillableLoc, substitutionGroup, block)
	}
	if inline != nil {
		return schemaElementTypeInputForInline(inline, version, abstract, abstractLoc, nillable, nillableLoc, substitutionGroup, block)
	}
	declaredType, err := expandSchemaQName(element, attributes[0])
	if err != nil {
		return nil, err
	}
	return &schemaElementInput{
		declaredType:      declaredType,
		typeLoc:           attributes[0].loc,
		abstract:          abstract,
		abstractLoc:       abstractLoc,
		nillable:          nillable,
		nillableLoc:       nillableLoc,
		block:             block,
		substitutionGroup: substitutionGroup,
	}, nil
}

func schemaElementTypeInputForInlineComplex(
	inline *syntaxElement,
	facts schemaDocumentFacts,
	version XSDVersion,
	abstract bool,
	abstractLoc Loc,
	nillable bool,
	nillableLoc Loc,
	substitutionGroup []schemaElementSubstitutionGroupInput,
	block schemaBlockPolicy,
) (*schemaElementInput, error) {
	if len(substitutionGroup) > 0 {
		return nil, newSchemaSyntaxUnsupportedForVersion(
			substitutionGroup[0].loc,
			"substitutionGroup affiliations for inline global elements are not implemented",
			version,
		)
	}
	if err := validateGlobalElementInlineSchemaType(inline, version); err != nil {
		return nil, err
	}
	complexType, err := schemaComplexTypeInputFromElementWithFacts(inline, facts, version)
	if err != nil {
		return nil, err
	}
	return &schemaElementInput{
		typeLoc:           inline.loc,
		inlineComplexType: complexType,
		abstract:          abstract,
		abstractLoc:       abstractLoc,
		nillable:          nillable,
		nillableLoc:       nillableLoc,
		block:             block,
	}, nil
}

func inlineComplexTypeChild(element *syntaxElement) *syntaxElement {
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if ok && child.name.namespace == xsdNamespaceURI && child.name.local == "complexType" {
			return child
		}
	}
	return nil
}

func schemaElementTypeInputWithoutDeclaredType(
	element *syntaxElement,
	version XSDVersion,
	abstract bool,
	abstractLoc Loc,
	nillable bool,
	nillableLoc Loc,
	substitutionGroup []schemaElementSubstitutionGroupInput,
	block schemaBlockPolicy,
) (*schemaElementInput, error) {
	if noTypeErr := validateSchemaElementWithoutDeclaredType(element, version); noTypeErr != nil {
		return nil, noTypeErr
	}
	if block.set != 0 {
		loc := block.loc
		if loc.IsZero() {
			loc = element.loc
		}
		return nil, newSchemaSyntaxUnsupportedForVersion(
			loc,
			"block facts for global elements without a supported declared type are not implemented",
			version,
		)
	}
	if len(substitutionGroup) > 0 {
		return nil, newSchemaSyntaxUnsupportedForVersion(
			substitutionGroup[0].loc,
			"substitutionGroup affiliations for global elements without a declared type are not implemented",
			version,
		)
	}
	return &schemaElementInput{
		untyped: true, abstract: abstract, abstractLoc: abstractLoc,
		nillable: nillable, nillableLoc: nillableLoc, block: block,
	}, nil
}

func schemaElementTypeInputForInline(
	inline *syntaxElement,
	version XSDVersion,
	abstract bool,
	abstractLoc Loc,
	nillable bool,
	nillableLoc Loc,
	substitutionGroup []schemaElementSubstitutionGroupInput,
	block schemaBlockPolicy,
) (*schemaElementInput, error) {
	if len(substitutionGroup) > 0 {
		return nil, newSchemaSyntaxUnsupportedForVersion(
			substitutionGroup[0].loc,
			"substitutionGroup affiliations for inline global elements are not implemented",
			version,
		)
	}
	if inlineErr := validateInlineSchemaType(inline, version); inlineErr != nil {
		return nil, inlineErr
	}
	simpleType, simpleTypeErr := schemaSimpleTypeInputFromElement(inline, version)
	if simpleTypeErr != nil {
		return nil, simpleTypeErr
	}
	return &schemaElementInput{
		typeLoc:          inline.loc,
		inlineSimpleType: simpleType,
		abstract:         abstract,
		abstractLoc:      abstractLoc,
		nillable:         nillable,
		nillableLoc:      nillableLoc,
		block:            block,
	}, nil
}

func schemaElementSubstitutionGroupInputs(element *syntaxElement, version XSDVersion) ([]schemaElementSubstitutionGroupInput, error) {
	attributes := syntaxAttributesByLocal(element, "substitutionGroup")
	if len(attributes) == 0 {
		return nil, nil
	}
	if len(attributes) != 1 {
		return nil, newSchemaSubstitutionGroupCardinalityDiagnostic(
			element.loc,
			"substitutionGroup attribute must be unique",
			version,
			fmt.Errorf("%w: %d attributes", errSchemaSubstitutionCardinality, len(attributes)),
		)
	}
	attribute := attributes[0]
	items, err := schemaElementSubstitutionGroupTokens(attribute, version)
	if err != nil {
		return nil, err
	}
	inputs := make([]schemaElementSubstitutionGroupInput, 0, len(items))
	seen := make(map[QName]struct{}, len(items))
	for _, item := range items {
		name, err := expandSchemaSubstitutionGroupQName(element, attribute, item, version)
		if err != nil {
			return nil, err
		}
		if _, duplicate := seen[name]; duplicate {
			continue
		}
		seen[name] = struct{}{}
		inputs = append(inputs, schemaElementSubstitutionGroupInput{name: name, loc: attribute.loc})
	}
	return inputs, nil
}

func validateSchemaElementWithoutDeclaredType(element *syntaxElement, version XSDVersion) error {
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.namespace != xsdNamespaceURI || child.name.local != "simpleType" {
			continue
		}
		if inlineErr := validateInlineSchemaType(child, version); inlineErr != nil {
			return inlineErr
		}
		return newSchemaSyntaxUnsupportedForVersion(
			child.loc,
			"inline anonymous simple types in global elements are not implemented",
			version,
		)
	}
	return nil
}

func schemaElementBooleanAttribute(element *syntaxElement, local string) (bool, Loc, error) {
	attributes := syntaxAttributesByLocal(element, local)
	if len(attributes) == 0 {
		return false, Loc{}, nil
	}
	if len(attributes) != 1 {
		return false, element.loc, newSchemaCompositionDiagnostic(
			element.loc,
			fmt.Sprintf("element %s attribute %q must be unique", element.name.local, local),
		)
	}
	value, err := schemaBooleanValue(attributes[0])
	return value, attributes[0].loc, err
}

func schemaComplexTypeBooleanAttribute(element *syntaxElement, local string) (bool, error) {
	attributes := syntaxAttributesByLocal(element, local)
	if len(attributes) == 0 {
		return false, nil
	}
	if len(attributes) != 1 {
		return false, newSchemaCompositionDiagnostic(
			attributes[1].loc,
			fmt.Sprintf("complexType attribute %q must be unique", local),
		)
	}
	return schemaBooleanValue(attributes[0])
}

//nolint:gocognit,funlen // Keep complex-type body selection and effective fact propagation together.
func schemaComplexTypeInputFromElementWithFacts(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion) (*schemaComplexTypeInput, error) {
	block, err := schemaDeclarationBlockPolicy(
		element,
		facts.blockDefault,
		schemaBlockComplexMask,
		version,
		schemaBlockComplex,
	)
	if err != nil {
		return nil, err
	}
	final, hasExplicitFinal, err := schemaComplexTypeFinalPolicyFromElement(element)
	if err != nil {
		return nil, err
	}
	abstract, err := schemaComplexTypeBooleanAttribute(element, "abstract")
	if err != nil {
		return nil, err
	}
	complexContent := schemaComplexContentChild(element)
	if complexContent != nil {
		if schemaComplexContentExtensionChild(complexContent) != nil {
			input, inputErr := schemaComplexTypeExtensionInput(complexContent, facts, version, block, len(syntaxAttributesByLocal(element, "name")) == 0)
			if inputErr != nil {
				return nil, inputErr
			}
			return schemaComplexTypeInputWithDeclarationFacts(input, abstract, hasExplicitFinal, final), nil
		}
		input, inputErr := schemaComplexTypeRestrictionInput(complexContent, facts, block)
		if inputErr != nil {
			return nil, inputErr
		}
		return schemaComplexTypeInputWithDeclarationFacts(input, abstract, hasExplicitFinal, final), nil
	}
	attributeUses, err := schemaAttributeUseInputsFromChildren(element, facts, version, len(syntaxAttributesByLocal(element, "name")) == 0)
	if err != nil {
		return nil, err
	}
	anyAttribute, err := schemaDirectAnyAttributeInputFromElement(element, facts)
	if err != nil {
		return nil, err
	}
	simpleContent := schemaSimpleContentChild(element)
	if simpleContent != nil {
		input, inputErr := schemaSimpleContentInputFromElement(simpleContent, facts, version, block)
		if inputErr != nil {
			return nil, inputErr
		}
		return schemaComplexTypeInputWithDeclarationFacts(input, abstract, hasExplicitFinal, final), nil
	}
	model := schemaComplexTypeModel(element)
	if model == nil {
		input, inputErr := schemaComplexTypeInputWithoutModel(element, attributeUses, anyAttribute, block, version)
		if inputErr != nil {
			return nil, inputErr
		}
		return schemaComplexTypeInputWithDeclarationFacts(input, abstract, hasExplicitFinal, final), nil
	}

	occurrences, err := schemaParticleOccurrenceRange(model, version)
	if err != nil {
		return nil, err
	}
	if model.name.local == "group" {
		input, inputErr := schemaModelGroupReferenceComplexTypeInput(model, occurrences, attributeUses, facts, block, anyAttribute)
		if inputErr != nil {
			return nil, inputErr
		}
		return schemaComplexTypeInputWithDeclarationFacts(input, abstract, hasExplicitFinal, final), nil
	}
	if model.name.local == "choice" {
		input, inputErr := schemaChoiceComplexTypeInput(model, occurrences, attributeUses, facts, version, block, anyAttribute)
		if inputErr != nil {
			return nil, inputErr
		}
		return schemaComplexTypeInputWithDeclarationFacts(input, abstract, hasExplicitFinal, final), nil
	}
	if model.name.local == "all" {
		input, inputErr := schemaAllComplexTypeInput(model, occurrences, attributeUses, facts, version, block, anyAttribute)
		if inputErr != nil {
			return nil, inputErr
		}
		return schemaComplexTypeInputWithDeclarationFacts(input, abstract, hasExplicitFinal, final), nil
	}
	input, inputErr := schemaSequenceComplexTypeInput(model, occurrences, attributeUses, facts, version, block, anyAttribute)
	if inputErr != nil {
		return nil, inputErr
	}
	return schemaComplexTypeInputWithDeclarationFacts(input, abstract, hasExplicitFinal, final), nil
}

func schemaComplexTypeInputWithoutModel(
	element *syntaxElement,
	attributeUses []schemaAttributeUseInput,
	anyAttribute *schemaAnyAttributeInput,
	block schemaBlockPolicy,
	version XSDVersion,
) (*schemaComplexTypeInput, error) {
	if len(attributeUses) > 0 {
		return &schemaComplexTypeInput{
			body: &schemaComplexTypeAttributeOnlyBodyInput{
				attributeUses: attributeUses,
				anyAttribute:  anyAttribute,
			},
			prohibitedSubstitutions: block,
		}, nil
	}
	if anyAttribute != nil {
		return nil, newSchemaAnyAttributeUnsupported(anyAttribute.loc, version)
	}
	if block.set == 0 {
		return &schemaComplexTypeInput{
			body:                    &schemaComplexTypeEmptyBodyInput{},
			prohibitedSubstitutions: block,
		}, nil
	}
	loc := block.loc
	if loc.IsZero() {
		loc = element.loc
	}
	diagnostic := newSchemaSyntaxUnsupportedForVersion(
		loc,
		"block facts for global complex types without a supported particle model are not implemented",
		version,
	)
	diagnostic.cause = errSchemaEmptyComplexBlockUnsupported
	return nil, diagnostic
}

func schemaComplexTypeRestrictionInput(complexContent *syntaxElement, facts schemaDocumentFacts, block schemaBlockPolicy) (*schemaComplexTypeInput, error) {
	restriction := schemaComplexContentRestrictionChild(complexContent)
	if restriction == nil {
		return nil, newSchemaBridgeInvariant(complexContent.loc, "supported complexContent has no restriction child")
	}
	baseAttributes := syntaxAttributesByLocal(restriction, "base")
	if len(baseAttributes) != 1 {
		return nil, newSchemaBridgeInvariant(restriction.loc, "supported complexContent restriction has no unique base")
	}
	base, err := expandSchemaQName(restriction, baseAttributes[0])
	if err != nil {
		return nil, err
	}
	anyAttribute, err := schemaRestrictionAnyAttributeInputFromElement(restriction, facts)
	if err != nil {
		return nil, err
	}
	if anyAttribute == nil {
		return nil, newSchemaBridgeInvariant(restriction.loc, "supported complexContent restriction has no wildcard")
	}
	return &schemaComplexTypeInput{
		body: &schemaComplexTypeRestrictionBodyInput{
			complexContentLoc: complexContent.loc,
			restrictionLoc:    restriction.loc,
			base: schemaComplexTypeReferenceInput{
				kind: schemaComplexTypeQNameReferenceInput,
				name: base,
				loc:  baseAttributes[0].loc,
			},
			anyAttribute: anyAttribute,
		},
		prohibitedSubstitutions: block,
	}, nil
}

func schemaRestrictionAnyAttributeInputFromElement(restriction *syntaxElement, facts schemaDocumentFacts) (*schemaAnyAttributeInput, error) {
	wildcard, err := schemaAnyAttributeElementFromElement(restriction)
	if err != nil || wildcard == nil {
		return nil, err
	}
	if !isExplicitRestrictionAnyAttribute(wildcard) {
		if isNegativeRestrictionAnyAttribute(wildcard) {
			return schemaAnyAttributeInputFromWildcard(wildcard, facts)
		}
		return nil, newSchemaBridgeInvariant(wildcard.loc, "supported restriction wildcard lacks explicit namespace or process")
	}
	namespace := syntaxAttributesByLocal(wildcard, "namespace")[0]
	process := syntaxAttributesByLocal(wildcard, "processContents")[0]
	qname, err := schemaWildcardQNameConstraintFromElement(wildcard, facts)
	if err != nil {
		return nil, err
	}
	return &schemaAnyAttributeInput{
		loc:                 wildcard.loc,
		namespaceConstraint: schemaWildcardNamespaceConstraintFromLexical(collapseXMLWhitespace(namespace.value), namespace.loc, true),
		qnameConstraint:     qname,
		processContents:     collapseXMLWhitespace(process.value),
		processContentsLoc:  process.loc,
	}, nil
}

//nolint:gocognit,funlen // Keep direct extension particle and use conversion in source order.
func schemaComplexTypeExtensionInput(complexContent *syntaxElement, facts schemaDocumentFacts, version XSDVersion, block schemaBlockPolicy, anonymousOwner bool) (*schemaComplexTypeInput, error) {
	extension := schemaComplexContentExtensionChild(complexContent)
	if extension == nil {
		return nil, newSchemaBridgeInvariant(complexContent.loc, "supported complexContent has no extension child")
	}
	baseAttributes := syntaxAttributesByLocal(extension, "base")
	if len(baseAttributes) != 1 {
		return nil, newSchemaBridgeInvariant(extension.loc, "supported complexContent extension has no unique base")
	}
	base, err := expandSchemaQName(extension, baseAttributes[0])
	if err != nil {
		return nil, err
	}
	wildcard, err := schemaAnyAttributeElementFromElement(extension)
	if err != nil {
		return nil, err
	}
	var deferredNegativeWildcardLoc Loc
	if wildcard != nil {
		if !isDeferredNegativeExtensionAnyAttribute(wildcard) {
			return nil, newSchemaBridgeInvariant(wildcard.loc, "supported extension has an unexpected attribute wildcard")
		}
		deferredNegativeWildcardLoc = wildcard.loc
	}
	model := schemaComplexTypeModel(extension)
	var particle schemaComplexTypeParticleInput
	if model != nil {
		occurrences, occurrenceErr := schemaParticleOccurrenceRange(model, version)
		if occurrenceErr != nil {
			return nil, occurrenceErr
		}
		switch model.name.local {
		case "group":
			particle, err = schemaModelGroupReferenceParticleInputFromElementWithFacts(model, occurrences, facts)
			if err != nil {
				return nil, err
			}
		case "choice":
			choice := &schemaChoiceParticleInput{
				loc:          model.loc,
				occurrences:  occurrences,
				alternatives: make([]schemaParticleTermInput, 0),
			}
			for _, node := range model.children {
				child, ok := node.(*syntaxElement)
				if !ok || child.name.local == "annotation" {
					continue
				}
				alternative, particleErr := schemaParticleTermInputFromElementWithFacts(child, facts, version, !occurrences.mapsToParticle())
				if particleErr != nil {
					return nil, particleErr
				}
				choice.alternatives = append(choice.alternatives, alternative)
			}
			particle = choice
		case "sequence":
			sequence := &schemaSequenceParticleInput{
				loc:         model.loc,
				occurrences: occurrences,
				particles:   make([]schemaParticleTermInput, 0),
			}
			for _, node := range model.children {
				child, ok := node.(*syntaxElement)
				if !ok || child.name.local == "annotation" {
					continue
				}
				if child.name.local == "choice" {
					choice, choiceErr := schemaInlineExtensionNestedChoiceInput(child, facts, version)
					if choiceErr != nil {
						return nil, choiceErr
					}
					sequence.particles = append(sequence.particles, choice)
					continue
				}
				if child.name.local == "sequence" {
					nested, nestedErr := schemaInlineExtensionNestedSequenceInput(child, facts, version)
					if nestedErr != nil {
						return nil, nestedErr
					}
					sequence.particles = append(sequence.particles, nested)
					continue
				}
				input, particleErr := schemaParticleTermInputFromElementWithFacts(child, facts, version, !occurrences.mapsToParticle())
				if particleErr != nil {
					return nil, particleErr
				}
				sequence.particles = append(sequence.particles, input)
			}
			particle = sequence
		default:
			return nil, newSchemaBridgeInvariant(model.loc, "supported complexContent extension has an unknown particle")
		}
	}
	if model != nil && model.name.local == "group" {
		return schemaGroupedComplexTypeExtensionInput(complexContent, extension, model, particle, facts, version, block, base, baseAttributes[0].loc, deferredNegativeWildcardLoc, anonymousOwner)
	}
	attributeUses, err := schemaAttributeUseInputsFromChildren(extension, facts, version, false)
	if err != nil {
		return nil, err
	}
	if len(attributeUses) > 0 && (model == nil || model.name.local != "sequence") {
		return nil, newSchemaBridgeInvariant(extension.loc, "attribute-bearing extension has no direct sequence")
	}
	return &schemaComplexTypeInput{
		body: &schemaComplexTypeExtensionBodyInput{
			complexContentLoc:           complexContent.loc,
			extensionLoc:                extension.loc,
			deferredNegativeWildcardLoc: deferredNegativeWildcardLoc,
			base: schemaComplexTypeReferenceInput{
				kind: schemaComplexTypeQNameReferenceInput,
				name: base,
				loc:  baseAttributes[0].loc,
			},
			particle:      particle,
			attributeUses: attributeUses,
		},
		prohibitedSubstitutions: block,
	}, nil
}

func schemaInlineExtensionNestedChoiceInput(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion) (*schemaChoiceParticleInput, error) {
	occurrences, err := schemaParticleOccurrenceRange(element, version)
	if err != nil {
		return nil, err
	}
	choice := &schemaChoiceParticleInput{loc: element.loc, occurrences: occurrences}
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.local == "annotation" {
			continue
		}
		alternative, alternativeErr := schemaElementParticleInputFromElementWithFacts(child, facts, version, true, !occurrences.mapsToParticle())
		if alternativeErr != nil {
			return nil, alternativeErr
		}
		if alternative.reference == nil {
			return nil, newSchemaBridgeInvariant(child.loc, "admitted inline extension choice has a non-reference alternative")
		}
		choice.alternatives = append(choice.alternatives, alternative)
	}
	return choice, nil
}

func schemaInlineExtensionNestedSequenceInput(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion) (*schemaSequenceParticleInput, error) { //nolint:gocognit // Preserve the two authored refs in lexical order.
	occurrences, err := schemaParticleOccurrenceRange(element, version)
	if err != nil {
		return nil, err
	}
	sequence := &schemaSequenceParticleInput{loc: element.loc, occurrences: occurrences, particles: make([]schemaParticleTermInput, 0, 2)}
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.local == "annotation" {
			continue
		}
		if child.name.local == "group" {
			groupOccurrences, occurrenceErr := schemaParticleOccurrenceRange(child, version)
			if occurrenceErr != nil {
				return nil, occurrenceErr
			}
			group, groupErr := schemaModelGroupReferenceParticleInputFromElementWithFacts(child, groupOccurrences, facts)
			if groupErr != nil {
				return nil, groupErr
			}
			sequence.particles = append(sequence.particles, group)
			continue
		}
		if child.name.local != "element" {
			return nil, newSchemaBridgeInvariant(child.loc, "admitted inline extension nested sequence has an unexpected child")
		}
		reference, referenceErr := schemaElementParticleInputFromElementWithFacts(child, facts, version, true, !occurrences.mapsToParticle())
		if referenceErr != nil {
			return nil, referenceErr
		}
		if reference.reference == nil {
			return nil, newSchemaBridgeInvariant(child.loc, "admitted inline extension nested sequence has a non-reference element")
		}
		sequence.particles = append(sequence.particles, reference)
	}
	return sequence, nil
}

func schemaGroupedComplexTypeExtensionInput(
	complexContent, extension, model *syntaxElement,
	particle schemaComplexTypeParticleInput,
	facts schemaDocumentFacts,
	version XSDVersion,
	block schemaBlockPolicy,
	base QName,
	baseLoc Loc,
	deferredNegativeWildcardLoc Loc,
	anonymousOwner bool,
) (*schemaComplexTypeInput, error) {
	attributeUses, err := schemaAttributeUseInputsFromChildren(extension, facts, version, anonymousOwner)
	if err != nil {
		return nil, err
	}
	if len(attributeUses) == 0 {
		return &schemaComplexTypeInput{
			body: &schemaComplexTypeExtensionBodyInput{
				complexContentLoc:           complexContent.loc,
				extensionLoc:                extension.loc,
				deferredNegativeWildcardLoc: deferredNegativeWildcardLoc,
				base:                        schemaComplexTypeReferenceInput{kind: schemaComplexTypeQNameReferenceInput, name: base, loc: baseLoc},
				particle:                    particle,
			},
			prohibitedSubstitutions: block,
		}, nil
	}
	group, ok := particle.(*schemaModelGroupReferenceParticleInput)
	if !ok {
		return nil, newSchemaBridgeInvariant(model.loc, "grouped extension has no group reference input")
	}
	return &schemaComplexTypeInput{
		body: &schemaComplexTypeGroupedExtensionBodyInput{
			complexContentLoc:           complexContent.loc,
			extensionLoc:                extension.loc,
			deferredNegativeWildcardLoc: deferredNegativeWildcardLoc,
			base:                        schemaComplexTypeReferenceInput{kind: schemaComplexTypeQNameReferenceInput, name: base, loc: baseLoc},
			group:                       group,
			attributeUses:               attributeUses,
		},
		prohibitedSubstitutions: block,
	}, nil
}

func schemaComplexContentChild(element *syntaxElement) *syntaxElement {
	if element == nil {
		return nil
	}
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.namespace != xsdNamespaceURI || child.name.local != "complexContent" {
			continue
		}
		return child
	}
	return nil
}

func schemaSimpleContentChild(element *syntaxElement) *syntaxElement {
	if element == nil {
		return nil
	}
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.namespace != xsdNamespaceURI || child.name.local != "simpleContent" {
			continue
		}
		return child
	}
	return nil
}

func schemaSimpleContentInputFromElement(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion, block schemaBlockPolicy) (*schemaComplexTypeInput, error) {
	if element == nil {
		return nil, newSchemaBridgeInvariant(Loc{}, "construct simpleContent input from a nil element")
	}
	var extension *syntaxElement
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.namespace != xsdNamespaceURI || child.name.local != "extension" {
			continue
		}
		extension = child
		break
	}
	if extension == nil {
		return nil, newSchemaBridgeInvariant(element.loc, "simpleContent has no extension input")
	}
	baseAttributes := syntaxAttributesByLocal(extension, "base")
	if len(baseAttributes) != 1 {
		return nil, newSchemaBridgeInvariant(extension.loc, "simpleContent extension has an invalid base attribute")
	}
	base, err := expandSchemaQName(extension, baseAttributes[0])
	if err != nil {
		return nil, err
	}
	attributeUses, err := schemaAttributeUseInputsFromChildren(extension, facts, version, true)
	if err != nil {
		return nil, err
	}
	return &schemaComplexTypeInput{
		body: &schemaComplexTypeSimpleContentBodyInput{
			simpleContentLoc: element.loc,
			extensionLoc:     extension.loc,
			base: schemaSimpleTypeReferenceInput{
				kind: schemaSimpleTypeQNameReferenceInput,
				name: base,
				loc:  baseAttributes[0].loc,
			},
			attributeUses: attributeUses,
		},
		prohibitedSubstitutions: block,
	}, nil
}

func schemaAttributeUseInputsFromChildren(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion, deferFalseInheritable bool) ([]schemaAttributeUseInput, error) {
	if element == nil {
		return nil, newSchemaBridgeInvariant(Loc{}, "collect attribute uses from a nil element")
	}
	inputs := make([]schemaAttributeUseInput, 0)
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.namespace != xsdNamespaceURI || child.name.local != "attribute" {
			continue
		}
		input, err := schemaAttributeUseInputFromElement(child, facts, version, deferFalseInheritable)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, input)
	}
	return inputs, nil
}

func schemaAttributeUseInputFromElement(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion, deferFalseInheritable bool) (schemaAttributeUseInput, error) {
	if element == nil {
		return schemaAttributeUseInput{}, newSchemaBridgeInvariant(Loc{}, "construct attribute use input from a nil element")
	}
	use, useLoc, err := schemaAttributeUseKindFromElement(element)
	if err != nil {
		return schemaAttributeUseInput{}, err
	}
	input := schemaAttributeUseInput{loc: element.loc, use: use, useLoc: useLoc}
	reference, name, nameLoc, err := schemaAttributeUseReferenceOrName(element, facts, version)
	if err != nil {
		return schemaAttributeUseInput{}, err
	}
	if reference != nil {
		input.reference = reference
		return input, nil
	}
	input.name = name
	input.nameLoc = nameLoc
	if deferFalseInheritable {
		inheritable := syntaxAttributesByLocal(element, "inheritable")
		if len(inheritable) == 1 {
			value, valueErr := ParseStrictBooleanFor(version, inheritable[0].value, inheritable[0].loc)
			if valueErr != nil {
				return schemaAttributeUseInput{}, valueErr
			}
			if !value.value {
				input.deferredFalseInheritableLoc = inheritable[0].loc
			}
		}
	}
	formAttributes := syntaxAttributesByLocal(element, "form")
	if len(formAttributes) == 1 {
		input.formLoc = formAttributes[0].loc
	}
	return schemaAttributeUseTypeInput(element, input, version)
}

func schemaAttributeUseKindFromElement(element *syntaxElement) (AttributeUseKind, Loc, error) {
	useAttributes := syntaxAttributesByLocal(element, "use")
	if len(useAttributes) > 1 {
		return AttributeUseOptional, Loc{}, newSchemaBridgeInvariant(element.loc, "local attribute use attribute is not unique")
	}
	if len(useAttributes) == 1 {
		return AttributeUseKind(collapseXMLWhitespace(useAttributes[0].value)), useAttributes[0].loc, nil
	}
	return AttributeUseOptional, Loc{}, nil
}

func schemaAttributeUseReferenceOrName(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion) (*schemaAttributeReferenceInput, QName, Loc, error) {
	refAttributes := syntaxAttributesByLocal(element, "ref")
	nameAttributes := syntaxAttributesByLocal(element, "name")
	if len(refAttributes) == 1 {
		ref, err := expandSchemaAttributeReferenceQName(element, refAttributes[0], facts)
		if err != nil {
			return nil, QName{}, Loc{}, err
		}
		return &schemaAttributeReferenceInput{name: ref, loc: refAttributes[0].loc}, QName{}, Loc{}, nil
	}
	if len(refAttributes) > 1 || len(nameAttributes) != 1 {
		return nil, QName{}, Loc{}, newSchemaBridgeInvariant(element.loc, "local attribute input has an invalid name/ref attribute")
	}
	name, err := schemaLocalAttributeName(element, collapseXMLWhitespace(nameAttributes[0].value), facts, version)
	if err != nil {
		return nil, QName{}, Loc{}, err
	}
	return nil, name, nameAttributes[0].loc, nil
}

func schemaAttributeUseTypeInput(element *syntaxElement, input schemaAttributeUseInput, version XSDVersion) (schemaAttributeUseInput, error) {
	typeAttributes := syntaxAttributesByLocal(element, "type")
	inline := inlineSimpleTypeChild(element)
	if len(typeAttributes) > 1 {
		return schemaAttributeUseInput{}, newSchemaBridgeInvariant(element.loc, "local attribute type attribute is not unique")
	}
	if len(typeAttributes) == 1 && inline != nil {
		return schemaAttributeUseInput{}, newSchemaCompositionDiagnostic(inline.loc, "local attribute cannot combine type attribute with an inline simpleType")
	}
	if len(typeAttributes) == 1 {
		declaredType, typeErr := expandSchemaQName(element, typeAttributes[0])
		if typeErr != nil {
			return schemaAttributeUseInput{}, typeErr
		}
		input.declaredType = declaredType
		input.typeLoc = typeAttributes[0].loc
		return input, nil
	}
	if inline == nil {
		return input, nil
	}
	if inlineErr := validateInlineSchemaType(inline, version); inlineErr != nil && !deferLocalAttributeInlineTypePolicyMismatch(inlineErr, version) {
		return schemaAttributeUseInput{}, inlineErr
	}
	simpleType, err := schemaSimpleTypeInputFromElement(inline, version)
	if err != nil {
		return schemaAttributeUseInput{}, err
	}
	input.typeLoc = inline.loc
	input.inlineSimple = simpleType
	return input, nil
}

func schemaComplexContentRestrictionChild(element *syntaxElement) *syntaxElement {
	if element == nil {
		return nil
	}
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.namespace != xsdNamespaceURI || child.name.local != "restriction" {
			continue
		}
		return child
	}
	return nil
}

func schemaComplexContentExtensionChild(element *syntaxElement) *syntaxElement {
	if element == nil {
		return nil
	}
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.namespace != xsdNamespaceURI || child.name.local != "extension" {
			continue
		}
		return child
	}
	return nil
}

func schemaComplexTypeModel(element *syntaxElement) *syntaxElement {
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.local != "all" && child.name.local != "choice" && child.name.local != "sequence" && child.name.local != "group" {
			continue
		}
		return child
	}
	return nil
}

func schemaAllComplexTypeInput(model *syntaxElement, occurrences particleOccurrenceRange, attributeUses []schemaAttributeUseInput, facts schemaDocumentFacts, version XSDVersion, block schemaBlockPolicy, anyAttribute *schemaAnyAttributeInput) (*schemaComplexTypeInput, error) { //nolint:gocognit // Retain ordered element and excluded group terms.
	input := &schemaAllParticleInput{
		loc:         model.loc,
		occurrences: occurrences,
		members:     make([]schemaParticleTermInput, 0),
	}
	for _, node := range model.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.local == "annotation" {
			continue
		}
		if child.name.local == "group" {
			groupOccurrences, err := schemaParticleOccurrenceRange(child, version)
			if err != nil {
				return nil, err
			}
			group, err := schemaModelGroupReferenceParticleInputFromElementWithFacts(child, groupOccurrences, facts)
			if err != nil {
				return nil, err
			}
			input.members = append(input.members, group)
			continue
		}
		if child.name.local != "element" {
			return nil, newSchemaBridgeInvariant(child.loc, "unsupported all child reached component construction")
		}
		// The local particle bridge cannot retain an inline complex type or its base.
		if inlineComplex := inlineComplexTypeChild(child); inlineComplex != nil {
			diagnostic := newSchemaSyntaxUnsupportedForVersion(inlineComplex.loc, "all member inline complex types are not implemented", version)
			diagnostic.specRef = schemaAllLimitedSpecRef(version)
			diagnostic.cause = errSchemaAllMemberInlineComplex
			return nil, diagnostic
		}
		member, err := schemaElementParticleInputFromElementWithFacts(child, facts, version, true, !occurrences.mapsToParticle())
		if err != nil {
			return nil, err
		}
		input.members = append(input.members, member)
	}
	return &schemaComplexTypeInput{
		body: &schemaComplexTypeDirectBodyInput{
			particle:      input,
			attributeUses: attributeUses,
			anyAttribute:  anyAttribute,
		},
		prohibitedSubstitutions: block,
	}, nil
}

func schemaModelGroupModel(element *syntaxElement) *syntaxElement {
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.local != "all" && child.name.local != "choice" && child.name.local != "sequence" {
			continue
		}
		return child
	}
	return nil
}

func schemaModelGroupInputFromElementWithFacts(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion) (*schemaModelGroupInput, error) { //nolint:gocognit // Each group compositor has a distinct phase input.
	model := schemaModelGroupModel(element)
	if model == nil {
		return nil, newSchemaBridgeInvariant(element.loc, "model group definition has no model child")
	}
	if model.name.local == "all" {
		occurrences, err := schemaParticleOccurrenceRange(model, version)
		if err != nil {
			return nil, err
		}
		all := &schemaAllParticleInput{loc: model.loc, occurrences: occurrences, members: make([]schemaParticleTermInput, 0)}
		for _, node := range model.children {
			child, ok := node.(*syntaxElement)
			if !ok || child.name.local == "annotation" {
				continue
			}
			if child.name.local == "group" {
				occurrences, err := schemaParticleOccurrenceRange(child, version)
				if err != nil {
					return nil, err
				}
				group, err := schemaModelGroupReferenceParticleInputFromElementWithFacts(child, occurrences, facts)
				if err != nil {
					return nil, err
				}
				all.members = append(all.members, group)
				continue
			}
			if child.name.local != "element" || len(syntaxAttributesByLocal(child, "ref")) != 1 {
				return nil, newSchemaBridgeInvariant(child.loc, "unsupported named all child reached component construction")
			}
			member, err := schemaElementParticleInputFromElementWithFacts(child, facts, version, false, false)
			if err != nil {
				return nil, err
			}
			all.members = append(all.members, member)
		}
		return &schemaModelGroupInput{particle: all}, nil
	}
	if model.name.local == "sequence" {
		return schemaModelGroupSequenceInputFromElementWithFacts(model, facts, version)
	}
	if model.name.local != "choice" {
		return nil, newSchemaSyntaxUnsupportedForVersion(
			model.loc,
			fmt.Sprintf("named model-group %s particles are not implemented", model.name.local),
			version,
		)
	}
	choice, err := schemaNamedModelGroupChoiceInput(model, facts, version, false)
	if err != nil {
		return nil, err
	}
	return &schemaModelGroupInput{particle: choice}, nil
}

func schemaNamedModelGroupChoiceInput(model *syntaxElement, facts schemaDocumentFacts, version XSDVersion, allowLocal bool) (*schemaChoiceParticleInput, error) {
	occurrences, err := schemaParticleOccurrenceRange(model, version)
	if err != nil {
		return nil, err
	}
	choice := &schemaChoiceParticleInput{
		loc:          model.loc,
		occurrences:  occurrences,
		alternatives: make([]schemaParticleTermInput, 0),
	}
	for _, node := range model.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.local == "annotation" {
			continue
		}
		if child.name.local == "sequence" {
			sequence, sequenceErr := schemaNamedModelGroupSequenceTermInput(child, facts, version)
			if sequenceErr != nil {
				return nil, sequenceErr
			}
			choice.alternatives = append(choice.alternatives, sequence)
			continue
		}
		alternative, err := schemaNamedModelGroupTermInput(child, facts, version, "choice", allowLocal)
		if err != nil {
			return nil, err
		}
		choice.alternatives = append(choice.alternatives, alternative)
	}
	return choice, nil
}

func schemaNamedModelGroupSequenceTermInput(model *syntaxElement, facts schemaDocumentFacts, version XSDVersion) (*schemaSequenceParticleInput, error) {
	occurrences, err := schemaParticleOccurrenceRange(model, version)
	if err != nil {
		return nil, err
	}
	sequence := &schemaSequenceParticleInput{
		loc:         model.loc,
		occurrences: occurrences,
		particles:   make([]schemaParticleTermInput, 0),
	}
	for _, node := range model.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.local == "annotation" {
			continue
		}
		particle, err := schemaNamedModelGroupTermInput(child, facts, version, "sequence", false)
		if err != nil {
			return nil, err
		}
		sequence.particles = append(sequence.particles, particle)
	}
	return sequence, nil
}

func schemaNamedModelGroupTermInput(child *syntaxElement, facts schemaDocumentFacts, version XSDVersion, model string, allowLocal bool) (schemaParticleTermInput, error) {
	if child.name.local == "group" {
		occurrences, err := schemaParticleOccurrenceRange(child, version)
		if err != nil {
			return nil, err
		}
		return schemaModelGroupReferenceParticleInputFromElementWithFacts(child, occurrences, facts)
	}
	if child.name.local != "element" {
		return nil, newSchemaSyntaxUnsupportedForVersion(
			child.loc,
			fmt.Sprintf("named model-group %s child <%s> is not implemented", model, child.name.local),
			version,
		)
	}
	element, err := schemaElementParticleInputFromElementWithFacts(child, facts, version, allowLocal, false)
	if err != nil {
		return nil, err
	}
	if allowLocal && element.reference == nil {
		if err := adoptNamedModelGroupLocalType(child, &element, facts); err != nil {
			return nil, err
		}
	}
	if element.reference == nil && !allowLocal {
		return nil, newSchemaSyntaxUnsupportedForVersion(child.loc, "named model-group "+model+" requires global element references", version)
	}
	return element, nil
}

func adoptNamedModelGroupLocalType(element *syntaxElement, input *schemaElementParticleInput, facts schemaDocumentFacts) error {
	if !facts.chameleon || !facts.targetNamespace.present || input.typeInput == nil || input.typeInput.declaredType.IsZero() || input.typeInput.declaredType.Namespace() != "" {
		return nil
	}
	attributes := syntaxAttributesByLocal(element, "type")
	if len(attributes) != 1 {
		return newSchemaBridgeInvariant(element.loc, "named model-group local type has no written QName")
	}
	prefix, _, ok := splitConditionalQName(collapseXMLWhitespace(attributes[0].value))
	if !ok {
		return newSchemaBridgeInvariant(attributes[0].loc, "named model-group local type QName was not validated")
	}
	if prefix != "" {
		return nil
	}
	name, err := NewQName(facts.targetNamespace.value, input.typeInput.declaredType.Local())
	if err != nil {
		return newSchemaBridgeInvariant(attributes[0].loc, "construct chameleon named model-group local type QName")
	}
	input.typeInput.declaredType = name
	return nil
}

func schemaModelGroupSequenceInputFromElementWithFacts(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion) (*schemaModelGroupInput, error) {
	occurrences, err := schemaParticleOccurrenceRange(element, version)
	if err != nil {
		return nil, err
	}
	sequence := &schemaSequenceParticleInput{
		loc:         element.loc,
		occurrences: occurrences,
		particles:   make([]schemaParticleTermInput, 0),
	}
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.local == "annotation" {
			continue
		}
		if child.name.local == "choice" {
			choice, choiceErr := schemaNamedModelGroupChoiceInput(child, facts, version, true)
			if choiceErr != nil {
				return nil, choiceErr
			}
			sequence.particles = append(sequence.particles, choice)
			continue
		}
		particle, particleErr := schemaNamedModelGroupTermInput(child, facts, version, "sequence", true)
		if particleErr != nil {
			return nil, particleErr
		}
		sequence.particles = append(sequence.particles, particle)
	}
	return &schemaModelGroupInput{particle: sequence}, nil
}

func schemaChoiceComplexTypeInput(model *syntaxElement, occurrences particleOccurrenceRange, attributeUses []schemaAttributeUseInput, facts schemaDocumentFacts, version XSDVersion, block schemaBlockPolicy, anyAttribute *schemaAnyAttributeInput) (*schemaComplexTypeInput, error) {
	input := &schemaChoiceParticleInput{
		loc:          model.loc,
		occurrences:  occurrences,
		alternatives: make([]schemaParticleTermInput, 0),
	}
	for _, node := range model.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.local == "annotation" {
			continue
		}
		if child.name.local == "group" {
			group, err := schemaExcludedGroupReferenceFromElement(child, facts, version)
			if err != nil {
				return nil, err
			}
			input.alternatives = append(input.alternatives, group)
			continue
		}
		alternative, err := schemaParticleTermInputFromElementWithFacts(child, facts, version, !occurrences.mapsToParticle())
		if err != nil {
			return nil, err
		}
		input.alternatives = append(input.alternatives, alternative)
	}
	return &schemaComplexTypeInput{
		body: &schemaComplexTypeDirectBodyInput{
			particle:      input,
			attributeUses: attributeUses,
			anyAttribute:  anyAttribute,
		},
		prohibitedSubstitutions: block,
	}, nil
}

func schemaSequenceComplexTypeInput(model *syntaxElement, occurrences particleOccurrenceRange, attributeUses []schemaAttributeUseInput, facts schemaDocumentFacts, version XSDVersion, block schemaBlockPolicy, anyAttribute *schemaAnyAttributeInput) (*schemaComplexTypeInput, error) {
	input := &schemaSequenceParticleInput{
		loc:         model.loc,
		occurrences: occurrences,
		particles:   make([]schemaParticleTermInput, 0),
	}
	for _, node := range model.children {
		child, ok := node.(*syntaxElement)
		if !ok {
			continue
		}
		if child.name.local == "annotation" {
			continue
		}
		if child.name.local == "group" {
			group, err := schemaExcludedGroupReferenceFromElement(child, facts, version)
			if err != nil {
				return nil, err
			}
			input.particles = append(input.particles, group)
			continue
		}
		alternative, err := schemaParticleTermInputFromElementWithFacts(child, facts, version, !occurrences.mapsToParticle())
		if err != nil {
			return nil, err
		}
		input.particles = append(input.particles, alternative)
	}
	return &schemaComplexTypeInput{
		body: &schemaComplexTypeDirectBodyInput{
			particle:      input,
			attributeUses: attributeUses,
			anyAttribute:  anyAttribute,
		},
		prohibitedSubstitutions: block,
	}, nil
}

func schemaExcludedGroupReferenceFromElement(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion) (*schemaExcludedGroupReferenceInput, error) {
	occurrences, err := schemaParticleOccurrenceRange(element, version)
	if err != nil {
		return nil, err
	}
	reference, err := schemaModelGroupReferenceParticleInputFromElementWithFacts(element, occurrences, facts)
	if err != nil {
		return nil, err
	}
	return &schemaExcludedGroupReferenceInput{reference: reference}, nil
}

func schemaModelGroupReferenceComplexTypeInput(
	model *syntaxElement,
	occurrences particleOccurrenceRange,
	attributeUses []schemaAttributeUseInput,
	facts schemaDocumentFacts,
	block schemaBlockPolicy,
	anyAttribute *schemaAnyAttributeInput,
) (*schemaComplexTypeInput, error) {
	particle, err := schemaModelGroupReferenceParticleInputFromElementWithFacts(model, occurrences, facts)
	if err != nil {
		return nil, err
	}
	return &schemaComplexTypeInput{
		body: &schemaComplexTypeDirectBodyInput{
			particle:      particle,
			attributeUses: attributeUses,
			anyAttribute:  anyAttribute,
		},
		prohibitedSubstitutions: block,
	}, nil
}

func schemaWildcardNamespaceConstraintFromLexical(lexical string, loc Loc, explicitNamespace bool) schemaWildcardNamespaceConstraint {
	constraint := schemaWildcardNamespaceConstraint{
		variety: WildcardNamespaceConstraintAny,
		lexical: lexical,
		loc:     loc,
	}
	if explicitNamespace && lexical == "" {
		constraint.variety = WildcardNamespaceConstraintEnumeration
		return constraint
	}
	if !isPositiveWildcardNamespace(lexical) {
		return constraint
	}
	constraint.variety = WildcardNamespaceConstraintEnumeration
	constraint.terms = strings.Split(lexical, " ")
	return constraint
}

func schemaWildcardNotNamespaceConstraintFromLexical(lexical string, loc Loc) schemaWildcardNamespaceConstraint {
	return schemaWildcardNamespaceConstraint{
		variety: WildcardNamespaceConstraintNot,
		terms:   strings.Split(lexical, " "),
		lexical: lexical,
		loc:     loc,
	}
}

func resolveSchemaWildcardNamespaceConstraint(constraint schemaWildcardNamespaceConstraint, ownerNamespace string) schemaWildcardNamespaceConstraint {
	if constraint.lexical == "##other" {
		constraint.otherNamespace = ownerNamespace
	}
	if constraint.variety != WildcardNamespaceConstraintEnumeration && constraint.variety != WildcardNamespaceConstraintNot {
		return constraint
	}
	seen := make(map[string]struct{}, len(constraint.terms))
	namespaces := make([]string, 0, len(constraint.terms))
	for _, term := range constraint.terms {
		namespace := term
		if term == "##local" {
			namespace = ""
		}
		if term == "##targetNamespace" {
			namespace = ownerNamespace
		}
		if _, ok := seen[namespace]; ok {
			continue
		}
		seen[namespace] = struct{}{}
		namespaces = append(namespaces, namespace)
	}
	sort.Strings(namespaces)
	constraint.namespaces = namespaces
	return constraint
}

func schemaWildcardQNameConstraintFromElement(element *syntaxElement, facts schemaDocumentFacts) (schemaWildcardQNameConstraint, error) {
	attributes := syntaxAttributesByLocal(element, "notQName")
	if len(attributes) == 0 {
		return schemaWildcardQNameConstraint{}, nil
	}
	if len(attributes) != 1 {
		return schemaWildcardQNameConstraint{}, newSchemaBridgeInvariant(element.loc, "wildcard notQName attribute is not unique")
	}
	attribute := attributes[0]
	lexical := collapseXMLWhitespace(attribute.value)
	constraint := schemaWildcardQNameConstraint{
		present:  true,
		lexical:  lexical,
		loc:      attribute.loc,
		bindings: schemaIdentityBindings(element.scope),
	}
	if lexical == "" {
		return constraint, nil
	}
	constraint.tokens = strings.Split(lexical, " ")
	for _, token := range constraint.tokens {
		if token == "##defined" || token == "##definedSibling" {
			continue
		}
		name, err := expandSchemaQName(element, syntaxAttribute{
			name:  attribute.name,
			value: token,
			loc:   attribute.loc,
		})
		if err != nil {
			return schemaWildcardQNameConstraint{}, schemaInvalidWithSpecRef(err, schemaWildcardQNameDatatypeXSD11SpecRef)
		}
		if facts.chameleon && facts.targetNamespace.present && name.Namespace() == "" {
			name, err = NewQName(facts.targetNamespace.value, name.Local())
			if err != nil {
				return schemaWildcardQNameConstraint{}, newSchemaBridgeInvariant(attribute.loc, "construct chameleon wildcard QName exclusion")
			}
		}
		constraint.names = append(constraint.names, name)
	}
	return constraint, nil
}

func schemaWildcardNamespaceAllowsQName(constraint schemaWildcardNamespaceConstraint, name QName, ownerNamespace string) bool {
	if constraint.variety == WildcardNamespaceConstraintAny && constraint.lexical != "##other" {
		return true
	}
	if constraint.lexical == "##other" {
		return name.Namespace() != "" && name.Namespace() != ownerNamespace
	}
	if constraint.variety == WildcardNamespaceConstraintNot {
		for _, namespace := range constraint.namespaces {
			if namespace == name.Namespace() {
				return false
			}
		}
		return true
	}
	if constraint.variety != WildcardNamespaceConstraintEnumeration {
		return true
	}
	for _, namespace := range constraint.namespaces {
		if namespace == name.Namespace() {
			return true
		}
	}
	return false
}

func newSchemaWildcardQNameNamespaceDiagnostic(input schemaWildcardParticleInput, name QName, ownerNamespace string) Diagnostic {
	return schemaWildcardQNameNamespaceDiagnostic(input.qnameConstraint.loc, input.namespaceConstraint.loc, name, ownerNamespace)
}

func newSchemaAnyAttributeQNameNamespaceDiagnostic(input *schemaAnyAttributeInput, name QName, ownerNamespace string) Diagnostic {
	return schemaWildcardQNameNamespaceDiagnostic(input.qnameConstraint.loc, input.namespaceConstraint.loc, name, ownerNamespace)
}

func schemaWildcardQNameNamespaceDiagnostic(qnameLoc, namespaceLoc Loc, name QName, ownerNamespace string) Diagnostic {
	related := []Loc(nil)
	if !namespaceLoc.IsZero() {
		related = []Loc{namespaceLoc}
	}
	return Diagnostic{
		class:   FailureInvalid,
		code:    invalidSchemaCompositionCode,
		loc:     qnameLoc,
		message: fmt.Sprintf("wildcard notQName %q is outside the namespace constraint", name.String()),
		related: related,
		specRef: schemaWildcardQNameNamespaceXSD11SpecRef,
		cause:   fmt.Errorf("%w: %s is not allowed by namespace constraint for %q", errSchemaWildcardQNameNamespace, name, ownerNamespace),
	}
}

func schemaDirectAnyAttributeInputFromElement(element *syntaxElement, facts schemaDocumentFacts) (*schemaAnyAttributeInput, error) {
	wildcard, err := schemaAnyAttributeElementFromElement(element)
	if err != nil || wildcard == nil {
		return nil, err
	}
	return schemaAnyAttributeInputFromWildcard(wildcard, facts)
}

func schemaAnyAttributeInputFromWildcard(wildcard *syntaxElement, facts schemaDocumentFacts) (*schemaAnyAttributeInput, error) {
	namespaceAttributes := syntaxAttributesByLocal(wildcard, "namespace")
	notNamespaceAttributes := syntaxAttributesByLocal(wildcard, "notNamespace")
	processContentsAttributes := syntaxAttributesByLocal(wildcard, "processContents")
	namespace := "##any"
	namespaceLoc := Loc{}
	if len(namespaceAttributes) == 1 {
		namespace = collapseXMLWhitespace(namespaceAttributes[0].value)
		namespaceLoc = namespaceAttributes[0].loc
	}
	processContents := "strict"
	processContentsLoc := Loc{}
	if len(processContentsAttributes) == 1 {
		processContents = collapseXMLWhitespace(processContentsAttributes[0].value)
		processContentsLoc = processContentsAttributes[0].loc
	}
	constraint := schemaWildcardNamespaceConstraintFromLexical(namespace, namespaceLoc, len(namespaceAttributes) == 1)
	if len(notNamespaceAttributes) == 1 {
		constraint = schemaWildcardNotNamespaceConstraintFromLexical(collapseXMLWhitespace(notNamespaceAttributes[0].value), notNamespaceAttributes[0].loc)
	}
	qname, err := schemaWildcardQNameConstraintFromElement(wildcard, facts)
	if err != nil {
		return nil, err
	}
	if qname.present || len(notNamespaceAttributes) == 1 ||
		(processContents == "strict" && (namespace == "##any" || namespace == "##other")) ||
		(processContents == "lax" && namespace == "##any") ||
		(processContents == "skip" && (namespace == "##any" || namespace == "##other")) ||
		(isPositiveWildcardNamespace(namespace) || namespace == "" && len(namespaceAttributes) == 1) && processContents == "strict" {
		return &schemaAnyAttributeInput{
			loc:                 wildcard.loc,
			namespaceConstraint: constraint,
			qnameConstraint:     qname,
			processContents:     processContents,
			processContentsLoc:  processContentsLoc,
		}, nil
	}
	return schemaExplicitAnyAttributeInputFromElement(wildcard)
}

func schemaAnyAttributeElementFromElement(element *syntaxElement) (*syntaxElement, error) {
	if element == nil {
		return nil, newSchemaBridgeInvariant(Loc{}, "construct anyAttribute input from a nil element")
	}
	var wildcard *syntaxElement
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.namespace != xsdNamespaceURI || child.name.local != "anyAttribute" {
			continue
		}
		if wildcard != nil {
			return nil, newSchemaBridgeInvariant(child.loc, "complex type anyAttribute input is not unique")
		}
		wildcard = child
	}
	if wildcard == nil {
		return nil, nil
	}
	return wildcard, nil
}

func schemaExplicitAnyAttributeInputFromElement(wildcard *syntaxElement) (*schemaAnyAttributeInput, error) {
	namespaceAttributes := syntaxAttributesByLocal(wildcard, "namespace")
	processContentsAttributes := syntaxAttributesByLocal(wildcard, "processContents")
	if len(namespaceAttributes) != 1 || len(processContentsAttributes) != 1 {
		return nil, newSchemaBridgeInvariant(wildcard.loc, "supported anyAttribute input lacks explicit constraints")
	}
	namespace := collapseXMLWhitespace(namespaceAttributes[0].value)
	processContents := collapseXMLWhitespace(processContentsAttributes[0].value)
	if namespace != "##other" || processContents != "lax" {
		return nil, newSchemaBridgeInvariant(wildcard.loc, "unsupported anyAttribute input reached component construction")
	}
	return &schemaAnyAttributeInput{
		loc:                 wildcard.loc,
		namespaceConstraint: schemaWildcardNamespaceConstraintFromLexical(namespace, namespaceAttributes[0].loc, true),
		processContents:     processContents,
		processContentsLoc:  processContentsAttributes[0].loc,
	}, nil
}

func schemaParticleTermInputFromElementWithFacts(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion, ownerOmitted bool) (schemaParticleTermInput, error) {
	if element == nil {
		return nil, newSchemaBridgeInvariant(Loc{}, "construct particle term input from a nil element")
	}
	switch element.name.local {
	case "element":
		return schemaElementParticleInputFromElementWithFacts(element, facts, version, true, ownerOmitted)
	case "any":
		return schemaWildcardParticleInputFromElement(element, facts, version)
	default:
		return nil, newSchemaBridgeInvariant(element.loc, "supported particle term has an unknown child")
	}
}

func schemaModelGroupReferenceParticleInputFromElementWithFacts(
	element *syntaxElement,
	occurrences particleOccurrenceRange,
	facts schemaDocumentFacts,
) (*schemaModelGroupReferenceParticleInput, error) {
	refAttributes := syntaxAttributesByLocal(element, "ref")
	if len(refAttributes) != 1 {
		return nil, newSchemaBridgeInvariant(element.loc, "model-group reference ref attribute is not unique")
	}
	ref, err := expandSchemaModelGroupReferenceQName(element, refAttributes[0], facts)
	if err != nil {
		return nil, err
	}
	return &schemaModelGroupReferenceParticleInput{
		loc:         element.loc,
		occurrences: occurrences,
		reference: &schemaModelGroupReferenceInput{
			name: ref,
			loc:  refAttributes[0].loc,
		},
	}, nil
}

func schemaWildcardParticleInputFromElement(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion) (schemaWildcardParticleInput, error) {
	occurrences, err := schemaParticleOccurrenceRange(element, version)
	if err != nil {
		return schemaWildcardParticleInput{}, err
	}
	namespace := "##any"
	namespaceLoc := Loc{}
	namespaceAttributes := syntaxAttributesByLocal(element, "namespace")
	if len(namespaceAttributes) == 1 {
		namespace = collapseXMLWhitespace(namespaceAttributes[0].value)
		namespaceLoc = namespaceAttributes[0].loc
	}
	processContents := "strict"
	processContentsLoc := Loc{}
	if attributes := syntaxAttributesByLocal(element, "processContents"); len(attributes) == 1 {
		processContents = collapseXMLWhitespace(attributes[0].value)
		processContentsLoc = attributes[0].loc
	}
	notNamespaceAttributes := syntaxAttributesByLocal(element, "notNamespace")
	if len(notNamespaceAttributes) > 1 {
		return schemaWildcardParticleInput{}, newSchemaBridgeInvariant(element.loc, "unsupported wildcard constraints reached component construction")
	}
	if len(notNamespaceAttributes) == 0 && !isSupportedDirectAnyParticleFacts(namespace, processContents, len(namespaceAttributes) == 1) {
		return schemaWildcardParticleInput{}, newSchemaBridgeInvariant(element.loc, "unsupported wildcard constraints reached component construction")
	}
	constraint := schemaWildcardNamespaceConstraintFromLexical(namespace, namespaceLoc, len(namespaceAttributes) == 1)
	if len(notNamespaceAttributes) == 1 {
		if processContents != "strict" && processContents != "lax" && processContents != "skip" || !namespaceLoc.IsZero() {
			return schemaWildcardParticleInput{}, newSchemaBridgeInvariant(element.loc, "unsupported negative wildcard constraints reached component construction")
		}
		constraint = schemaWildcardNotNamespaceConstraintFromLexical(collapseXMLWhitespace(notNamespaceAttributes[0].value), notNamespaceAttributes[0].loc)
	}
	qnameConstraint, err := schemaWildcardQNameConstraintFromElement(element, facts)
	if err != nil {
		return schemaWildcardParticleInput{}, err
	}
	return schemaWildcardParticleInput{
		loc:                 element.loc,
		occurrences:         occurrences,
		namespaceConstraint: constraint,
		qnameConstraint:     qnameConstraint,
		processContents:     processContents,
		processContentsLoc:  processContentsLoc,
	}, nil
}

//nolint:gocognit // Keep policy admission, occurrence short-circuiting, and QName bridging together.
func schemaElementParticleInputFromElementWithFacts(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion, allowNamespacePolicy, ownerOmitted bool) (schemaElementParticleInput, error) {
	occurrences, err := schemaParticleOccurrenceRange(element, version)
	if err != nil {
		return schemaElementParticleInput{}, err
	}
	refAttributes := syntaxAttributesByLocal(element, "ref")
	if len(refAttributes) == 1 {
		ref, refErr := expandSchemaElementReferenceQName(element, refAttributes[0], facts)
		if refErr != nil {
			return schemaElementParticleInput{}, refErr
		}
		return schemaElementParticleInput{
			loc:         element.loc,
			reference:   &schemaElementReferenceInput{name: ref, loc: refAttributes[0].loc},
			occurrences: occurrences,
		}, nil
	}
	if len(refAttributes) > 1 {
		return schemaElementParticleInput{}, newSchemaBridgeInvariant(element.loc, "local element ref attribute is not unique")
	}
	block, err := schemaDeclarationBlockPolicy(
		element,
		facts.blockDefault,
		schemaBlockElementMask,
		version,
		schemaBlockElement,
	)
	if err != nil {
		return schemaElementParticleInput{}, err
	}
	nameAttributes := syntaxAttributesByLocal(element, "name")
	if len(nameAttributes) != 1 {
		return schemaElementParticleInput{}, newSchemaBridgeInvariant(element.loc, "local element input has an invalid name attribute")
	}
	local := collapseXMLWhitespace(nameAttributes[0].value)
	name, err := schemaLocalElementParticleName(element, local, facts, version, allowNamespacePolicy)
	if err != nil {
		return schemaElementParticleInput{}, err
	}
	nillable, _, err := schemaElementBooleanAttribute(element, "nillable")
	if err != nil {
		return schemaElementParticleInput{}, err
	}
	input := schemaElementParticleInput{
		loc:         element.loc,
		name:        name,
		occurrences: occurrences,
		nillable:    nillable,
		block:       block,
	}
	typeAttributes, inline := syntaxAttributesByLocal(element, "type"), inlineSimpleTypeChild(element)
	if policyErr := rejectExplicitXSD10PrecisionDecimalType(element, typeAttributes, inline, version); policyErr != nil {
		return schemaElementParticleInput{}, policyErr
	}
	var declaredType QName
	if len(typeAttributes) == 0 && inline == nil {
		return input, nil
	}
	if len(typeAttributes) == 0 {
		if inlineErr := validateInlineSchemaType(inline, version); inlineErr != nil {
			if occurrences.mapsToParticle() && !ownerOmitted || !schemaZeroOccurrenceMayOmitUnsupported(inlineErr) {
				return schemaElementParticleInput{}, inlineErr
			}
		}
		simpleType, simpleTypeErr := schemaSimpleTypeInputFromElement(inline, version)
		if simpleTypeErr != nil {
			return schemaElementParticleInput{}, simpleTypeErr
		}
		input.typeInput = &schemaElementInput{
			typeLoc:          inline.loc,
			inlineSimpleType: simpleType,
		}
		return input, nil
	}
	if len(typeAttributes) != 1 {
		return schemaElementParticleInput{}, newSchemaBridgeInvariant(element.loc, "local element type attribute is not unique")
	}
	if inline != nil {
		return schemaElementParticleInput{}, newSchemaCompositionDiagnostic(inline.loc, "local element cannot combine type attribute with an inline simpleType")
	}
	declaredType, err = expandSchemaQName(element, typeAttributes[0])
	if err != nil {
		return schemaElementParticleInput{}, err
	}
	input.typeInput = &schemaElementInput{
		declaredType: declaredType,
		typeLoc:      typeAttributes[0].loc,
	}
	return input, nil
}

func schemaZeroOccurrenceMayOmitUnsupported(err error) bool {
	if errors.Is(err, errLanguagePolicyMismatch) {
		return false
	}
	var diagnostic Diagnostic
	return errors.As(err, &diagnostic) && diagnostic.Class() == FailureUnsupported
}

func rejectExplicitXSD10PrecisionDecimalType(element *syntaxElement, typeAttributes []syntaxAttribute, inline *syntaxElement, version XSDVersion) error {
	if version != XSDVersion10 || len(typeAttributes) != 1 || inline != nil || !isExplicitXSDPrecisionDecimalType(element, typeAttributes[0]) {
		return nil
	}
	declaredType, err := expandSchemaQName(element, typeAttributes[0])
	if err != nil {
		return err
	}
	return precisionDecimalSchemaVersionDiagnostic(typeAttributes[0].loc, declaredType)
}

func isExplicitXSDPrecisionDecimalType(element *syntaxElement, attribute syntaxAttribute) bool {
	prefix, local, ok := splitConditionalQName(collapseXMLWhitespace(attribute.value))
	if !ok || local != "precisionDecimal" {
		return false
	}
	namespace, bound := element.scope.lookup(prefix)
	if prefix == "" {
		return namespace == xsdNamespaceURI
	}
	return bound && namespace == xsdNamespaceURI
}

func expandSchemaElementReferenceQName(element *syntaxElement, attribute syntaxAttribute, facts schemaDocumentFacts) (QName, error) {
	ref, err := expandSchemaQName(element, attribute)
	if err != nil {
		return QName{}, err
	}
	if !facts.chameleon || !facts.targetNamespace.present || ref.Namespace() != "" {
		return ref, nil
	}
	qualified, err := NewQName(facts.targetNamespace.value, ref.Local())
	if err != nil {
		return QName{}, newSchemaBridgeInvariant(attribute.loc, "construct chameleon element reference QName")
	}
	return qualified, nil
}

func expandSchemaModelGroupReferenceQName(element *syntaxElement, attribute syntaxAttribute, facts schemaDocumentFacts) (QName, error) {
	ref, err := expandSchemaQName(element, attribute)
	if err != nil {
		return QName{}, err
	}
	if !facts.chameleon || !facts.targetNamespace.present || ref.Namespace() != "" {
		return ref, nil
	}
	qualified, err := NewQName(facts.targetNamespace.value, ref.Local())
	if err != nil {
		return QName{}, newSchemaBridgeInvariant(attribute.loc, "construct chameleon model-group reference QName")
	}
	return qualified, nil
}

func schemaSimpleTypeInputFromElement(element *syntaxElement, version XSDVersion) (*schemaSimpleTypeInput, error) {
	return schemaSimpleTypeInputFromElementWithDefault(element, version, schemaSimpleTypeFinalPolicy{})
}

//nolint:gocognit // Keep simple-type model dispatch and final capture together.
func schemaSimpleTypeInputFromElementWithDefault(element *syntaxElement, version XSDVersion, defaultFinal schemaSimpleTypeFinalPolicy) (*schemaSimpleTypeInput, error) {
	if element == nil {
		return nil, newSchemaBridgeInvariant(Loc{}, "construct simple type input from a nil element")
	}
	var modelElement *syntaxElement
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.namespace != xsdNamespaceURI {
			continue
		}
		switch child.name.local {
		case "restriction", "list", "union":
			if modelElement != nil {
				return nil, newSchemaCompositionDiagnostic(child.loc, "simpleType requires exactly one model child")
			}
			modelElement = child
		}
	}
	if modelElement == nil {
		return nil, newSchemaCompositionDiagnostic(element.loc, "simpleType requires exactly one model child")
	}
	var model schemaSimpleTypeModelInput
	var err error
	switch modelElement.name.local {
	case "restriction":
		model, err = schemaRestrictionModelInput(modelElement, version)
	case "list":
		model, err = schemaListModelInput(modelElement, version)
	case "union":
		model, err = schemaUnionModelInput(modelElement, version)
	default:
		return nil, newSchemaBridgeInvariant(modelElement.loc, "simple type has an unknown model child")
	}
	if err != nil {
		return nil, err
	}
	final := defaultFinal
	finalAttributes := syntaxAttributesByLocal(element, "final")
	if len(finalAttributes) == 1 {
		final, err = schemaSimpleTypeFinalPolicyFromAttribute(finalAttributes[0], version)
		if err != nil {
			return nil, err
		}
	}
	input := &schemaSimpleTypeInput{loc: element.loc, final: final, model: model}
	if restriction, ok := model.(*schemaSimpleTypeRestrictionModelInput); ok && restriction != nil && restriction.base.kind == schemaSimpleTypeQNameReferenceInput {
		input.base = restriction.base.name
		input.baseLoc = restriction.base.loc
		input.facets = cloneSchemaFacetInputs(restriction.facets)
	}
	return input, nil
}

func schemaLocalElementParticleName(element *syntaxElement, local string, facts schemaDocumentFacts, version XSDVersion, allowNamespacePolicy bool) (QName, error) {
	namespace, err := schemaLocalElementParticleNamespace(element, facts, version, allowNamespacePolicy)
	if err != nil {
		return QName{}, err
	}
	name, err := NewQName(namespace, local)
	if err != nil {
		return QName{}, newSchemaBridgeInvariant(element.loc, "construct local element name")
	}
	return name, nil
}

func schemaLocalElementParticleNamespace(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion, allowNamespacePolicy bool) (string, error) {
	if !allowNamespacePolicy {
		return "", nil
	}
	targetNamespaceAttributes := syntaxAttributesByLocal(element, "targetNamespace")
	if len(targetNamespaceAttributes) > 0 {
		return schemaLocalElementTargetNamespace(targetNamespaceAttributes[0], facts, version)
	}
	if schemaLocalElementIsQualified(element, facts) {
		return facts.targetNamespace.value, nil
	}
	return "", nil
}

func expandSchemaAttributeReferenceQName(element *syntaxElement, attribute syntaxAttribute, facts schemaDocumentFacts) (QName, error) {
	ref, err := expandSchemaQName(element, attribute)
	if err != nil {
		return QName{}, err
	}
	if !facts.chameleon || !facts.targetNamespace.present || ref.Namespace() != "" {
		return ref, nil
	}
	qualified, err := NewQName(facts.targetNamespace.value, ref.Local())
	if err != nil {
		return QName{}, newSchemaBridgeInvariant(attribute.loc, "construct chameleon attribute reference QName")
	}
	return qualified, nil
}

func schemaLocalAttributeName(element *syntaxElement, local string, facts schemaDocumentFacts, version XSDVersion) (QName, error) {
	namespace, err := schemaLocalAttributeNamespace(element, facts, version)
	if err != nil {
		return QName{}, err
	}
	name, err := NewQName(namespace, local)
	if err != nil {
		return QName{}, newSchemaBridgeInvariant(element.loc, "construct local attribute name")
	}
	return name, nil
}

func schemaLocalAttributeNamespace(element *syntaxElement, facts schemaDocumentFacts, version XSDVersion) (string, error) {
	targetNamespaceAttributes := syntaxAttributesByLocal(element, "targetNamespace")
	if len(targetNamespaceAttributes) > 0 {
		return schemaLocalAttributeTargetNamespace(targetNamespaceAttributes[0], facts, version)
	}
	if schemaLocalAttributeIsQualified(element, facts) {
		return facts.targetNamespace.value, nil
	}
	return "", nil
}

func schemaLocalAttributeTargetNamespace(attribute syntaxAttribute, facts schemaDocumentFacts, version XSDVersion) (string, error) {
	targetNamespace := collapseXMLWhitespace(attribute.value)
	if version == XSDVersion11 && (!facts.targetNamespace.present || targetNamespace != facts.targetNamespace.value) {
		return "", invalidSchemaLocalAttributeTargetNamespace(attribute, facts.targetNamespace)
	}
	return targetNamespace, nil
}

func schemaLocalAttributeIsQualified(element *syntaxElement, facts schemaDocumentFacts) bool {
	formAttributes := syntaxAttributesByLocal(element, "form")
	if len(formAttributes) == 1 {
		return collapseXMLWhitespace(formAttributes[0].value) == "qualified"
	}
	return facts.attributeFormDefaultQualified
}

func invalidSchemaLocalAttributeTargetNamespace(attribute syntaxAttribute, targetNamespace schemaTargetNamespace) Diagnostic {
	message := "local attribute targetNamespace requires a containing schema targetNamespace"
	if targetNamespace.present {
		message = "local attribute targetNamespace must match the containing schema targetNamespace"
	}
	related := make([]Loc, 0, 1)
	if !targetNamespace.loc.IsZero() {
		related = append(related, targetNamespace.loc)
	}
	return Diagnostic{
		class:   FailureInvalid,
		code:    invalidSchemaCompositionCode,
		loc:     attribute.loc,
		message: message,
		related: related,
		specRef: schemaAttributeUseSpecRef(XSDVersion11),
		cause:   errSchemaAttributeTargetNamespace,
	}
}

func schemaLocalElementTargetNamespace(attribute syntaxAttribute, facts schemaDocumentFacts, version XSDVersion) (string, error) {
	targetNamespace := collapseXMLWhitespace(attribute.value)
	if version == XSDVersion11 && (!facts.targetNamespace.present || targetNamespace != facts.targetNamespace.value) {
		return "", invalidSchemaLocalElementTargetNamespace(attribute, facts.targetNamespace)
	}
	return targetNamespace, nil
}

func schemaLocalElementIsQualified(element *syntaxElement, facts schemaDocumentFacts) bool {
	formAttributes := syntaxAttributesByLocal(element, "form")
	if len(formAttributes) == 1 {
		return collapseXMLWhitespace(formAttributes[0].value) == "qualified"
	}
	return facts.elementFormDefaultQualified
}

func invalidSchemaLocalElementTargetNamespace(attribute syntaxAttribute, targetNamespace schemaTargetNamespace) Diagnostic {
	message := "local element targetNamespace requires a containing schema targetNamespace"
	if targetNamespace.present {
		message = "local element targetNamespace must match the containing schema targetNamespace"
	}
	related := make([]Loc, 0, 1)
	if targetNamespace.loc != (Loc{}) {
		related = append(related, targetNamespace.loc)
	}
	return Diagnostic{
		class:   FailureInvalid,
		code:    invalidSchemaCompositionCode,
		loc:     attribute.loc,
		message: message,
		related: related,
		specRef: schemaElementTargetNamespaceXSD11SpecRef,
		cause:   errSchemaElementTargetNamespace,
	}
}

//nolint:gocognit // Keep restriction source cardinality and facet collection together.
func schemaRestrictionModelInput(element *syntaxElement, version XSDVersion) (schemaSimpleTypeModelInput, error) {
	baseAttributes := syntaxAttributesByLocal(element, "base")
	inline := inlineSimpleTypeChild(element)
	if len(baseAttributes) > 1 {
		return nil, newSchemaCompositionDiagnostic(baseAttributes[1].loc, "simple type restriction base attribute must be unique")
	}
	if len(baseAttributes) == 1 && inline != nil {
		return nil, newSchemaCompositionDiagnostic(inline.loc, "simple type restriction cannot combine base with an inline simpleType")
	}
	if len(baseAttributes) == 0 && inline == nil {
		return nil, newSchemaCompositionDiagnostic(element.loc, "simple type restriction requires a base attribute or inline simpleType")
	}
	var base schemaSimpleTypeReferenceInput
	if len(baseAttributes) == 1 {
		name, err := expandSchemaQName(element, baseAttributes[0])
		if err != nil {
			return nil, err
		}
		base = schemaSimpleTypeReferenceInput{
			kind: schemaSimpleTypeQNameReferenceInput,
			name: name,
			loc:  baseAttributes[0].loc,
		}
	}
	if inline != nil {
		anonymous, err := schemaSimpleTypeInputFromElement(inline, version)
		if err != nil {
			return nil, err
		}
		base = schemaSimpleTypeReferenceInput{
			kind:      schemaSimpleTypeAnonymousReferenceInput,
			loc:       inline.loc,
			anonymous: anonymous,
		}
	}
	facets := make([]schemaFacetInput, 0)
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok {
			continue
		}
		if _, ok := schemaFacetKindFromName(child.name.local); !ok {
			continue
		}
		facet, err := schemaFacetInputFromElement(child)
		if err != nil {
			return nil, err
		}
		facets = append(facets, *facet)
	}
	return &schemaSimpleTypeRestrictionModelInput{
		loc:    element.loc,
		base:   base,
		facets: facets,
	}, nil
}

func schemaListModelInput(element *syntaxElement, version XSDVersion) (schemaSimpleTypeModelInput, error) {
	itemTypes := syntaxAttributesByLocal(element, "itemType")
	inline := inlineSimpleTypeChild(element)
	if len(itemTypes) > 1 {
		return nil, newSchemaCompositionDiagnostic(itemTypes[1].loc, "simple type list itemType attribute must be unique")
	}
	if len(itemTypes) == 1 && inline != nil {
		return nil, newSchemaCompositionDiagnostic(inline.loc, "simple type list cannot combine itemType with an inline simpleType")
	}
	if len(itemTypes) == 0 && inline == nil {
		return nil, newSchemaCompositionDiagnostic(element.loc, "simple type list requires an itemType or inline simpleType")
	}
	var itemType schemaSimpleTypeReferenceInput
	if len(itemTypes) == 1 {
		name, err := expandSchemaQName(element, itemTypes[0])
		if err != nil {
			return nil, err
		}
		itemType = schemaSimpleTypeReferenceInput{
			kind: schemaSimpleTypeQNameReferenceInput,
			name: name,
			loc:  itemTypes[0].loc,
		}
	}
	if inline != nil {
		anonymous, err := schemaSimpleTypeInputFromElement(inline, version)
		if err != nil {
			return nil, err
		}
		itemType = schemaSimpleTypeReferenceInput{
			kind:      schemaSimpleTypeAnonymousReferenceInput,
			loc:       inline.loc,
			anonymous: anonymous,
		}
	}
	return &schemaSimpleTypeListModelInput{
		loc:      element.loc,
		itemType: itemType,
	}, nil
}

func schemaUnionModelInput(element *syntaxElement, version XSDVersion) (schemaSimpleTypeModelInput, error) {
	members := make([]schemaSimpleTypeReferenceInput, 0)
	memberTypes := syntaxAttributesByLocal(element, "memberTypes")
	if len(memberTypes) > 1 {
		return nil, newSchemaCompositionDiagnostic(memberTypes[1].loc, "simple type union memberTypes attribute must be unique")
	}
	if len(memberTypes) == 1 {
		for _, token := range strings.Fields(collapseXMLWhitespace(memberTypes[0].value)) {
			attribute := memberTypes[0]
			attribute.value = token
			name, err := expandSchemaQName(element, attribute)
			if err != nil {
				return nil, err
			}
			members = append(members, schemaSimpleTypeReferenceInput{
				kind: schemaSimpleTypeQNameReferenceInput,
				name: name,
				loc:  memberTypes[0].loc,
			})
		}
	}
	for _, node := range element.children {
		child, ok := node.(*syntaxElement)
		if !ok || child.name.namespace != xsdNamespaceURI || child.name.local != "simpleType" {
			continue
		}
		anonymous, err := schemaSimpleTypeInputFromElement(child, version)
		if err != nil {
			return nil, err
		}
		members = append(members, schemaSimpleTypeReferenceInput{
			kind:      schemaSimpleTypeAnonymousReferenceInput,
			loc:       child.loc,
			anonymous: anonymous,
		})
	}
	if len(members) == 0 {
		return nil, newSchemaCompositionDiagnostic(element.loc, "simple type union requires memberTypes or an inline simpleType")
	}
	return &schemaSimpleTypeUnionModelInput{
		loc:     element.loc,
		members: members,
	}, nil
}

func schemaFacetInputFromElement(element *syntaxElement) (*schemaFacetInput, error) {
	kind, ok := schemaFacetKindFromName(element.name.local)
	if !ok {
		return nil, newSchemaBridgeInvariant(element.loc, fmt.Sprintf("schema facet <%s> has an unknown kind", element.name.local))
	}
	valueAttributes := syntaxAttributesByLocal(element, "value")
	if len(valueAttributes) != 1 {
		return nil, newDiagnostic(
			FailureInvalid,
			invalidSchemaCompositionCode,
			element.loc,
			element.name.local+" facet requires one value attribute",
			nil,
		)
	}
	fixedAttributes := syntaxAttributesByLocal(element, "fixed")
	if len(fixedAttributes) > 1 {
		return nil, newDiagnostic(
			FailureInvalid,
			invalidSchemaCompositionCode,
			element.loc,
			element.name.local+" facet fixed attribute must be unique",
			nil,
		)
	}
	fixed := false
	if len(fixedAttributes) == 1 {
		switch collapseXMLWhitespace(fixedAttributes[0].value) {
		case "true", "1":
			fixed = true
		case "false", "0":
		default:
			return nil, newSchemaCompositionDiagnostic(
				fixedAttributes[0].loc,
				fmt.Sprintf("attribute %q has an invalid boolean value", fixedAttributes[0].name.local),
			)
		}
	}
	return &schemaFacetInput{
		lexical:  valueAttributes[0].value,
		loc:      element.loc,
		valueLoc: valueAttributes[0].loc,
		kind:     kind,
		fixed:    fixed,
	}, nil
}

func schemaFacetKindFromName(name string) (schemaFacetKind, bool) {
	switch name {
	case "totalDigits":
		return schemaFacetTotalDigits, true
	case "fractionDigits":
		return schemaFacetFractionDigits, true
	case "minScale":
		return schemaFacetMinScale, true
	case "maxScale":
		return schemaFacetMaxScale, true
	case "pattern":
		return schemaFacetPattern, true
	case "enumeration":
		return schemaFacetEnumeration, true
	case "minInclusive":
		return schemaFacetMinInclusive, true
	case "minExclusive":
		return schemaFacetMinExclusive, true
	case "maxInclusive":
		return schemaFacetMaxInclusive, true
	case "maxExclusive":
		return schemaFacetMaxExclusive, true
	case "whiteSpace":
		return schemaFacetWhiteSpace, true
	case "length":
		return schemaFacetLength, true
	case "minLength":
		return schemaFacetMinLength, true
	case "maxLength":
		return schemaFacetMaxLength, true
	case "precision":
		return schemaFacetPrecision, true
	case "explicitTimezone":
		return schemaFacetExplicitTimezone, true
	default:
		return 0, false
	}
}

func schemaFacetName(kind schemaFacetKind) string {
	switch kind {
	case schemaFacetTotalDigits:
		return "totalDigits"
	case schemaFacetFractionDigits:
		return "fractionDigits"
	case schemaFacetMinScale:
		return "minScale"
	case schemaFacetMaxScale:
		return "maxScale"
	case schemaFacetPattern:
		return "pattern"
	case schemaFacetEnumeration:
		return "enumeration"
	case schemaFacetMinInclusive:
		return "minInclusive"
	case schemaFacetMinExclusive:
		return "minExclusive"
	case schemaFacetMaxInclusive:
		return "maxInclusive"
	case schemaFacetMaxExclusive:
		return "maxExclusive"
	case schemaFacetWhiteSpace:
		return "whiteSpace"
	case schemaFacetLength:
		return "length"
	case schemaFacetMinLength:
		return "minLength"
	case schemaFacetMaxLength:
		return "maxLength"
	case schemaFacetPrecision:
		return "precision"
	case schemaFacetExplicitTimezone:
		return "explicitTimezone"
	default:
		return ""
	}
}

func expandSchemaQName(element *syntaxElement, attribute syntaxAttribute) (QName, error) {
	lexeme := collapseXMLWhitespace(attribute.value)
	prefix, local, ok := splitConditionalQName(lexeme)
	if !ok || !validNCName(local) || prefix != "" && !validNCName(prefix) {
		return QName{}, newDiagnostic(
			FailureInvalid,
			invalidSchemaConditionalCode,
			attribute.loc,
			fmt.Sprintf("attribute %q has a malformed QName", attribute.name.local),
			nil,
		)
	}
	namespace := ""
	if prefix == "" {
		namespace, _ = element.scope.lookup("")
	}
	if prefix != "" {
		var bound bool
		namespace, bound = element.scope.lookup(prefix)
		if !bound {
			return QName{}, newDiagnostic(
				FailureInvalid,
				invalidSchemaConditionalCode,
				attribute.loc,
				fmt.Sprintf("attribute %q has an unbound QName prefix", attribute.name.local),
				nil,
			)
		}
	}
	name, err := NewQName(namespace, local)
	if err != nil {
		return QName{}, newSchemaBridgeInvariant(attribute.loc, "construct expanded schema QName")
	}
	return name, nil
}

func expandSchemaSubstitutionGroupQName(element *syntaxElement, attribute syntaxAttribute, item string, version XSDVersion) (QName, error) {
	if err := validateSchemaElementSubstitutionGroupQName(element, attribute, item, version); err != nil {
		return QName{}, err
	}
	prefix, local, ok := splitConditionalQName(item)
	if !ok {
		return QName{}, newSchemaBridgeInvariant(attribute.loc, "validated substitutionGroup QName could not be split")
	}
	namespace := ""
	if prefix == "" {
		namespace, _ = element.scope.lookup("")
	}
	if prefix != "" {
		var bound bool
		namespace, bound = element.scope.lookup(prefix)
		if !bound {
			return QName{}, newSchemaBridgeInvariant(attribute.loc, "validated substitutionGroup QName prefix is unbound")
		}
	}
	name, err := NewQName(namespace, local)
	if err != nil {
		return QName{}, newSchemaBridgeInvariant(attribute.loc, "construct expanded substitutionGroup QName")
	}
	return name, nil
}

func schemaRootChildIgnored(element *syntaxElement, version XSDVersion) (bool, error) {
	switch element.name.local {
	case "annotation":
		if err := validateSchemaAnnotationElement(element, version); err != nil {
			return false, err
		}
		return true, nil
	case "include":
		if err := validateSchemaReferenceElement(element, syntaxReferenceInclude, version); err != nil {
			return false, err
		}
		return true, nil
	case "import":
		if err := validateSchemaReferenceElement(element, syntaxReferenceImport, version); err != nil {
			return false, err
		}
		return true, nil
	default:
		return false, nil
	}
}

func schemaDeclarationKind(local string) (ComponentKind, bool) {
	switch local {
	case "element":
		return ComponentKindElementDeclaration, true
	case "attribute":
		return ComponentKindAttributeDeclaration, true
	case "simpleType":
		return ComponentKindSimpleTypeDefinition, true
	case "complexType":
		return ComponentKindComplexTypeDefinition, true
	case "group":
		return ComponentKindModelGroupDefinition, true
	case "attributeGroup":
		return ComponentKindAttributeGroupDefinition, true
	case "notation":
		return ComponentKindNotationDeclaration, true
	default:
		return "", false
	}
}

func schemaDeclarationName(element *syntaxElement, targetNamespace string) (QName, error) {
	attributes := syntaxAttributesByLocal(element, "name")
	if len(attributes) == 0 {
		return QName{}, newDiagnostic(
			FailureInvalid,
			invalidSchemaDeclarationNameCode,
			element.loc,
			"schema declaration has no name attribute",
			nil,
		)
	}
	value := collapseXMLWhitespace(attributes[0].value)
	if len(attributes) != 1 || attributes[0].name.namespace != "" || !validNCName(value) {
		return QName{}, newDiagnostic(
			FailureInvalid,
			invalidSchemaDeclarationNameCode,
			element.loc,
			"schema declaration name must be an unqualified valid NCName",
			nil,
		)
	}
	name, err := NewQName(targetNamespace, value)
	if err != nil {
		return QName{}, newDiagnostic(
			FailureInternal,
			diagnosticSchemaBridgeInvariantCode,
			element.loc,
			"construct schema declaration name",
			err,
		)
	}
	return name, nil
}

func syntaxAttributesByLocal(element *syntaxElement, local string) []syntaxAttribute {
	attributes := make([]syntaxAttribute, 0, 1)
	for _, attribute := range element.attrs {
		if attribute.name.namespace == "" && attribute.name.local == local {
			attributes = append(attributes, attribute)
		}
	}
	return attributes
}

func schemaNotationInputFromElement(element *syntaxElement, version XSDVersion) (*schemaNotationInput, error) {
	publicAttributes := syntaxAttributesByLocal(element, "public")
	systemAttributes := syntaxAttributesByLocal(element, "system")
	if len(publicAttributes) == 0 && len(systemAttributes) == 0 {
		return nil, newSchemaNotationDiagnostic(
			element.loc,
			"notation declaration requires a public or system attribute",
			version,
			errSchemaNotationPublic,
		)
	}
	if len(publicAttributes) > 1 {
		return nil, newSchemaCompositionDiagnostic(publicAttributes[1].loc, "notation public attribute must be unique")
	}
	notation := &schemaNotationInput{}
	if len(publicAttributes) == 1 {
		public := publicAttributes[0]
		if err := validateSchemaNotationAttribute(public, version); err != nil {
			return nil, err
		}
		notation.public = collapseXMLWhitespace(public.value)
		notation.publicLoc = public.loc
	}
	if len(systemAttributes) == 0 {
		return notation, nil
	}
	if len(systemAttributes) != 1 {
		return nil, newSchemaCompositionDiagnostic(systemAttributes[1].loc, "notation system attribute must be unique")
	}
	system := systemAttributes[0]
	if err := validateSchemaNotationAttribute(system, version); err != nil {
		return nil, err
	}
	notation.system = collapseXMLWhitespace(system.value)
	notation.systemLoc = system.loc
	return notation, nil
}

func validNCName(value string) bool {
	if value == "" || !utf8.ValidString(value) {
		return false
	}
	first := true
	for _, character := range value {
		if first {
			if !validNCNameStart(character) {
				return false
			}
			first = false
			continue
		}
		if !validNCNameChar(character) {
			return false
		}
	}
	return !first
}

type ncNameRange struct {
	first rune
	last  rune
}

var ncNameStartRanges = [...]ncNameRange{
	{first: 0xC0, last: 0xD6},
	{first: 0xD8, last: 0xF6},
	{first: 0xF8, last: 0x2FF},
	{first: 0x370, last: 0x37D},
	{first: 0x37F, last: 0x1FFF},
	{first: 0x200C, last: 0x200D},
	{first: 0x2070, last: 0x218F},
	{first: 0x2C00, last: 0x2FEF},
	{first: 0x3001, last: 0xD7FF},
	{first: 0xF900, last: 0xFDCF},
	{first: 0xFDF0, last: 0xFFFD},
	{first: 0x10000, last: 0xEFFFF},
}

func validNCNameStart(character rune) bool {
	if character == '_' || character >= 'A' && character <= 'Z' || character >= 'a' && character <= 'z' {
		return true
	}
	for _, validRange := range ncNameStartRanges {
		if character >= validRange.first && character <= validRange.last {
			return true
		}
	}
	return false
}

func validNCNameChar(character rune) bool {
	if validNCNameStart(character) {
		return true
	}
	return character == '-' || character == '.' ||
		character >= '0' && character <= '9' ||
		character == 0xB7 ||
		character >= 0x300 && character <= 0x36F ||
		character >= 0x203F && character <= 0x2040
}

func validXMLNmtoken(value string) bool {
	if value == "" || !utf8.ValidString(value) {
		return false
	}
	for _, character := range value {
		if character != ':' && !validNCNameChar(character) {
			return false
		}
	}
	return true
}

type schemaSimpleTypeResult struct {
	present          bool
	loc              Loc
	nodeID           SimpleTypeID
	hasNodeID        bool
	anonymous        bool
	variety          SimpleTypeVariety
	varietyLoc       Loc
	atomicKind       schemaSimpleTypeAtomicKind
	base             QName
	baseLoc          Loc
	baseID           ComponentID
	hasBaseID        bool
	baseReference    schemaSimpleTypeReferenceComponent
	hasBaseReference bool
	itemType         schemaSimpleTypeReferenceComponent
	hasItemType      bool
	memberTypes      []schemaSimpleTypeReferenceComponent
	facets           schemaSimpleTypeFacetVariant
	final            schemaSimpleTypeFinalPolicy
}

type schemaSimpleTypeAtomicKind uint8

const (
	schemaSimpleTypeAtomicUnknown schemaSimpleTypeAtomicKind = iota
	schemaSimpleTypeAtomicString
	schemaSimpleTypeAtomicNormalizedString
	schemaSimpleTypeAtomicToken
	schemaSimpleTypeAtomicNMTOKEN
	schemaSimpleTypeAtomicInteger
	schemaSimpleTypeAtomicLong
	schemaSimpleTypeAtomicInt
	schemaSimpleTypeAtomicShort
	schemaSimpleTypeAtomicByte
	schemaSimpleTypeAtomicUnsignedLong
	schemaSimpleTypeAtomicNegativeInteger
	schemaSimpleTypeAtomicNonNegativeInteger
	schemaSimpleTypeAtomicNonPositiveInteger
	schemaSimpleTypeAtomicPositiveInteger
	schemaSimpleTypeAtomicDecimal
	schemaSimpleTypeAtomicPrecisionDecimal
	schemaSimpleTypeAtomicLanguage
	schemaSimpleTypeAtomicNCName
	schemaSimpleTypeAtomicAnyURI
	schemaSimpleTypeAtomicID
	schemaSimpleTypeAtomicQName
)

func schemaSimpleTypeAtomicKindIsUnsupported(kind schemaSimpleTypeAtomicKind) bool {
	switch kind {
	case schemaSimpleTypeAtomicLanguage,
		schemaSimpleTypeAtomicNCName,
		schemaSimpleTypeAtomicAnyURI,
		schemaSimpleTypeAtomicID,
		schemaSimpleTypeAtomicQName:
		return true
	case schemaSimpleTypeAtomicUnknown,
		schemaSimpleTypeAtomicString,
		schemaSimpleTypeAtomicNormalizedString,
		schemaSimpleTypeAtomicToken,
		schemaSimpleTypeAtomicNMTOKEN,
		schemaSimpleTypeAtomicInteger,
		schemaSimpleTypeAtomicLong,
		schemaSimpleTypeAtomicInt,
		schemaSimpleTypeAtomicShort,
		schemaSimpleTypeAtomicByte,
		schemaSimpleTypeAtomicUnsignedLong,
		schemaSimpleTypeAtomicNegativeInteger,
		schemaSimpleTypeAtomicNonNegativeInteger,
		schemaSimpleTypeAtomicNonPositiveInteger,
		schemaSimpleTypeAtomicPositiveInteger,
		schemaSimpleTypeAtomicDecimal,
		schemaSimpleTypeAtomicPrecisionDecimal:
		return false
	default:
		return false
	}
}

type schemaSimpleTypeState uint8

const (
	schemaSimpleTypeUnvisited schemaSimpleTypeState = iota
	schemaSimpleTypeVisiting
	schemaSimpleTypeResolved
)

type schemaSimpleTypeResolver struct {
	records          []schemaComponentRecord
	byName           map[QName][]int
	visibleSources   map[SourceID][]SourceID
	states           map[*schemaSimpleTypeInput]schemaSimpleTypeState
	inputResults     map[*schemaSimpleTypeInput]schemaSimpleTypeResult
	zeroOmitted      map[*schemaSimpleTypeInput]error
	results          []schemaSimpleTypeResult
	stack            []*schemaSimpleTypeInput
	stackFallbackLoc []Loc
}

type schemaSimpleTypeResolution struct {
	results  []schemaSimpleTypeResult
	byInput  map[*schemaSimpleTypeInput]schemaSimpleTypeResult
	resolver *schemaSimpleTypeResolver
}

func resolveSchemaSimpleTypes(
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	version XSDVersion,
) (schemaSimpleTypeResolution, error) {
	resolver := schemaSimpleTypeResolver{
		records:          records,
		byName:           byName,
		visibleSources:   visibleSources,
		states:           make(map[*schemaSimpleTypeInput]schemaSimpleTypeState),
		inputResults:     make(map[*schemaSimpleTypeInput]schemaSimpleTypeResult),
		zeroOmitted:      make(map[*schemaSimpleTypeInput]error),
		results:          make([]schemaSimpleTypeResult, len(records)),
		stack:            make([]*schemaSimpleTypeInput, 0),
		stackFallbackLoc: make([]Loc, 0),
	}
	if err := resolveSchemaNamedSimpleTypes(&resolver, version); err != nil {
		return schemaSimpleTypeResolution{}, err
	}
	if err := resolveSchemaElementSimpleTypes(&resolver, records, version); err != nil {
		return schemaSimpleTypeResolution{}, err
	}
	if err := resolveSchemaAttributeSimpleTypes(&resolver, records, version); err != nil {
		return schemaSimpleTypeResolution{}, err
	}
	for _, record := range records {
		if record.complexType == nil {
			if record.element == nil || record.element.inlineComplexType == nil {
				continue
			}
		}
		input := record.complexType
		if record.element != nil && record.element.inlineComplexType != nil {
			input = record.element.inlineComplexType
		}
		if err := resolveSchemaSimpleTypeInputsInComplexType(input, record.id.Source(), &resolver, version); err != nil {
			return schemaSimpleTypeResolution{}, err
		}
	}
	return schemaSimpleTypeResolution{
		results:  resolver.results,
		byInput:  resolver.inputResults,
		resolver: &resolver,
	}, nil
}

func resolveSchemaNamedSimpleTypes(resolver *schemaSimpleTypeResolver, version XSDVersion) error {
	for index, record := range resolver.records {
		if record.simpleType == nil {
			continue
		}
		if _, err := resolver.resolve(index, version); err != nil {
			return err
		}
	}
	return nil
}

func resolveSchemaElementSimpleTypes(resolver *schemaSimpleTypeResolver, records []schemaComponentRecord, version XSDVersion) error {
	for _, record := range records {
		if record.element == nil || record.element.inlineSimpleType == nil {
			continue
		}
		if _, err := resolver.resolveInput(record.element.inlineSimpleType, record.element.inlineSimpleType.loc, true, record.id.Source(), version); err != nil {
			return err
		}
	}
	return nil
}

//nolint:gocognit // Resolve inline declaration and local-use inputs in record order.
func resolveSchemaAttributeSimpleTypes(resolver *schemaSimpleTypeResolver, records []schemaComponentRecord, version XSDVersion) error {
	for _, record := range records {
		if record.attribute != nil && record.attribute.inlineSimpleType != nil {
			if _, err := resolver.resolveInput(record.attribute.inlineSimpleType, record.attribute.typeLoc, true, record.id.Source(), version); err != nil {
				return err
			}
		}
		switch record.complexTypeBody().(type) {
		case *schemaComplexTypeGroupedExtensionBodyInput, *schemaComplexTypeExtensionBodyInput:
			continue
		}
		for _, attributeUse := range schemaComplexTypeAttributeUseInputs(record.complexTypeBody()) {
			if attributeUse.inlineSimple == nil {
				continue
			}
			if _, err := resolver.resolveInput(attributeUse.inlineSimple, attributeUse.typeLoc, true, record.id.Source(), version); err != nil {
				return err
			}
		}
	}
	return nil
}

func resolveSchemaSimpleTypesForBuild(
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	version XSDVersion,
) (schemaSimpleTypeResolution, error) {
	simpleTypes, err := resolveSchemaSimpleTypes(records, byName, visibleSources, version)
	if err == nil {
		return simpleTypes, nil
	}
	return schemaSimpleTypeResolution{}, reframeSchemaSimpleTypeBuildError(records, byName, err, version)
}

func reframeSchemaSimpleTypeBuildError(records []schemaComponentRecord, byName map[QName][]int, err error, version XSDVersion) error {
	if precisionErr := reframeSchemaLocalPrecisionDecimal(records, byName, err, version); precisionErr != nil {
		return precisionErr
	}
	if cycleErr := reframeSchemaAttributeTypeCycle(records, byName, err, version); cycleErr != nil {
		return cycleErr
	}
	if cycleErr := reframeSchemaSimpleContentBaseCycle(records, byName, err, version); cycleErr != nil {
		return cycleErr
	}
	return err
}

func resolveSchemaSimpleTypeInputsInComplexType(
	input *schemaComplexTypeInput,
	source SourceID,
	resolver *schemaSimpleTypeResolver,
	version XSDVersion,
) error {
	if input == nil || input.body == nil || resolver == nil {
		return newSchemaBridgeInvariant(Loc{}, "complex type simple type resolution has incomplete inputs")
	}
	switch body := input.body.(type) {
	case *schemaComplexTypeDirectBodyInput:
		if body == nil || body.particle == nil {
			return newSchemaBridgeInvariant(Loc{}, "direct complex type simple type resolution has no particle input")
		}
		return resolveSchemaSimpleTypeInputsInComplexParticle(body.particle, source, resolver, version)
	case *schemaComplexTypeExtensionBodyInput:
		if body == nil || body.particle == nil {
			return nil
		}
		return resolveSchemaSimpleTypeInputsInComplexParticle(body.particle, source, resolver, version)
	case *schemaComplexTypeGroupedExtensionBodyInput:
		if body == nil || body.group == nil {
			return newSchemaBridgeInvariant(Loc{}, "grouped extension simple type resolution has no group input")
		}
		return nil
	case *schemaComplexTypeEmptyBodyInput, *schemaComplexTypeAttributeOnlyBodyInput,
		*schemaComplexTypeSimpleContentBodyInput, *schemaComplexTypeRestrictionBodyInput:
		return nil
	default:
		return newSchemaBridgeInvariant(Loc{}, "complex type simple type resolution has an unknown body input")
	}
}

func resolveSchemaSimpleTypeInputsInComplexParticle(
	input schemaComplexTypeParticleInput,
	source SourceID,
	resolver *schemaSimpleTypeResolver,
	version XSDVersion,
) error {
	switch particle := input.(type) {
	case *schemaAllParticleInput:
		if particle == nil {
			return newSchemaBridgeInvariant(Loc{}, "all simple type resolution has a nil particle input")
		}
		return resolveSchemaSimpleTypeInputsInParticleTerms(particle.members, !particle.occurrences.mapsToParticle(), source, resolver, version)
	case *schemaChoiceParticleInput:
		if particle == nil {
			return newSchemaBridgeInvariant(Loc{}, "choice simple type resolution has a nil particle input")
		}
		return resolveSchemaSimpleTypeInputsInParticleTerms(particle.alternatives, !particle.occurrences.mapsToParticle(), source, resolver, version)
	case *schemaSequenceParticleInput:
		if particle == nil {
			return newSchemaBridgeInvariant(Loc{}, "sequence simple type resolution has a nil particle input")
		}
		return resolveSchemaSimpleTypeInputsInParticleTerms(particle.particles, !particle.occurrences.mapsToParticle(), source, resolver, version)
	case *schemaModelGroupReferenceParticleInput:
		if particle == nil {
			return newSchemaBridgeInvariant(Loc{}, "model-group reference simple type resolution has a nil particle input")
		}
		return nil
	default:
		return newSchemaBridgeInvariant(Loc{}, "complex particle simple type resolution has an unknown particle input")
	}
}

//nolint:gocognit // Traverse admitted nested terms in lexical order before omission.
func resolveSchemaSimpleTypeInputsInParticleTerms(
	terms []schemaParticleTermInput,
	ownerOmitted bool,
	source SourceID,
	resolver *schemaSimpleTypeResolver,
	version XSDVersion,
) error {
	for _, term := range terms {
		if choice, ok := term.(*schemaChoiceParticleInput); ok {
			if choice == nil {
				return newSchemaBridgeInvariant(Loc{}, "simple type resolution has a nil nested choice input")
			}
			if err := resolveSchemaSimpleTypeInputsInParticleTerms(choice.alternatives, ownerOmitted || !choice.occurrences.mapsToParticle(), source, resolver, version); err != nil {
				return err
			}
			continue
		}
		if sequence, ok := term.(*schemaSequenceParticleInput); ok {
			if sequence == nil {
				return newSchemaBridgeInvariant(Loc{}, "simple type resolution has a nil nested sequence input")
			}
			if err := resolveSchemaSimpleTypeInputsInParticleTerms(sequence.particles, ownerOmitted || !sequence.occurrences.mapsToParticle(), source, resolver, version); err != nil {
				return err
			}
			continue
		}
		occurrences, err := schemaParticleTermInputOccurrences(term)
		if err != nil {
			return err
		}
		input, ok := schemaElementParticleInputValue(term)
		if !ok || input.typeInput == nil || input.typeInput.inlineSimpleType == nil {
			continue
		}
		fallbackLoc := input.typeInput.typeLoc
		if fallbackLoc.IsZero() {
			fallbackLoc = input.typeInput.inlineSimpleType.loc
		}
		if _, err := resolver.resolveInput(input.typeInput.inlineSimpleType, fallbackLoc, true, source, version); err != nil {
			if (ownerOmitted || !occurrences.mapsToParticle()) && schemaZeroOccurrenceMayOmitUnsupported(err) {
				resolver.zeroOmitted[input.typeInput.inlineSimpleType] = err
				continue
			}
			return err
		}
	}
	return nil
}

type schemaAttributeTypeResult struct {
	present          bool
	typeReference    schemaSimpleTypeReferenceComponent
	hasTypeReference bool
	inheritable      bool
	valueConstraint  *AttributeValueConstraint
}

func resolvedSchemaAttributeTypeResult(reference schemaSimpleTypeReferenceComponent) schemaAttributeTypeResult {
	return schemaAttributeTypeResult{
		present:          true,
		typeReference:    reference,
		hasTypeReference: true,
	}
}

func resolveSchemaAttributeTypes(
	records []schemaComponentRecord,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
) ([]schemaAttributeTypeResult, error) {
	if len(simpleTypes.results) != len(records) {
		return nil, newSchemaBridgeInvariant(Loc{}, "attribute type resolution has incomplete simple type results")
	}
	if simpleTypes.resolver == nil {
		return nil, newSchemaBridgeInvariant(Loc{}, "attribute type resolution has no simple type resolver")
	}
	results := make([]schemaAttributeTypeResult, len(records))
	for index, record := range records {
		if record.attribute == nil {
			continue
		}
		result, err := resolveSchemaAttributeType(record, simpleTypes.resolver, version)
		if err != nil {
			return nil, err
		}
		results[index] = result
	}
	return results, nil
}

//nolint:gocognit // Keep type-source and value-constraint gates at one publication boundary.
func resolveSchemaAttributeType(
	record schemaComponentRecord,
	resolver *schemaSimpleTypeResolver,
	version XSDVersion,
) (schemaAttributeTypeResult, error) {
	input := record.attribute
	if input == nil {
		return schemaAttributeTypeResult{}, newSchemaBridgeInvariant(record.loc, "attribute type resolution has no type input")
	}
	if resolver == nil {
		return schemaAttributeTypeResult{}, newSchemaBridgeInvariant(input.typeLoc, "attribute type resolution has no simple type resolver")
	}
	if input.valueConstraint != nil && input.inlineSimpleType != nil {
		return schemaAttributeTypeResult{}, unsupportedSchemaAttributeValueConstraint(
			input,
			version,
			"global attribute inline type value constraints are not implemented",
		)
	}
	if input.valueConstraint != nil && input.declaredType.IsZero() {
		return schemaAttributeTypeResult{}, unsupportedSchemaAttributeValueConstraint(input, version, "global attribute value constraints require a declared supported type")
	}
	referenceInput := schemaSimpleTypeReferenceInput{kind: schemaSimpleTypeQNameReferenceInput, name: input.declaredType, loc: input.typeLoc}
	if input.inlineSimpleType != nil {
		referenceInput = schemaSimpleTypeReferenceInput{kind: schemaSimpleTypeAnonymousReferenceInput, anonymous: input.inlineSimpleType, loc: input.typeLoc}
	}
	reference, err := resolver.resolveReference(referenceInput, record.id.Source(), version)
	if err != nil {
		return schemaAttributeTypeResult{}, reframeSchemaAttributeReferenceError(input, err, version)
	}
	if input.inlineSimpleType != nil {
		unsupportedLoc, memberErr := schemaInlineAttributeUnsupportedMember(reference, resolver, version, true)
		if memberErr != nil {
			return schemaAttributeTypeResult{}, memberErr
		}
		if !unsupportedLoc.IsZero() {
			diagnostic := unsupportedSchemaAttributeType(input, version, "global attribute inline type contains an unsupported datatype")
			diagnostic.loc = unsupportedLoc
			if unsupportedLoc != input.typeLoc {
				diagnostic.related = []Loc{input.typeLoc}
			}
			return schemaAttributeTypeResult{}, diagnostic
		}
	}
	if input.inlineSimpleType == nil && !schemaAttributeTypeReferenceSupported(reference) && !schemaGlobalQNameAttributeTypeSupported(reference) {
		return schemaAttributeTypeResult{}, unsupportedSchemaAttributeType(
			input,
			version,
			fmt.Sprintf("attribute type %q has an unsupported simple type model", input.declaredType),
		)
	}
	if input.valueConstraint != nil && !schemaAttributeValueConstraintReferenceSupported(reference) {
		return schemaAttributeTypeResult{}, unsupportedSchemaAttributeValueConstraint(
			input,
			version,
			fmt.Sprintf("attribute value constraint for type %q is not implemented", input.declaredType),
		)
	}
	result := resolvedSchemaAttributeTypeResult(reference)
	result.inheritable = input.inheritable
	if input.valueConstraint == nil {
		return result, nil
	}
	valueConstraint, err := resolveSchemaAttributeValueConstraint(input.valueConstraint, reference, version)
	if err != nil {
		return schemaAttributeTypeResult{}, err
	}
	result.valueConstraint = valueConstraint
	return result, nil
}

func schemaAttributeValueConstraintReferenceSupported(reference schemaSimpleTypeReferenceComponent) bool {
	if reference.variety != SimpleTypeVarietyAtomicRestriction {
		return false
	}
	if _, ok := reference.facets.(schemaBooleanFacetVariant); ok {
		return true
	}
	switch reference.atomicKind {
	case schemaSimpleTypeAtomicInteger, schemaSimpleTypeAtomicNegativeInteger, schemaSimpleTypeAtomicNonPositiveInteger, schemaSimpleTypeAtomicPositiveInteger, schemaSimpleTypeAtomicLong, schemaSimpleTypeAtomicInt, schemaSimpleTypeAtomicShort, schemaSimpleTypeAtomicByte, schemaSimpleTypeAtomicUnsignedLong:
		switch facets := reference.facets.(type) {
		case schemaDigitFacetVariant:
			return facets.value.Kind() == DigitDatatypeInteger
		case schemaIntegerFacetVariant:
			return facets.digits.Kind() == DigitDatatypeInteger
		default:
			return false
		}
	case schemaSimpleTypeAtomicDecimal:
		switch facets := reference.facets.(type) {
		case schemaDigitFacetVariant:
			return facets.value.Kind() == DigitDatatypeDecimal
		case schemaDecimalFacetVariant:
			return facets.digits.Kind() == DigitDatatypeDecimal
		default:
			return false
		}
	case schemaSimpleTypeAtomicToken:
		facets, ok := reference.facets.(schemaStringFacetVariant)
		return ok && facets.whiteSpace != nil && facets.whiteSpace.Value() == "collapse"
	case schemaSimpleTypeAtomicPrecisionDecimal:
		_, ok := reference.facets.(schemaPrecisionDecimalFacetVariant)
		return ok
	case schemaSimpleTypeAtomicUnknown,
		schemaSimpleTypeAtomicString,
		schemaSimpleTypeAtomicNormalizedString,
		schemaSimpleTypeAtomicNMTOKEN,
		schemaSimpleTypeAtomicNonNegativeInteger,
		schemaSimpleTypeAtomicLanguage,
		schemaSimpleTypeAtomicNCName,
		schemaSimpleTypeAtomicAnyURI,
		schemaSimpleTypeAtomicID,
		schemaSimpleTypeAtomicQName:
		return false
	default:
		return false
	}
}

//nolint:gocognit // Keep exact conversion and its ordered facet checks at one boundary.
func resolveSchemaAttributeValueConstraint(
	input *schemaAttributeValueConstraintInput,
	reference schemaSimpleTypeReferenceComponent,
	version XSDVersion,
) (*AttributeValueConstraint, error) {
	if input == nil {
		return nil, nil
	}
	lexical := collapseXMLWhitespace(input.lexical)
	constraint := &AttributeValueConstraint{
		kind:    input.kind,
		lexical: lexical,
		loc:     input.loc,
	}
	if _, ok := reference.facets.(schemaBooleanFacetVariant); ok {
		value, err := ParseStrictBooleanFor(version, input.lexical, input.loc)
		if err != nil {
			return nil, invalidSchemaAttributeValueConstraint(input, version, err)
		}
		constraint.boolean = value
		constraint.hasBoolean = true
		return constraint, nil
	}
	switch reference.atomicKind {
	case schemaSimpleTypeAtomicInteger, schemaSimpleTypeAtomicNegativeInteger, schemaSimpleTypeAtomicNonPositiveInteger, schemaSimpleTypeAtomicPositiveInteger, schemaSimpleTypeAtomicLong, schemaSimpleTypeAtomicInt, schemaSimpleTypeAtomicShort, schemaSimpleTypeAtomicByte, schemaSimpleTypeAtomicUnsignedLong:
		if reference.atomicKind == schemaSimpleTypeAtomicUnsignedLong && version == XSDVersion10 && !schemaUnsignedLong10Lexical(lexical) {
			return nil, invalidSchemaAttributeValueConstraint(input, version, newDiagnostic(
				FailureInvalid,
				InvalidIntegerLexicalCode,
				input.loc,
				"invalid XSD 1.0 xs:unsignedLong lexical representation",
				nil,
			))
		}
		value, err := ParseStrictInteger(input.lexical, input.loc)
		if err != nil {
			return nil, invalidSchemaAttributeValueConstraint(input, version, err)
		}
		if err := validateSchemaAttributeIntegerValue(reference, value, input.loc); err != nil {
			return nil, invalidSchemaAttributeValueConstraint(input, version, err)
		}
		constraint.integer = value
		constraint.hasInteger = true
		return constraint, nil
	case schemaSimpleTypeAtomicDecimal:
		value, err := ParseStrictDecimalFor(version, input.lexical, input.loc)
		if err != nil {
			return nil, invalidSchemaAttributeValueConstraint(input, version, err)
		}
		if err := validateSchemaAttributeDecimalValue(reference, value, input.loc); err != nil {
			return nil, invalidSchemaAttributeValueConstraint(input, version, err)
		}
		constraint.decimal = value
		constraint.hasDecimal = true
		return constraint, nil
	case schemaSimpleTypeAtomicPrecisionDecimal:
		return resolveSchemaAttributePrecisionDecimalValueConstraint(input, reference, version, constraint)
	case schemaSimpleTypeAtomicToken:
		return resolveSchemaAttributeTokenValueConstraint(input, reference, version, constraint, lexical)
	case schemaSimpleTypeAtomicUnknown,
		schemaSimpleTypeAtomicString,
		schemaSimpleTypeAtomicNormalizedString,
		schemaSimpleTypeAtomicNMTOKEN,
		schemaSimpleTypeAtomicNonNegativeInteger,
		schemaSimpleTypeAtomicLanguage,
		schemaSimpleTypeAtomicNCName,
		schemaSimpleTypeAtomicAnyURI,
		schemaSimpleTypeAtomicID,
		schemaSimpleTypeAtomicQName:
		return nil, newSchemaBridgeInvariant(input.loc, "convert an unsupported attribute value constraint type")
	default:
		return nil, newSchemaBridgeInvariant(input.loc, "convert an unsupported attribute value constraint type")
	}
}

func schemaUnsignedLong10Lexical(lexical string) bool {
	if lexical == "" {
		return false
	}
	for _, digit := range lexical {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}

func resolveSchemaAttributePrecisionDecimalValueConstraint(
	input *schemaAttributeValueConstraintInput,
	reference schemaSimpleTypeReferenceComponent,
	version XSDVersion,
	constraint *AttributeValueConstraint,
) (*AttributeValueConstraint, error) {
	facets, ok := reference.facets.(schemaPrecisionDecimalFacetVariant)
	if !ok {
		return nil, newSchemaBridgeInvariant(reference.loc, "validate a precisionDecimal attribute value against a non-precisionDecimal facet model")
	}
	facetInput, err := parsePrecisionDecimalFacetInput(input.lexical, input.loc)
	if err != nil {
		return nil, invalidSchemaAttributeValueConstraint(input, version, err)
	}
	if err := validatePrecisionDecimalFacetInput(facetInput, facets.value, input.loc); err != nil {
		return nil, invalidSchemaAttributeValueConstraint(input, version, err)
	}
	constraint.lexical = facetInput.normalizedLexical
	constraint.precisionDecimal = StrictPrecisionDecimal{value: clonePrecisionDecimalValue(facetInput.value)}
	constraint.hasPrecisionDecimal = true
	return constraint, nil
}

func resolveSchemaAttributeTokenValueConstraint(
	input *schemaAttributeValueConstraintInput,
	reference schemaSimpleTypeReferenceComponent,
	version XSDVersion,
	constraint *AttributeValueConstraint,
	lexical string,
) (*AttributeValueConstraint, error) {
	facets, ok := reference.facets.(schemaStringFacetVariant)
	if !ok || facets.whiteSpace == nil || facets.whiteSpace.Value() != "collapse" {
		return nil, newSchemaBridgeInvariant(input.loc, "validate a token attribute value against an incomplete string facet model")
	}
	if err := facets.enumeration.validate(); err != nil {
		return nil, err
	}
	if !facets.enumeration.HasEnumeration() || stringEnumerationContainsInValueSpace(facets.enumeration.values, lexical, collapseXMLWhitespace) {
		return constraint, nil
	}
	return nil, invalidSchemaAttributeValueConstraint(
		input,
		version,
		enumerationValueViolationDiagnostic(input.loc, facets.enumeration.Locations(), facets.enumeration.Version(), "token"),
	)
}

func validateSchemaAttributeIntegerValue(reference schemaSimpleTypeReferenceComponent, value StrictInteger, loc Loc) error {
	switch facets := reference.facets.(type) {
	case schemaDigitFacetVariant:
		if err := facets.value.ValidateInteger(value, loc); err != nil {
			return err
		}
		return facets.integerBounds.ValidateInteger(value, loc)
	case schemaIntegerFacetVariant:
		if err := facets.digits.ValidateInteger(value, loc); err != nil {
			return err
		}
		if err := facets.bounds.ValidateInteger(value, loc); err != nil {
			return err
		}
		return facets.enumeration.ValidateInteger(value, loc)
	default:
		return newSchemaBridgeInvariant(reference.loc, "validate an integer attribute value against a non-integer facet model")
	}
}

func validateSchemaAttributeDecimalValue(reference schemaSimpleTypeReferenceComponent, value StrictDecimal, loc Loc) error {
	switch facets := reference.facets.(type) {
	case schemaDigitFacetVariant:
		if err := facets.value.ValidateDecimal(value, loc); err != nil {
			return err
		}
		return facets.decimalBounds.ValidateDecimal(value, loc)
	case schemaDecimalFacetVariant:
		if err := facets.digits.ValidateDecimal(value, loc); err != nil {
			return err
		}
		if err := facets.bounds.ValidateDecimal(value, loc); err != nil {
			return err
		}
		return facets.enumeration.ValidateDecimal(value, loc)
	default:
		return newSchemaBridgeInvariant(reference.loc, "validate a decimal attribute value against a non-decimal facet model")
	}
}

func schemaAttributeTypeReferenceSupported(reference schemaSimpleTypeReferenceComponent) bool {
	if reference.variety != SimpleTypeVarietyAtomicRestriction {
		return false
	}
	if _, ok := reference.facets.(schemaBooleanFacetVariant); ok {
		return true
	}
	switch reference.atomicKind {
	case schemaSimpleTypeAtomicInteger, schemaSimpleTypeAtomicDecimal,
		schemaSimpleTypeAtomicNormalizedString, schemaSimpleTypeAtomicToken, schemaSimpleTypeAtomicLanguage, schemaSimpleTypeAtomicNCName,
		schemaSimpleTypeAtomicAnyURI, schemaSimpleTypeAtomicID, schemaSimpleTypeAtomicNegativeInteger,
		schemaSimpleTypeAtomicPositiveInteger, schemaSimpleTypeAtomicNonPositiveInteger,
		schemaSimpleTypeAtomicPrecisionDecimal, schemaSimpleTypeAtomicLong, schemaSimpleTypeAtomicInt,
		schemaSimpleTypeAtomicShort, schemaSimpleTypeAtomicByte, schemaSimpleTypeAtomicUnsignedLong:
		return true
	case schemaSimpleTypeAtomicUnknown,
		schemaSimpleTypeAtomicString,
		schemaSimpleTypeAtomicNMTOKEN,
		schemaSimpleTypeAtomicNonNegativeInteger,
		schemaSimpleTypeAtomicQName:
		return false
	default:
		return false
	}
}

func schemaGlobalQNameAttributeTypeSupported(reference schemaSimpleTypeReferenceComponent) bool {
	if reference.variety != SimpleTypeVarietyAtomicRestriction || reference.atomicKind != schemaSimpleTypeAtomicQName {
		return false
	}
	_, ok := reference.facets.(schemaAtomicFacetVariant)
	return ok
}

//nolint:gocognit // Walk resolved list and union members in their lexical order.
func schemaInlineAttributeUnsupportedMember(reference schemaSimpleTypeReferenceComponent, resolver *schemaSimpleTypeResolver, version XSDVersion, top bool) (Loc, error) {
	switch reference.variety {
	case SimpleTypeVarietyAtomicRestriction:
		if !top && reference.atomicKind == schemaSimpleTypeAtomicNormalizedString {
			return reference.loc, nil
		}
		if schemaAttributeTypeReferenceSupported(reference) || !top && reference.atomicKind == schemaSimpleTypeAtomicString {
			return Loc{}, nil
		}
		return reference.loc, nil
	case SimpleTypeVarietyList:
		item, err := schemaInlineAttributeListItem(reference, resolver, version)
		if err != nil {
			return Loc{}, err
		}
		return schemaInlineAttributeUnsupportedMember(item, resolver, version, false)
	case SimpleTypeVarietyUnion:
		members, err := resolver.simpleTypeUnionMembers(reference, version)
		if err != nil {
			return Loc{}, err
		}
		for _, member := range members {
			loc, err := schemaInlineAttributeUnsupportedMember(member, resolver, version, false)
			if err != nil || !loc.IsZero() {
				return loc, err
			}
		}
		return Loc{}, nil
	default:
		return reference.loc, nil
	}
}

func schemaInlineAttributeListItem(reference schemaSimpleTypeReferenceComponent, resolver *schemaSimpleTypeResolver, version XSDVersion) (schemaSimpleTypeReferenceComponent, error) {
	if reference.kind == SimpleTypeReferenceAnonymous && reference.anonymous != nil && reference.anonymous.hasItemType {
		return reference.anonymous.itemType, nil
	}
	if reference.kind == SimpleTypeReferenceNamed && reference.hasID {
		for index, record := range resolver.records {
			if record.id != reference.id {
				continue
			}
			result, err := resolver.resolve(index, version)
			if err != nil {
				return schemaSimpleTypeReferenceComponent{}, err
			}
			if result.hasItemType {
				return result.itemType, nil
			}
			break
		}
	}
	return schemaSimpleTypeReferenceComponent{}, newSchemaBridgeInvariant(reference.loc, "inline attribute list has no resolved item type")
}

func reframeSchemaAttributeReferenceError(input *schemaAttributeInput, err error, version XSDVersion) error {
	var diagnostic Diagnostic
	if !errors.As(err, &diagnostic) {
		return err
	}
	if errors.Is(err, errSchemaSimpleTypeBaseUnresolved) {
		attributeErr := unresolvedSchemaAttributeTypeWithCause(
			input,
			version,
			errors.Join(errSchemaAttributeTypeUnresolved, err),
		)
		return attributeErr
	}
	if errors.Is(err, errSchemaSimpleTypeBaseWrongKind) {
		attributeErr := wrongKindSchemaAttributeTypeWithCause(
			input,
			diagnostic.Related(),
			version,
			errors.Join(errSchemaAttributeTypeWrongKind, err),
		)
		return attributeErr
	}
	if errors.Is(err, errSchemaSimpleTypeBaseAmbiguous) {
		attributeErr := ambiguousSchemaAttributeTypeWithCause(
			input,
			diagnostic.Related(),
			version,
			errors.Join(errSchemaAttributeTypeAmbiguous, err),
		)
		return attributeErr
	}
	return err
}

func unresolvedSchemaAttributeTypeWithCause(input *schemaAttributeInput, version XSDVersion, cause error) error {
	return newSchemaAttributeTypeDiagnostic(
		diagnosticSchemaAttributeTypeUnresolvedCode,
		input.typeLoc,
		fmt.Sprintf("attribute type %q cannot be resolved", input.declaredType),
		nil,
		version,
		cause,
	)
}

func wrongKindSchemaAttributeTypeWithCause(input *schemaAttributeInput, related []Loc, version XSDVersion, cause error) error {
	return newSchemaAttributeTypeDiagnostic(
		diagnosticSchemaAttributeTypeWrongKindCode,
		input.typeLoc,
		fmt.Sprintf("attribute type %q does not name a simple type", input.declaredType),
		related,
		version,
		cause,
	)
}

func ambiguousSchemaAttributeTypeWithCause(input *schemaAttributeInput, related []Loc, version XSDVersion, cause error) error {
	return newSchemaAttributeTypeDiagnostic(
		diagnosticSchemaAttributeTypeAmbiguousCode,
		input.typeLoc,
		fmt.Sprintf("attribute type %q is ambiguous", input.declaredType),
		related,
		version,
		cause,
	)
}

func unsupportedSchemaAttributeType(input *schemaAttributeInput, version XSDVersion, message string) Diagnostic {
	feature, ok := LookupUnsupportedFeature(FeatureSchemaSyntax)
	if !ok {
		return newDiagnostic(
			FailureInternal,
			diagnosticUnregisteredFeatureCode,
			input.typeLoc,
			"schema syntax feature is not registered",
			fmt.Errorf("%w: %q", errSchemaAttributeTypeUnsupported, input.declaredType),
		)
	}
	diagnostic := newUnsupportedForVersionWithCause(
		feature,
		UnsupportedSchemaSyntaxCode,
		input.typeLoc,
		message,
		version,
		fmt.Errorf("%w: %q", errSchemaAttributeTypeUnsupported, input.declaredType),
	)
	if diagnostic.Class() == FailureUnsupported {
		diagnostic.specRef = schemaAttributeTypeSpecRef(version)
	}
	return diagnostic
}

func unsupportedSchemaAttributeValueConstraint(input *schemaAttributeInput, version XSDVersion, message string) Diagnostic {
	if input == nil || input.valueConstraint == nil {
		return newDiagnostic(
			FailureInternal,
			diagnosticSchemaBridgeInvariantCode,
			Loc{},
			"attribute value constraint is missing its syntax input",
			errSchemaAttributeValueConstraintUnsupported,
		)
	}
	feature, ok := LookupUnsupportedFeature(FeatureSchemaSyntax)
	if !ok {
		return newDiagnostic(
			FailureInternal,
			diagnosticUnregisteredFeatureCode,
			input.valueConstraint.loc,
			"schema syntax feature is not registered",
			errSchemaAttributeValueConstraintUnsupported,
		)
	}
	diagnostic := newUnsupportedForVersionWithCause(
		feature,
		UnsupportedSchemaSyntaxCode,
		input.valueConstraint.loc,
		message,
		version,
		errSchemaAttributeValueConstraintUnsupported,
	)
	if diagnostic.Class() == FailureUnsupported {
		diagnostic.specRef = schemaAttributeValueConstraintSpecRef(version)
	}
	return diagnostic
}

func invalidSchemaAttributeValueConstraint(input *schemaAttributeValueConstraintInput, version XSDVersion, cause error) error {
	if input == nil {
		return newSchemaBridgeInvariant(Loc{}, "attribute value constraint validation has no input")
	}
	var diagnostic Diagnostic
	if !errors.As(cause, &diagnostic) {
		return newDiagnostic(
			FailureInternal,
			diagnosticSchemaBridgeInvariantCode,
			input.loc,
			"attribute value constraint validation returned an unlocated error",
			errors.Join(errSchemaAttributeValueConstraintInvalid, cause),
		)
	}
	if diagnostic.Class() != FailureInvalid {
		return newDiagnostic(
			FailureInternal,
			diagnosticSchemaBridgeInvariantCode,
			input.loc,
			"attribute value constraint validation returned a non-invalid diagnostic",
			errors.Join(errSchemaAttributeValueConstraintInvalid, cause),
		)
	}
	return Diagnostic{
		class:   FailureInvalid,
		code:    diagnosticSchemaAttributeValueConstraintCode,
		loc:     input.loc,
		message: fmt.Sprintf("global attribute %s value constraint is invalid", input.kind),
		related: diagnostic.Related(),
		specRef: schemaAttributeValueSpecRef(version),
		cause:   errors.Join(errSchemaAttributeValueConstraintInvalid, cause),
	}
}

func invalidSchemaAttributeValueConstraintConflict(loc, related Loc, kind string, version XSDVersion) Diagnostic {
	diagnostic := newSchemaCompositionDiagnostic(loc, fmt.Sprintf("global %s cannot specify both default and fixed", kind))
	diagnostic.related = []Loc{related}
	diagnostic.specRef = schemaAttributeValueConstraintSpecRef(version)
	diagnostic.cause = errSchemaAttributeValueConstraintConflict
	return diagnostic
}

func newSchemaAttributeTypeDiagnostic(code string, loc Loc, message string, related []Loc, version XSDVersion, cause error) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    code,
		loc:     loc,
		message: message,
		related: append([]Loc(nil), related...),
		specRef: schemaAttributeTypeSpecRef(version),
		cause:   cause,
	}
}

func schemaAttributeTypeSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaAttributeTypeXSD10SpecRef
	}
	return schemaAttributeTypeXSD11SpecRef
}

func schemaAttributeUseSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaAttributeUseXSD10SpecRef
	}
	return schemaAttributeUseXSD11SpecRef
}

// reframeSchemaLocalPrecisionDecimal preserves the XSD 1.0 policy failure
// while moving it to the local type expression that selected the named type.
func reframeSchemaLocalPrecisionDecimal(records []schemaComponentRecord, byName map[QName][]int, err error, version XSDVersion) error {
	if version != XSDVersion10 || !errors.Is(err, errSchemaPrecisionDecimalVersion) {
		return nil
	}
	var precisionDiagnostic Diagnostic
	if !errors.As(err, &precisionDiagnostic) {
		return nil
	}
	name, typeLoc, graphLocations, ok := schemaLocalPrecisionDecimalUse(records, byName, precisionDiagnostic.Loc())
	if !ok {
		return nil
	}
	diagnostic := precisionDecimalSchemaVersionDiagnosticWithCause(typeLoc, name, err)
	related := make([]Loc, 0, len(precisionDiagnostic.Related())+len(graphLocations)+1)
	related = appendSchemaRelatedLocation(related, precisionDiagnostic.Loc(), typeLoc)
	for _, relatedLoc := range precisionDiagnostic.Related() {
		related = appendSchemaRelatedLocation(related, relatedLoc, typeLoc)
	}
	for _, graphLoc := range graphLocations {
		related = appendSchemaRelatedLocation(related, graphLoc, typeLoc)
	}
	diagnostic.related = related
	return diagnostic
}

func schemaLocalPrecisionDecimalUse(records []schemaComponentRecord, byName map[QName][]int, precisionLoc Loc) (QName, Loc, []Loc, bool) {
	for _, record := range records {
		body := record.complexTypeBody()
		for _, input := range schemaComplexTypeAttributeUseInputs(body) {
			name, typeLoc, graphLocations, matches := schemaPrecisionDecimalUseMatches(input.declaredType, input.typeLoc, input.reference, input.inlineSimple, records, byName, precisionLoc)
			if matches {
				return name, typeLoc, graphLocations, true
			}
		}
		simpleContent, ok := body.(*schemaComplexTypeSimpleContentBodyInput)
		if !ok || simpleContent == nil {
			continue
		}
		name, typeLoc, graphLocations, matches := schemaPrecisionDecimalUseMatches(simpleContent.base.name, simpleContent.base.loc, nil, nil, records, byName, precisionLoc)
		if matches {
			return name, typeLoc, graphLocations, true
		}
	}
	return QName{}, Loc{}, nil, false
}

func schemaPrecisionDecimalUseMatches(name QName, typeLoc Loc, reference *schemaAttributeReferenceInput, inlineSimple *schemaSimpleTypeInput, records []schemaComponentRecord, byName map[QName][]int, precisionLoc Loc) (QName, Loc, []Loc, bool) {
	if reference != nil {
		return QName{}, Loc{}, nil, false
	}
	if inlineSimple != nil {
		graphLocations := make([]Loc, 0, 4)
		collectSchemaSimpleTypeInputGraphLocations(
			inlineSimple,
			records,
			byName,
			typeLoc,
			&graphLocations,
			make([]uint8, len(records)),
			make(map[*schemaSimpleTypeInput]struct{}),
		)
		if !schemaLocationListContains(graphLocations, precisionLoc) {
			return QName{}, Loc{}, nil, false
		}
		precisionName, ok := schemaSimpleTypeInputReferenceAtLocation(inlineSimple, precisionLoc, make(map[*schemaSimpleTypeInput]struct{}))
		if !ok {
			precisionName, _ = schemaSimpleTypeInputFirstQName(inlineSimple, make(map[*schemaSimpleTypeInput]struct{}))
		}
		return precisionName, typeLoc, graphLocations, true
	}
	if name.IsZero() || name.Namespace() == xsdNamespaceURI {
		return QName{}, Loc{}, nil, false
	}
	candidates := schemaSimpleTypeRecordIndices(name, records, byName)
	if len(candidates) != 1 {
		return QName{}, Loc{}, nil, false
	}
	graphLocations := make([]Loc, 0, 4)
	collectSchemaSimpleTypeGraphLocations(candidates[0], records, byName, typeLoc, &graphLocations, make([]uint8, len(records)))
	if !schemaLocationListContains(graphLocations, precisionLoc) {
		return QName{}, Loc{}, nil, false
	}
	return name, typeLoc, graphLocations, true
}

func schemaAttributeValueConstraintSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaAttributeValueConstraintXSD10SpecRef
	}
	return schemaAttributeValueConstraintXSD11SpecRef
}

func schemaAttributeValueSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaAttributeValueXSD10SpecRef
	}
	return schemaAttributeValueXSD11SpecRef
}

// reframeSchemaAttributeTypeCycle retains the shared simple-type cycle cause
// while making an attribute's type expression the useful primary context.
func reframeSchemaAttributeTypeCycle(records []schemaComponentRecord, byName map[QName][]int, err error, version XSDVersion) error {
	if !errors.Is(err, errSchemaSimpleTypeBaseCycle) {
		return nil
	}
	var cycleDiagnostic Diagnostic
	if !errors.As(err, &cycleDiagnostic) {
		return nil
	}
	for _, record := range records {
		if diagnostic, ok := reframeSchemaAttributeTypeCycleForRecord(record, records, byName, cycleDiagnostic, err, version); ok {
			return diagnostic
		}
	}
	return nil
}

func reframeSchemaAttributeTypeCycleForRecord(
	record schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	cycleDiagnostic Diagnostic,
	err error,
	version XSDVersion,
) (Diagnostic, bool) {
	if record.attribute != nil {
		input := schemaAttributeUseInput{
			loc:          record.loc,
			declaredType: record.attribute.declaredType,
			typeLoc:      record.attribute.typeLoc,
			inlineSimple: record.attribute.inlineSimpleType,
		}
		if diagnostic, ok := reframeSchemaAttributeTypeCycleForUse(input, records, byName, cycleDiagnostic, err, version); ok {
			return diagnostic, true
		}
	}
	for _, input := range schemaComplexTypeAttributeUseInputs(record.complexTypeBody()) {
		if input.reference != nil {
			continue
		}
		if diagnostic, ok := reframeSchemaAttributeTypeCycleForUse(input, records, byName, cycleDiagnostic, err, version); ok {
			return diagnostic, true
		}
	}
	return Diagnostic{}, false
}

func reframeSchemaAttributeTypeCycleForUse(
	input schemaAttributeUseInput,
	records []schemaComponentRecord,
	byName map[QName][]int,
	cycleDiagnostic Diagnostic,
	err error,
	version XSDVersion,
) (Diagnostic, bool) {
	if input.inlineSimple != nil {
		return reframeSchemaInlineAttributeTypeCycle(input, records, byName, cycleDiagnostic, err, version)
	}
	name := input.declaredType
	if name.IsZero() || name.Namespace() == xsdNamespaceURI {
		return Diagnostic{}, false
	}
	candidates := schemaSimpleTypeRecordIndices(name, records, byName)
	if len(candidates) != 1 {
		return Diagnostic{}, false
	}
	graphLocations := make([]Loc, 0, 4)
	collectSchemaSimpleTypeGraphLocations(candidates[0], records, byName, input.typeLoc, &graphLocations, make([]uint8, len(records)))
	if !schemaLocationListContains(graphLocations, cycleDiagnostic.Loc()) {
		return Diagnostic{}, false
	}
	related := make([]Loc, 0, len(cycleDiagnostic.Related())+len(graphLocations)+2)
	related = appendSchemaRelatedLocation(related, input.loc, input.typeLoc)
	related = appendSchemaRelatedLocation(related, cycleDiagnostic.Loc(), input.typeLoc)
	for _, relatedLoc := range cycleDiagnostic.Related() {
		related = appendSchemaRelatedLocation(related, relatedLoc, input.typeLoc)
	}
	for _, graphLoc := range graphLocations {
		related = appendSchemaRelatedLocation(related, graphLoc, input.typeLoc)
	}
	return newSchemaAttributeTypeDiagnostic(
		diagnosticSchemaAttributeTypeCycleCode,
		input.typeLoc,
		fmt.Sprintf("attribute type %q resolves through cyclic simple type definitions", name),
		related,
		version,
		err,
	), true
}

func reframeSchemaInlineAttributeTypeCycle(
	input schemaAttributeUseInput,
	records []schemaComponentRecord,
	byName map[QName][]int,
	cycleDiagnostic Diagnostic,
	err error,
	version XSDVersion,
) (Diagnostic, bool) {
	graphLocations := make([]Loc, 0, 4)
	collectSchemaSimpleTypeInputGraphLocations(
		input.inlineSimple,
		records,
		byName,
		input.typeLoc,
		&graphLocations,
		make([]uint8, len(records)),
		make(map[*schemaSimpleTypeInput]struct{}),
	)
	if !schemaLocationListContains(graphLocations, cycleDiagnostic.Loc()) {
		return Diagnostic{}, false
	}
	related := make([]Loc, 0, len(cycleDiagnostic.Related())+len(graphLocations)+2)
	related = appendSchemaRelatedLocation(related, input.loc, input.typeLoc)
	related = appendSchemaRelatedLocation(related, cycleDiagnostic.Loc(), input.typeLoc)
	for _, relatedLoc := range cycleDiagnostic.Related() {
		related = appendSchemaRelatedLocation(related, relatedLoc, input.typeLoc)
	}
	for _, graphLoc := range graphLocations {
		related = appendSchemaRelatedLocation(related, graphLoc, input.typeLoc)
	}
	name := input.declaredType
	if name.IsZero() {
		name, _ = schemaSimpleTypeInputFirstQName(input.inlineSimple, make(map[*schemaSimpleTypeInput]struct{}))
	}
	return newSchemaAttributeTypeDiagnostic(
		diagnosticSchemaAttributeTypeCycleCode,
		input.typeLoc,
		fmt.Sprintf("attribute type %q resolves through cyclic simple type definitions", name),
		related,
		version,
		err,
	), true
}

func (record schemaComponentRecord) complexTypeBody() schemaComplexTypeBodyInput {
	if record.complexType != nil {
		return record.complexType.body
	}
	if record.element != nil && record.element.inlineComplexType != nil {
		return record.element.inlineComplexType.body
	}
	return nil
}

func reframeSchemaSimpleContentBaseCycle(records []schemaComponentRecord, byName map[QName][]int, err error, version XSDVersion) error {
	if !errors.Is(err, errSchemaSimpleTypeBaseCycle) {
		return nil
	}
	var cycleDiagnostic Diagnostic
	if !errors.As(err, &cycleDiagnostic) {
		return nil
	}
	for _, record := range records {
		body, ok := record.complexTypeBody().(*schemaComplexTypeSimpleContentBodyInput)
		if !ok || body == nil || body.base.name.IsZero() || body.base.name.Namespace() == xsdNamespaceURI {
			continue
		}
		candidates := schemaSimpleTypeRecordIndices(body.base.name, records, byName)
		if len(candidates) != 1 {
			continue
		}
		graphLocations := make([]Loc, 0, 4)
		collectSchemaSimpleTypeGraphLocations(candidates[0], records, byName, body.base.loc, &graphLocations, make([]uint8, len(records)))
		if !schemaLocationListContains(graphLocations, cycleDiagnostic.Loc()) {
			continue
		}
		related := make([]Loc, 0, len(cycleDiagnostic.Related())+len(graphLocations)+2)
		related = appendSchemaRelatedLocation(related, record.loc, body.base.loc)
		related = appendSchemaRelatedLocation(related, cycleDiagnostic.Loc(), body.base.loc)
		for _, relatedLoc := range cycleDiagnostic.Related() {
			related = appendSchemaRelatedLocation(related, relatedLoc, body.base.loc)
		}
		for _, graphLoc := range graphLocations {
			related = appendSchemaRelatedLocation(related, graphLoc, body.base.loc)
		}
		return newSchemaSimpleContentBaseDiagnostic(
			diagnosticSchemaSimpleContentBaseUnresolvedCode,
			body.base.loc,
			fmt.Sprintf("simpleContent base %q resolves through cyclic simple type definitions", body.base.name),
			related,
			version,
			errors.Join(err, errSchemaSimpleContentBaseUnresolved),
		)
	}
	return nil
}

func schemaLocationListContains(locations []Loc, wanted Loc) bool {
	for _, loc := range locations {
		if loc == wanted {
			return true
		}
	}
	return false
}

func schemaSimpleTypeRecordIndices(name QName, records []schemaComponentRecord, byName map[QName][]int) []int {
	candidates := byName[name]
	indices := make([]int, 0, len(candidates))
	for _, candidate := range candidates {
		if records[candidate].kind == ComponentKindSimpleTypeDefinition {
			indices = append(indices, candidate)
		}
	}
	return indices
}

func collectSchemaSimpleTypeGraphLocations(
	index int,
	records []schemaComponentRecord,
	byName map[QName][]int,
	primary Loc,
	related *[]Loc,
	states []uint8,
) {
	if index < 0 || index >= len(records) || records[index].simpleType == nil || states[index] != 0 {
		return
	}
	states[index] = 1
	*related = appendSchemaRelatedLocation(*related, records[index].loc, primary)
	input := records[index].simpleType
	for _, reference := range schemaSimpleTypeReferences(input) {
		*related = appendSchemaRelatedLocation(*related, reference.loc, primary)
		if reference.kind != schemaSimpleTypeQNameReferenceInput || reference.name.Namespace() == xsdNamespaceURI {
			continue
		}
		for _, dependency := range schemaSimpleTypeRecordIndices(reference.name, records, byName) {
			collectSchemaSimpleTypeGraphLocations(dependency, records, byName, primary, related, states)
		}
	}
	states[index] = 2
}

func collectSchemaSimpleTypeInputGraphLocations(
	input *schemaSimpleTypeInput,
	records []schemaComponentRecord,
	byName map[QName][]int,
	primary Loc,
	related *[]Loc,
	recordStates []uint8,
	inputStates map[*schemaSimpleTypeInput]struct{},
) {
	if input == nil {
		return
	}
	if _, seen := inputStates[input]; seen {
		return
	}
	inputStates[input] = struct{}{}
	*related = appendSchemaRelatedLocation(*related, input.loc, primary)
	for _, reference := range schemaSimpleTypeReferences(input) {
		*related = appendSchemaRelatedLocation(*related, reference.loc, primary)
		if reference.kind == schemaSimpleTypeAnonymousReferenceInput {
			collectSchemaSimpleTypeInputGraphLocations(
				reference.anonymous,
				records,
				byName,
				primary,
				related,
				recordStates,
				inputStates,
			)
			continue
		}
		if reference.kind != schemaSimpleTypeQNameReferenceInput || reference.name.Namespace() == xsdNamespaceURI {
			continue
		}
		for _, dependency := range schemaSimpleTypeRecordIndices(reference.name, records, byName) {
			collectSchemaSimpleTypeGraphLocations(dependency, records, byName, primary, related, recordStates)
		}
	}
}

func schemaSimpleTypeInputReferenceAtLocation(input *schemaSimpleTypeInput, wanted Loc, seen map[*schemaSimpleTypeInput]struct{}) (QName, bool) {
	if input == nil {
		return QName{}, false
	}
	if _, ok := seen[input]; ok {
		return QName{}, false
	}
	seen[input] = struct{}{}
	for _, reference := range schemaSimpleTypeReferences(input) {
		if reference.kind == schemaSimpleTypeQNameReferenceInput && reference.loc == wanted {
			return reference.name, true
		}
		if reference.kind != schemaSimpleTypeAnonymousReferenceInput {
			continue
		}
		if name, ok := schemaSimpleTypeInputReferenceAtLocation(reference.anonymous, wanted, seen); ok {
			return name, true
		}
	}
	return QName{}, false
}

func schemaSimpleTypeInputFirstQName(input *schemaSimpleTypeInput, seen map[*schemaSimpleTypeInput]struct{}) (QName, bool) {
	if input == nil {
		return QName{}, false
	}
	if _, ok := seen[input]; ok {
		return QName{}, false
	}
	seen[input] = struct{}{}
	for _, reference := range schemaSimpleTypeReferences(input) {
		if reference.kind == schemaSimpleTypeQNameReferenceInput && !reference.name.IsZero() {
			return reference.name, true
		}
		if reference.kind != schemaSimpleTypeAnonymousReferenceInput {
			continue
		}
		if name, ok := schemaSimpleTypeInputFirstQName(reference.anonymous, seen); ok {
			return name, true
		}
	}
	return QName{}, false
}

func schemaSimpleTypeReferences(input *schemaSimpleTypeInput) []schemaSimpleTypeReferenceInput {
	if input == nil {
		return nil
	}
	model := input.model
	if model == nil && !input.base.IsZero() {
		return []schemaSimpleTypeReferenceInput{{
			kind: schemaSimpleTypeQNameReferenceInput,
			name: input.base,
			loc:  input.baseLoc,
		}}
	}
	if model == nil {
		return nil
	}
	switch typed := model.(type) {
	case *schemaSimpleTypeRestrictionModelInput:
		if typed == nil {
			return nil
		}
		return []schemaSimpleTypeReferenceInput{typed.base}
	case *schemaSimpleTypeListModelInput:
		if typed == nil {
			return nil
		}
		return []schemaSimpleTypeReferenceInput{typed.itemType}
	case *schemaSimpleTypeUnionModelInput:
		if typed == nil {
			return nil
		}
		return append([]schemaSimpleTypeReferenceInput(nil), typed.members...)
	default:
		return nil
	}
}

func appendSchemaRelatedLocation(related []Loc, candidate, primary Loc) []Loc {
	if candidate.IsZero() || candidate == primary {
		return related
	}
	for _, existing := range related {
		if existing == candidate {
			return related
		}
	}
	return append(related, candidate)
}

type schemaElementTypeResult struct {
	present           bool
	untyped           bool
	declaredType      QName
	typeID            ComponentID
	hasTypeID         bool
	typeReference     schemaSimpleTypeReferenceComponent
	hasTypeReference  bool
	abstract          bool
	abstractLoc       Loc
	nillable          bool
	nillableLoc       Loc
	block             schemaBlockPolicy
	substitutionGroup []schemaElementSubstitutionGroup
}

func resolvedSchemaElementTypeResult(input *schemaElementInput, typeID ComponentID, hasTypeID bool) schemaElementTypeResult {
	return schemaElementTypeResult{
		present:      true,
		declaredType: input.declaredType,
		typeID:       typeID,
		hasTypeID:    hasTypeID,
		abstract:     input.abstract,
		abstractLoc:  input.abstractLoc,
		nillable:     input.nillable,
		nillableLoc:  input.nillableLoc,
		block:        input.block,
	}
}

func resolvedSchemaElementTypeResultWithReference(
	input *schemaElementInput,
	typeID ComponentID,
	hasTypeID bool,
	reference schemaSimpleTypeReferenceComponent,
) schemaElementTypeResult {
	result := resolvedSchemaElementTypeResult(input, typeID, hasTypeID)
	result.typeReference = reference
	result.hasTypeReference = true
	return result
}

func schemaNamedSimpleTypeReferenceFromResult(
	input *schemaElementInput,
	typeID ComponentID,
	result schemaSimpleTypeResult,
) schemaSimpleTypeReferenceComponent {
	return schemaSimpleTypeReferenceComponent{
		kind:       SimpleTypeReferenceNamed,
		name:       input.declaredType,
		loc:        input.typeLoc,
		id:         typeID,
		hasID:      true,
		variety:    result.variety,
		varietyLoc: result.varietyLoc,
		atomicKind: result.atomicKind,
		facets:     result.facets,
	}
}

func resolvedAnonymousSchemaSimpleTypeReference(
	input *schemaElementInput,
	result schemaSimpleTypeResult,
) (schemaSimpleTypeReferenceComponent, error) {
	if input == nil || input.inlineSimpleType == nil {
		return schemaSimpleTypeReferenceComponent{}, newSchemaBridgeInvariant(Loc{}, "anonymous simple type reference has no input")
	}
	if !result.hasNodeID || result.nodeID.IsZero() {
		return schemaSimpleTypeReferenceComponent{}, newSchemaBridgeInvariant(
			input.typeLoc,
			"anonymous simple type reference has no allocated model identity",
		)
	}
	return schemaSimpleTypeReferenceComponent{
		kind:           SimpleTypeReferenceAnonymous,
		loc:            input.typeLoc,
		anonymousID:    result.nodeID,
		hasAnonymousID: true,
		anonymous:      schemaSimpleTypeComponentFromResult(result, true),
		variety:        result.variety,
		varietyLoc:     result.varietyLoc,
		atomicKind:     result.atomicKind,
		facets:         result.facets,
	}, nil
}

type schemaScalarTypeScope uint8

const (
	schemaScalarTypeGlobalElement schemaScalarTypeScope = iota + 1
	schemaScalarTypeLocalParticle
	schemaScalarTypeLocalDirectAll
)

func (scope schemaScalarTypeScope) isLocalParticle() bool {
	return scope == schemaScalarTypeLocalParticle || scope == schemaScalarTypeLocalDirectAll
}

func (scope schemaScalarTypeScope) allowsBoolean() bool {
	return scope == schemaScalarTypeGlobalElement || scope.isLocalParticle()
}

func resolveSchemaElementTypes(
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	complexTypes []schemaComplexTypeResult,
	version XSDVersion,
) ([]schemaElementTypeResult, error) {
	if len(simpleTypes.results) != len(records) || len(complexTypes) != len(records) {
		return nil, newSchemaBridgeInvariant(Loc{}, "element type resolution has incomplete type results")
	}
	results := make([]schemaElementTypeResult, len(records))
	for index, record := range records {
		if record.element == nil {
			continue
		}
		result, err := resolveSchemaElementType(index, record, records, byName, visibleSources, simpleTypes, complexTypes, version)
		if err != nil {
			return nil, err
		}
		results[index] = result
	}
	return results, nil
}

type schemaSubstitutionTypeClass uint8

const (
	schemaSubstitutionTypeUnknown schemaSubstitutionTypeClass = iota
	schemaSubstitutionTypeBoolean
	schemaSubstitutionTypeInteger
	schemaSubstitutionTypeDecimal
	schemaSubstitutionTypePrecisionDecimal
)

type schemaSubstitutionTypeRelation uint8

const (
	schemaSubstitutionTypeRelationUnknown schemaSubstitutionTypeRelation = iota
	schemaSubstitutionTypeRelationValid
	schemaSubstitutionTypeRelationInvalid
)

func resolveSchemaElementSubstitutionGroups(
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	elements []schemaElementTypeResult,
	edges []syntaxDocumentEdge,
	sourceNamespaces map[SourceID]string,
	version XSDVersion,
) ([]schemaElementTypeResult, error) {
	if len(elements) != len(records) || len(simpleTypes.results) != len(records) {
		return nil, newSchemaBridgeInvariant(Loc{}, "substitution-group resolution has incomplete component results")
	}
	results := make([]schemaElementTypeResult, len(elements))
	copy(results, elements)
	for index := range results {
		results[index].substitutionGroup = cloneSchemaElementSubstitutionGroups(elements[index].substitutionGroup)
	}
	for index, record := range records {
		input := record.element
		if input == nil || len(input.substitutionGroup) == 0 {
			continue
		}
		if !results[index].present {
			return nil, newSchemaSubstitutionUnsupported(
				input.substitutionGroup[0].loc,
				"substitutionGroup affiliations for this global element shape are not implemented",
				version,
				errSchemaSubstitutionTypeUnsupported,
			)
		}
		sourceClass, supported := schemaSubstitutionElementTypeClass(record, results[index])
		if !supported {
			return nil, newSchemaSubstitutionUnsupported(
				input.substitutionGroup[0].loc,
				"substitutionGroup affiliations for this global element type are not implemented",
				version,
				errSchemaSubstitutionTypeUnsupported,
			)
		}
		affiliations, err := resolveSchemaElementSubstitutionGroupForInputs(
			index,
			record,
			records,
			byName,
			input.substitutionGroup,
			edges,
			sourceNamespaces,
			visibleSources,
			sourceClass,
			results,
			version,
		)
		if err != nil {
			return nil, err
		}
		results[index].substitutionGroup = affiliations
	}
	if err := rejectSchemaSubstitutionCycles(records, results, version); err != nil {
		return nil, err
	}
	return results, nil
}

func schemaSubstitutionElementTypeClass(record schemaComponentRecord, result schemaElementTypeResult) (schemaSubstitutionTypeClass, bool) {
	if record.element == nil || record.element.inlineSimpleType != nil || !result.present || !result.hasTypeReference {
		return schemaSubstitutionTypeUnknown, false
	}
	return schemaSubstitutionTypeClassFromReference(result.typeReference)
}

func schemaSubstitutionTypeClassFromReference(reference schemaSimpleTypeReferenceComponent) (schemaSubstitutionTypeClass, bool) {
	if schemaSimpleTypeAtomicKindIsUnsupported(reference.atomicKind) {
		return schemaSubstitutionTypeUnknown, false
	}
	switch facets := reference.facets.(type) {
	case schemaBooleanFacetVariant:
		return schemaSubstitutionTypeBoolean, true
	case schemaIntegerFacetVariant:
		return schemaSubstitutionTypeInteger, true
	case schemaDecimalFacetVariant:
		return schemaSubstitutionTypeDecimal, true
	case schemaPrecisionDecimalFacetVariant:
		return schemaSubstitutionTypePrecisionDecimal, true
	case schemaDigitFacetVariant:
		switch facets.value.Kind() {
		case DigitDatatypeInteger:
			return schemaSubstitutionTypeInteger, true
		case DigitDatatypeDecimal:
			return schemaSubstitutionTypeDecimal, true
		default:
			return schemaSubstitutionTypeUnknown, false
		}
	default:
		return schemaSubstitutionTypeUnknown, false
	}
}

// resolveSchemaElementSubstitutionGroup retains the phase-local helper used by
// construction tests. The public discovery path calls the richer input-aware
// variant below after element type resolution has completed.
func resolveSchemaElementSubstitutionGroup(
	sourceIndex int,
	source schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	edges []syntaxDocumentEdge,
	sourceNamespaces map[SourceID]string,
	version XSDVersion,
) ([]schemaElementSubstitutionGroup, error) {
	if source.element == nil {
		return nil, newSchemaBridgeInvariant(source.loc, "substitution-group source has no element input")
	}
	allSources := make([]SourceID, 0, len(records))
	for _, record := range records {
		candidateSource := record.id.Source()
		if sourceIDInList(allSources, candidateSource) {
			continue
		}
		allSources = append(allSources, candidateSource)
	}
	return resolveSchemaElementSubstitutionGroupForInputs(
		sourceIndex,
		source,
		records,
		byName,
		source.element.substitutionGroup,
		edges,
		sourceNamespaces,
		map[SourceID][]SourceID{source.id.Source(): allSources},
		schemaSubstitutionTypeUnknown,
		make([]schemaElementTypeResult, len(records)),
		version,
	)
}

func resolveSchemaElementSubstitutionGroupForInputs(
	sourceIndex int,
	source schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	inputs []schemaElementSubstitutionGroupInput,
	edges []syntaxDocumentEdge,
	sourceNamespaces map[SourceID]string,
	visibleSources map[SourceID][]SourceID,
	sourceClass schemaSubstitutionTypeClass,
	elements []schemaElementTypeResult,
	version XSDVersion,
) ([]schemaElementSubstitutionGroup, error) {
	sourceNamespace, ok := sourceNamespaces[source.id.Source()]
	if !ok {
		return nil, newSchemaBridgeInvariant(source.loc, "substitution-group source has no target namespace")
	}
	seen := make(map[QName]struct{}, len(inputs))
	affiliations := make([]schemaElementSubstitutionGroup, 0, len(inputs))
	for _, input := range inputs {
		if _, duplicate := seen[input.name]; duplicate {
			continue
		}
		seen[input.name] = struct{}{}
		affiliation, err := resolveSchemaElementSubstitutionGroupInput(
			sourceIndex,
			source,
			input,
			records,
			byName,
			edges,
			sourceNamespace,
			visibleSources,
			sourceClass,
			elements,
			version,
		)
		if err != nil {
			return nil, err
		}
		affiliations = append(affiliations, affiliation)
	}
	return affiliations, nil
}

func schemaSubstitutionGroupHeadIndex(
	input schemaElementSubstitutionGroupInput,
	source schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	sourceNamespace string,
	version XSDVersion,
) (int, error) {
	candidates := byName[input.name]
	if len(candidates) == 0 {
		return 0, newSchemaSubstitutionGroupDiagnostic(
			diagnosticSchemaSubstitutionUnresolvedCode,
			input.loc,
			fmt.Sprintf("substitutionGroup head %q cannot be resolved", input.name),
			nil,
			errSchemaSubstitutionUnresolved,
			schemaSubstitutionResolveSpecRef(version),
		)
	}
	elementCandidates := make([]int, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate < 0 || candidate >= len(records) {
			return 0, newSchemaBridgeInvariant(input.loc, "substitution-group head lookup has an invalid record index")
		}
		if records[candidate].kind != ComponentKindElementDeclaration {
			continue
		}
		elementCandidates = append(elementCandidates, candidate)
	}
	if len(elementCandidates) == 0 {
		return 0, newSchemaSubstitutionGroupDiagnostic(
			diagnosticSchemaSubstitutionWrongKindCode,
			input.loc,
			fmt.Sprintf("substitutionGroup head %q is not a global element declaration", input.name),
			schemaComponentLocations(records, candidates),
			errSchemaSubstitutionWrongKind,
			schemaSubstitutionResolveSpecRef(version),
		)
	}
	visibleCandidates, err := schemaElementReferenceVisibleCandidates(elementCandidates, source, records, visibleSources)
	if err != nil {
		return 0, err
	}
	if len(visibleCandidates) == 0 {
		return 0, schemaSubstitutionGroupVisibilityDiagnostic(input, source, sourceNamespace, records, elementCandidates, version)
	}
	if len(visibleCandidates) > 1 {
		return 0, newSchemaSubstitutionGroupDiagnostic(
			diagnosticSchemaSubstitutionAmbiguousCode,
			input.loc,
			fmt.Sprintf("substitutionGroup head %q is ambiguous", input.name),
			schemaComponentLocations(records, visibleCandidates),
			errSchemaSubstitutionAmbiguous,
			schemaSubstitutionResolveSpecRef(version),
		)
	}
	return visibleCandidates[0], nil
}

func schemaSubstitutionGroupVisibilityDiagnostic(
	input schemaElementSubstitutionGroupInput,
	source schemaComponentRecord,
	sourceNamespace string,
	records []schemaComponentRecord,
	elementCandidates []int,
	version XSDVersion,
) error {
	related := schemaComponentLocations(records, elementCandidates)
	if input.name.Namespace() != sourceNamespace {
		return newSchemaSubstitutionGroupDiagnostic(
			diagnosticSchemaSubstitutionImportCode,
			input.loc,
			fmt.Sprintf("substitutionGroup head %q is not visible from schema document %q", input.name, source.id.Source()),
			related,
			errSchemaSubstitutionImport,
			schemaSubstitutionConstraintSpecRef(version),
		)
	}
	return newSchemaSubstitutionGroupDiagnostic(
		diagnosticSchemaSubstitutionUnresolvedCode,
		input.loc,
		fmt.Sprintf("substitutionGroup head %q is not visible from schema document %q", input.name, source.id.Source()),
		related,
		errSchemaSubstitutionUnresolved,
		schemaSubstitutionResolveSpecRef(version),
	)
}

func resolveSchemaElementSubstitutionGroupInput(
	sourceIndex int,
	source schemaComponentRecord,
	input schemaElementSubstitutionGroupInput,
	records []schemaComponentRecord,
	byName map[QName][]int,
	edges []syntaxDocumentEdge,
	sourceNamespace string,
	visibleSources map[SourceID][]SourceID,
	sourceClass schemaSubstitutionTypeClass,
	elements []schemaElementTypeResult,
	version XSDVersion,
) (schemaElementSubstitutionGroup, error) {
	targetIndex, err := schemaSubstitutionGroupHeadIndex(input, source, records, byName, visibleSources, sourceNamespace, version)
	if err != nil {
		return schemaElementSubstitutionGroup{}, err
	}
	if targetIndex == sourceIndex {
		return schemaElementSubstitutionGroup{}, newSchemaSubstitutionGroupDiagnostic(
			diagnosticSchemaSubstitutionSelfCode,
			input.loc,
			fmt.Sprintf("global element %q cannot affiliate with itself", source.name),
			[]Loc{source.loc},
			errSchemaSubstitutionSelf,
			schemaSubstitutionConstraintSpecRef(version),
		)
	}
	if input.name.Namespace() != sourceNamespace && !schemaSubstitutionNamespacePermitted(version, input.name.Namespace()) && !hasDirectSchemaImport(edges, source.id.Source(), input.name.Namespace()) {
		return schemaElementSubstitutionGroup{}, newSchemaSubstitutionGroupDiagnostic(
			diagnosticSchemaSubstitutionImportCode,
			input.loc,
			fmt.Sprintf("substitutionGroup head %q is in a foreign namespace without a direct import", input.name),
			[]Loc{records[targetIndex].loc},
			errSchemaSubstitutionImport,
			schemaSubstitutionConstraintSpecRef(version),
		)
	}
	targetClass, supported := schemaSubstitutionElementTypeClass(records[targetIndex], elements[targetIndex])
	if !supported {
		return schemaElementSubstitutionGroup{}, newSchemaSubstitutionUnsupported(
			input.loc,
			fmt.Sprintf("substitutionGroup head %q has an unsupported or untyped global element shape", input.name),
			version,
			errSchemaSubstitutionTypeUnsupported,
		)
	}
	relation := schemaSubstitutionTypeRelationFor(source, records[targetIndex], sourceClass, targetClass)
	if relation == schemaSubstitutionTypeRelationInvalid {
		return schemaElementSubstitutionGroup{}, newSchemaSubstitutionGroupDiagnostic(
			diagnosticSchemaSubstitutionTypeCode,
			input.loc,
			fmt.Sprintf("substitutionGroup member %q is not derived from head %q", source.name, input.name),
			[]Loc{records[targetIndex].loc},
			errSchemaSubstitutionTypeInvalid,
			schemaSubstitutionConstraintSpecRef(version),
		)
	}
	if relation != schemaSubstitutionTypeRelationValid {
		return schemaElementSubstitutionGroup{}, newSchemaSubstitutionUnsupported(
			input.loc,
			fmt.Sprintf("substitutionGroup type derivation from %q to %q is not implemented", source.element.declaredType, records[targetIndex].element.declaredType),
			version,
			errSchemaSubstitutionTypeUnsupported,
		)
	}
	return schemaElementSubstitutionGroup{
		targetID: records[targetIndex].id,
		loc:      input.loc,
	}, nil
}

func schemaSubstitutionTypeRelationFor(
	source schemaComponentRecord,
	target schemaComponentRecord,
	sourceClass schemaSubstitutionTypeClass,
	targetClass schemaSubstitutionTypeClass,
) schemaSubstitutionTypeRelation {
	if source.element == nil || target.element == nil {
		return schemaSubstitutionTypeRelationUnknown
	}
	sourceType := source.element.declaredType
	targetType := target.element.declaredType
	if sourceType.IsZero() || targetType.IsZero() {
		return schemaSubstitutionTypeRelationUnknown
	}
	if sourceType == targetType {
		return schemaSubstitutionTypeRelationValid
	}
	if relation, handled := schemaSubstitutionBooleanRelation(sourceType, targetType, sourceClass, targetClass); handled {
		return relation
	}
	if relation, handled := schemaSubstitutionSameClassRelation(sourceType, targetType, sourceClass, targetClass); handled {
		return relation
	}
	if relation, handled := schemaSubstitutionNumericRelation(sourceType, targetType, sourceClass, targetClass); handled {
		return relation
	}
	return schemaSubstitutionTypeRelationUnknown
}

func schemaSubstitutionBooleanRelation(
	sourceType QName,
	targetType QName,
	sourceClass schemaSubstitutionTypeClass,
	targetClass schemaSubstitutionTypeClass,
) (schemaSubstitutionTypeRelation, bool) {
	sourceBoolean := sourceClass == schemaSubstitutionTypeBoolean
	targetBoolean := targetClass == schemaSubstitutionTypeBoolean
	if !sourceBoolean && !targetBoolean {
		return schemaSubstitutionTypeRelationUnknown, false
	}
	if sourceBoolean != targetBoolean {
		return schemaSubstitutionTypeRelationInvalid, true
	}
	if sourceType.Namespace() != xsdNamespaceURI && targetType.Namespace() == xsdNamespaceURI {
		return schemaSubstitutionTypeRelationValid, true
	}
	return schemaSubstitutionTypeRelationUnknown, true
}

func schemaSubstitutionSameClassRelation(
	sourceType QName,
	targetType QName,
	sourceClass schemaSubstitutionTypeClass,
	targetClass schemaSubstitutionTypeClass,
) (schemaSubstitutionTypeRelation, bool) {
	if sourceClass != targetClass {
		return schemaSubstitutionTypeRelationUnknown, false
	}
	if sourceType.Namespace() != xsdNamespaceURI && targetType.Namespace() == xsdNamespaceURI {
		return schemaSubstitutionTypeRelationValid, true
	}
	return schemaSubstitutionTypeRelationUnknown, true
}

func schemaSubstitutionNumericRelation(
	sourceType QName,
	targetType QName,
	sourceClass schemaSubstitutionTypeClass,
	targetClass schemaSubstitutionTypeClass,
) (schemaSubstitutionTypeRelation, bool) {
	if sourceClass == schemaSubstitutionTypeInteger && targetClass == schemaSubstitutionTypeDecimal {
		if targetType.Namespace() == xsdNamespaceURI && targetType.Local() == "decimal" {
			return schemaSubstitutionTypeRelationValid, true
		}
		return schemaSubstitutionTypeRelationUnknown, true
	}
	if sourceClass == schemaSubstitutionTypeDecimal && targetClass == schemaSubstitutionTypeInteger {
		if sourceType.Namespace() == xsdNamespaceURI && sourceType.Local() == "decimal" {
			return schemaSubstitutionTypeRelationInvalid, true
		}
		return schemaSubstitutionTypeRelationUnknown, true
	}
	return schemaSubstitutionTypeRelationUnknown, false
}

func schemaSubstitutionNamespacePermitted(version XSDVersion, namespace string) bool {
	if version != XSDVersion11 {
		return false
	}
	return namespace == xsdNamespaceURI || namespace == schemaInstanceNamespaceURI
}

func hasDirectSchemaImport(edges []syntaxDocumentEdge, source SourceID, namespace string) bool {
	for _, edge := range edges {
		if edge.source != source || edge.kind != syntaxReferenceImport {
			continue
		}
		if edge.hasNamespace {
			if edge.namespaceURN == namespace {
				return true
			}
			continue
		}
		if namespace == "" {
			return true
		}
	}
	return false
}

type schemaSubstitutionCycleChecker struct {
	elements  []schemaElementTypeResult
	indices   map[ComponentID]int
	state     []uint8
	pathNodes []int
	pathEdges []schemaElementSubstitutionGroup
	version   XSDVersion
}

func rejectSchemaSubstitutionCycles(records []schemaComponentRecord, elements []schemaElementTypeResult, version XSDVersion) error {
	if len(records) != len(elements) {
		return newSchemaBridgeInvariant(Loc{}, "substitution-group cycle check has incomplete element results")
	}
	indices := make(map[ComponentID]int, len(records))
	for index, record := range records {
		indices[record.id] = index
	}
	checker := schemaSubstitutionCycleChecker{
		elements:  elements,
		indices:   indices,
		state:     make([]uint8, len(records)),
		pathNodes: make([]int, 0),
		pathEdges: make([]schemaElementSubstitutionGroup, 0),
		version:   version,
	}
	for index := range records {
		if checker.state[index] != 0 || len(elements[index].substitutionGroup) == 0 {
			continue
		}
		if err := checker.visit(index); err != nil {
			return err
		}
	}
	return nil
}

func (checker *schemaSubstitutionCycleChecker) visit(index int) error {
	if checker.state[index] == 2 {
		return nil
	}
	checker.state[index] = 1
	checker.pathNodes = append(checker.pathNodes, index)
	if err := checker.visitAffiliations(index); err != nil {
		return err
	}
	checker.pathNodes = checker.pathNodes[:len(checker.pathNodes)-1]
	checker.state[index] = 2
	return nil
}

func (checker *schemaSubstitutionCycleChecker) visitAffiliations(index int) error {
	for _, affiliation := range checker.elements[index].substitutionGroup {
		target, ok := checker.indices[affiliation.targetID]
		if !ok {
			return newSchemaBridgeInvariant(affiliation.loc, "substitution-group target ID is not allocated")
		}
		if checker.state[target] == 1 {
			return checker.cycleDiagnostic(target, affiliation)
		}
		if checker.state[target] != 0 {
			continue
		}
		checker.pathEdges = append(checker.pathEdges, affiliation)
		if err := checker.visit(target); err != nil {
			return err
		}
		checker.pathEdges = checker.pathEdges[:len(checker.pathEdges)-1]
	}
	return nil
}

func (checker *schemaSubstitutionCycleChecker) cycleDiagnostic(target int, affiliation schemaElementSubstitutionGroup) error {
	cycleStart := 0
	for position, node := range checker.pathNodes {
		if node == target {
			cycleStart = position
			break
		}
	}
	related := make([]Loc, 0, len(checker.pathEdges)-cycleStart)
	for _, edge := range checker.pathEdges[cycleStart:] {
		if edge.loc.IsZero() || edge.loc == affiliation.loc {
			continue
		}
		related = append(related, edge.loc)
	}
	return newSchemaSubstitutionGroupDiagnostic(
		diagnosticSchemaSubstitutionCycleCode,
		affiliation.loc,
		"substitutionGroup affiliations form a cycle",
		related,
		errSchemaSubstitutionCycle,
		schemaSubstitutionConstraintSpecRef(checker.version),
	)
}

//nolint:funlen,gocognit // Keep the ordered global element type branches together.
func resolveSchemaElementType(
	index int,
	record schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	complexTypes []schemaComplexTypeResult,
	version XSDVersion,
) (schemaElementTypeResult, error) {
	input := record.element
	if input == nil {
		return schemaElementTypeResult{}, newSchemaBridgeInvariant(record.loc, "element type resolution has no type input")
	}
	if input.untyped {
		if !input.declaredType.IsZero() || !input.typeLoc.IsZero() || input.inlineSimpleType != nil || input.inlineComplexType != nil || len(input.substitutionGroup) != 0 {
			return schemaElementTypeResult{}, newSchemaBridgeInvariant(record.loc, "untyped element input contains authored type facts")
		}
		return schemaElementTypeResult{
			present: true, untyped: true,
			abstract: input.abstract, abstractLoc: input.abstractLoc,
			nillable: input.nillable, nillableLoc: input.nillableLoc,
			block: input.block,
		}, nil
	}
	if input.inlineComplexType != nil {
		if !complexTypes[index].present || !input.inlineComplexType.hasNodeID {
			return schemaElementTypeResult{}, newSchemaBridgeInvariant(input.typeLoc, "inline complex type has no resolved model identity")
		}
		return schemaElementTypeResult{present: true, abstract: input.abstract, abstractLoc: input.abstractLoc, nillable: input.nillable, nillableLoc: input.nillableLoc, block: input.block}, nil
	}
	if input.inlineSimpleType != nil {
		result, ok := simpleTypes.byInput[input.inlineSimpleType]
		if !ok || !result.present {
			return schemaElementTypeResult{}, newSchemaBridgeInvariant(
				input.typeLoc,
				"inline element simple type has no resolved result",
			)
		}
		if err := rejectUnsupportedSchemaSimpleTypeVariety(input, result, version, "for global elements"); err != nil && !schemaPrecisionDecimalListOrUnion(result) {
			return schemaElementTypeResult{}, err
		}
		if !result.hasNodeID || result.nodeID.IsZero() {
			return schemaElementTypeResult{}, newSchemaBridgeInvariant(
				input.typeLoc,
				"inline element simple type has no allocated model identity",
			)
		}
		return schemaElementTypeResult{
			present:     true,
			abstract:    input.abstract,
			abstractLoc: input.abstractLoc,
			nillable:    input.nillable,
			nillableLoc: input.nillableLoc,
			block:       input.block,
			typeReference: schemaSimpleTypeReferenceComponent{
				kind:           SimpleTypeReferenceAnonymous,
				loc:            input.typeLoc,
				anonymousID:    result.nodeID,
				hasAnonymousID: true,
				anonymous:      schemaSimpleTypeComponentFromResult(result, true),
				variety:        result.variety,
				varietyLoc:     result.varietyLoc,
				atomicKind:     result.atomicKind,
				facets:         result.facets,
			},
			hasTypeReference: true,
		}, nil
	}
	if input.declaredType.Namespace() == xsdNamespaceURI {
		return resolveSchemaScalarType(input, records, byName, visibleSources, record.id.Source(), simpleTypes, version, "for global elements", schemaScalarTypeGlobalElement, true, false, false, false)
	}

	candidates := byName[input.declaredType]
	if len(candidates) == 0 {
		return unresolvedSchemaElementType(input, version)
	}
	visibleCandidates, err := schemaVisibleCandidates(candidates, record.id.Source(), records, visibleSources, input.typeLoc)
	if err != nil {
		return schemaElementTypeResult{}, err
	}
	if len(visibleCandidates) == 0 {
		return unresolvedSchemaElementType(input, version)
	}
	typeCandidates := make([]int, 0, len(visibleCandidates))
	for _, candidate := range visibleCandidates {
		kind := records[candidate].kind
		if kind != ComponentKindSimpleTypeDefinition && kind != ComponentKindComplexTypeDefinition {
			continue
		}
		typeCandidates = append(typeCandidates, candidate)
	}
	if len(typeCandidates) > 1 {
		return ambiguousSchemaElementType(input, schemaComponentLocations(records, typeCandidates), version)
	}
	if len(typeCandidates) == 0 {
		return wrongKindSchemaElementType(input, schemaComponentLocations(records, visibleCandidates), version)
	}
	candidate := typeCandidates[0]
	if records[candidate].kind == ComponentKindComplexTypeDefinition {
		if !complexTypes[candidate].present || schemaComplexTypeResultIsEmpty(complexTypes[candidate]) {
			return schemaElementTypeResult{}, newSchemaSyntaxUnsupportedForVersion(
				input.typeLoc,
				fmt.Sprintf("named complex type %q is not implemented for global elements", input.declaredType),
				version,
			)
		}
		return resolvedSchemaElementTypeResult(input, records[candidate].id, true), nil
	}
	if !simpleTypes.results[candidate].present {
		return schemaElementTypeResult{}, newSchemaBridgeInvariant(
			input.typeLoc,
			"element type resolution has an incomplete simple type result",
		)
	}
	if err := rejectUnsupportedSchemaSimpleTypeVariety(input, simpleTypes.results[candidate], version, "for global elements"); err != nil && !schemaPrecisionDecimalListOrUnion(simpleTypes.results[candidate]) {
		return schemaElementTypeResult{}, err
	}
	reference := schemaNamedSimpleTypeReferenceFromResult(input, records[candidate].id, simpleTypes.results[candidate])
	return resolvedSchemaElementTypeResultWithReference(input, records[candidate].id, true, reference), nil
}

func schemaComplexTypeResultIsEmpty(result schemaComplexTypeResult) bool {
	if !result.present || result.body == nil {
		return false
	}
	_, ok := result.body.(*schemaComplexTypeEmptyBodyResult)
	return ok
}

//nolint:gocognit,funlen // Keep anonymous, built-in, and visible named scalar classification together.
func resolveSchemaScalarType(
	input *schemaElementInput,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	referringSource SourceID,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
	complexTargetSuffix string,
	scope schemaScalarTypeScope,
	allowPrecisionDecimal bool,
	allowPrecisionVariety bool,
	allowDirectNamedComplexPositiveOrNonPositiveInteger bool,
	allowDirectNamedComplexNormalizedString bool,
) (schemaElementTypeResult, error) {
	if input.inlineSimpleType != nil {
		result, ok := simpleTypes.byInput[input.inlineSimpleType]
		if !ok || !result.present {
			return schemaElementTypeResult{}, schemaMissingInlineLocalTypeResult(simpleTypes, input)
		}
		if err := rejectUnsupportedSchemaSimpleTypeVariety(input, result, version, complexTargetSuffix); err != nil {
			return schemaElementTypeResult{}, err
		}
		if err := rejectUnsupportedLocalScalarType(input, result, version, complexTargetSuffix, scope, allowPrecisionDecimal, false, false); err != nil {
			return schemaElementTypeResult{}, err
		}
		reference, err := resolvedAnonymousSchemaSimpleTypeReference(input, result)
		if err != nil {
			return schemaElementTypeResult{}, err
		}
		return schemaElementTypeResult{
			present:          true,
			typeReference:    reference,
			hasTypeReference: true,
			abstract:         input.abstract,
			abstractLoc:      input.abstractLoc,
			nillable:         input.nillable,
			nillableLoc:      input.nillableLoc,
			block:            input.block,
		}, nil
	}
	if input.declaredType.Namespace() == xsdNamespaceURI {
		return resolveBuiltinSchemaScalarType(input, version, complexTargetSuffix, scope, allowPrecisionDecimal, allowDirectNamedComplexPositiveOrNonPositiveInteger, allowDirectNamedComplexNormalizedString)
	}

	candidates := byName[input.declaredType]
	if len(candidates) == 0 {
		return unresolvedSchemaElementType(input, version)
	}
	visibleCandidates, err := schemaVisibleCandidates(candidates, referringSource, records, visibleSources, input.typeLoc)
	if err != nil {
		return schemaElementTypeResult{}, err
	}
	if len(visibleCandidates) == 0 {
		return unresolvedSchemaElementType(input, version)
	}
	typeCandidates := make([]int, 0, len(candidates))
	for _, candidate := range visibleCandidates {
		kind := records[candidate].kind
		if kind != ComponentKindSimpleTypeDefinition && kind != ComponentKindComplexTypeDefinition {
			continue
		}
		typeCandidates = append(typeCandidates, candidate)
	}
	if len(typeCandidates) > 1 {
		return ambiguousSchemaElementType(input, schemaComponentLocations(records, typeCandidates), version)
	}
	if len(typeCandidates) == 0 {
		return wrongKindSchemaElementType(input, schemaComponentLocations(records, visibleCandidates), version)
	}
	candidate := typeCandidates[0]
	if records[candidate].kind == ComponentKindComplexTypeDefinition {
		if scope.isLocalParticle() && records[candidate].complexType != nil {
			if _, ok := records[candidate].complexType.body.(*schemaComplexTypeSimpleContentBodyInput); ok {
				return resolvedSchemaElementTypeResult(input, records[candidate].id, true), nil
			}
		}
		return schemaElementTypeResult{}, newSchemaSyntaxUnsupportedForVersion(
			input.typeLoc,
			fmt.Sprintf("named complex type %q is not implemented %s", input.declaredType, complexTargetSuffix),
			version,
		)
	}
	if !simpleTypes.results[candidate].present {
		return schemaElementTypeResult{}, newSchemaBridgeInvariant(
			input.typeLoc,
			"element type resolution has an incomplete simple type result",
		)
	}
	varietyErr := rejectUnsupportedSchemaSimpleTypeVariety(input, simpleTypes.results[candidate], version, complexTargetSuffix)
	if varietyErr != nil {
		if !allowPrecisionVariety || !schemaPrecisionDecimalListOrUnion(simpleTypes.results[candidate]) {
			return schemaElementTypeResult{}, varietyErr
		}
		if scope.isLocalParticle() {
			containsQName, err := schemaSimpleTypeResultContainsQName(simpleTypes.results[candidate], simpleTypes)
			if err != nil {
				return schemaElementTypeResult{}, err
			}
			if containsQName {
				return schemaElementTypeResult{}, unsupportedLocalSchemaScalarType(input, version, complexTargetSuffix)
			}
		}
	}
	if err := rejectUnsupportedLocalScalarType(input, simpleTypes.results[candidate], version, complexTargetSuffix, scope, allowPrecisionDecimal, allowDirectNamedComplexPositiveOrNonPositiveInteger, allowDirectNamedComplexNormalizedString); err != nil {
		return schemaElementTypeResult{}, err
	}
	reference := schemaNamedSimpleTypeReferenceFromResult(input, records[candidate].id, simpleTypes.results[candidate])
	return resolvedSchemaElementTypeResultWithReference(input, records[candidate].id, true, reference), nil
}

func schemaPrecisionDecimalListOrUnion(result schemaSimpleTypeResult) bool {
	if result.variety != SimpleTypeVarietyList && result.variety != SimpleTypeVarietyUnion {
		return false
	}
	if result.hasItemType {
		_, ok := result.itemType.facets.(schemaPrecisionDecimalFacetVariant)
		return ok
	}
	for _, member := range result.memberTypes {
		if _, ok := member.facets.(schemaPrecisionDecimalFacetVariant); ok {
			return true
		}
	}
	return false
}

func schemaSimpleTypeResultContainsQName(result schemaSimpleTypeResult, resolution schemaSimpleTypeResolution) (bool, error) {
	if result.atomicKind == schemaSimpleTypeAtomicQName {
		return true, nil
	}
	walk := schemaQNameContainmentWalk{
		resolution:     resolution,
		namedState:     make(map[ComponentID]schemaSimpleTypeState),
		anonymousState: make(map[*schemaSimpleTypeComponent]schemaSimpleTypeState),
	}
	pending := appendSchemaQNameWalkLinks(nil, result.itemType, result.hasItemType, result.memberTypes)
	for len(pending) != 0 {
		last := len(pending) - 1
		frame := pending[last]
		pending = pending[:last]
		if frame.finish {
			walk.finish(frame.reference)
			continue
		}
		reference := frame.reference
		if reference.atomicKind == schemaSimpleTypeAtomicQName {
			return true, nil
		}
		if reference.variety == SimpleTypeVarietyAtomicRestriction {
			continue
		}
		var err error
		pending, err = walk.appendComposite(pending, reference)
		if err != nil {
			return false, err
		}
	}
	return false, nil
}

type schemaQNameWalkFrame struct {
	reference schemaSimpleTypeReferenceComponent
	finish    bool
}

func appendSchemaQNameWalkLinks(pending []schemaQNameWalkFrame, item schemaSimpleTypeReferenceComponent, hasItem bool, members []schemaSimpleTypeReferenceComponent) []schemaQNameWalkFrame {
	if hasItem {
		return append(pending, schemaQNameWalkFrame{reference: item})
	}
	for index := len(members) - 1; index >= 0; index-- {
		pending = append(pending, schemaQNameWalkFrame{reference: members[index]})
	}
	return pending
}

type schemaQNameContainmentWalk struct {
	resolution     schemaSimpleTypeResolution
	namedIndex     map[ComponentID]int
	namedState     map[ComponentID]schemaSimpleTypeState
	anonymousState map[*schemaSimpleTypeComponent]schemaSimpleTypeState
}

func (walk *schemaQNameContainmentWalk) appendComposite(pending []schemaQNameWalkFrame, reference schemaSimpleTypeReferenceComponent) ([]schemaQNameWalkFrame, error) {
	if reference.kind == SimpleTypeReferenceAnonymous {
		return walk.appendAnonymous(pending, reference)
	}
	if reference.kind != SimpleTypeReferenceNamed || !reference.hasID {
		return nil, newSchemaBridgeInvariant(reference.loc, "composite simple type reference has no named identity")
	}
	return walk.appendNamed(pending, reference)
}

func (walk *schemaQNameContainmentWalk) appendAnonymous(pending []schemaQNameWalkFrame, reference schemaSimpleTypeReferenceComponent) ([]schemaQNameWalkFrame, error) {
	if reference.anonymous == nil {
		return nil, newSchemaBridgeInvariant(reference.loc, "anonymous composite simple type reference has no model")
	}
	switch walk.anonymousState[reference.anonymous] {
	case schemaSimpleTypeResolved:
		return pending, nil
	case schemaSimpleTypeVisiting:
		return nil, newSchemaBridgeInvariant(reference.loc, "anonymous composite simple type reference cycle escaped resolution")
	case schemaSimpleTypeUnvisited:
	default:
		return nil, newSchemaBridgeInvariant(reference.loc, "anonymous composite simple type reference has unknown traversal state")
	}
	walk.anonymousState[reference.anonymous] = schemaSimpleTypeVisiting
	pending = append(pending, schemaQNameWalkFrame{reference: reference, finish: true})
	return appendSchemaQNameWalkLinks(pending, reference.anonymous.itemType, reference.anonymous.hasItemType, reference.anonymous.memberTypes), nil
}

func (walk *schemaQNameContainmentWalk) appendNamed(pending []schemaQNameWalkFrame, reference schemaSimpleTypeReferenceComponent) ([]schemaQNameWalkFrame, error) {
	if walk.resolution.resolver == nil || len(walk.resolution.results) != len(walk.resolution.resolver.records) {
		return nil, newSchemaBridgeInvariant(reference.loc, "simple type reference results are incomplete")
	}
	if walk.namedIndex == nil {
		walk.namedIndex = make(map[ComponentID]int, len(walk.resolution.resolver.records))
		for index, record := range walk.resolution.resolver.records {
			if _, duplicate := walk.namedIndex[record.id]; duplicate {
				return nil, newSchemaBridgeInvariant(reference.loc, "simple type reference identities are duplicated")
			}
			walk.namedIndex[record.id] = index
		}
	}
	index, found := walk.namedIndex[reference.id]
	if !found || !walk.resolution.results[index].present {
		return nil, newSchemaBridgeInvariant(reference.loc, "named composite simple type reference target is missing")
	}
	switch walk.namedState[reference.id] {
	case schemaSimpleTypeResolved:
		return pending, nil
	case schemaSimpleTypeVisiting:
		return nil, newSchemaBridgeInvariant(reference.loc, "named composite simple type reference cycle escaped resolution")
	case schemaSimpleTypeUnvisited:
	default:
		return nil, newSchemaBridgeInvariant(reference.loc, "named composite simple type reference has unknown traversal state")
	}
	walk.namedState[reference.id] = schemaSimpleTypeVisiting
	pending = append(pending, schemaQNameWalkFrame{reference: reference, finish: true})
	result := walk.resolution.results[index]
	return appendSchemaQNameWalkLinks(pending, result.itemType, result.hasItemType, result.memberTypes), nil
}

func (walk *schemaQNameContainmentWalk) finish(reference schemaSimpleTypeReferenceComponent) {
	if reference.kind == SimpleTypeReferenceAnonymous {
		walk.anonymousState[reference.anonymous] = schemaSimpleTypeResolved
		return
	}
	walk.namedState[reference.id] = schemaSimpleTypeResolved
}

func rejectUnsupportedSchemaSimpleTypeVariety(input *schemaElementInput, simpleType schemaSimpleTypeResult, version XSDVersion, context string) error {
	if simpleType.variety == SimpleTypeVarietyAtomicRestriction {
		return nil
	}
	message := fmt.Sprintf("element type %q has simple type variety %q, which is not implemented %s", input.declaredType, simpleType.variety, context)
	if input.declaredType.IsZero() {
		message = fmt.Sprintf("inline element simple type has variety %q, which is not implemented %s", simpleType.variety, context)
	}
	return newSchemaSyntaxUnsupportedForVersion(
		input.typeLoc,
		message,
		version,
	)
}

func resolveBuiltinSchemaScalarType(input *schemaElementInput, version XSDVersion, complexTargetSuffix string, scope schemaScalarTypeScope, allowPrecisionDecimal, allowDirectBuiltinPositiveOrNonPositiveInteger, allowDirectNamedComplexNormalizedString bool) (schemaElementTypeResult, error) {
	switch input.declaredType.Local() {
	case "string", "normalizedString", "token", "NMTOKEN", "language", "NCName", "anyURI", "ID", "QName":
		if !builtinStringSchemaScalarTypeAllowedInScope(input.declaredType.Local(), scope, allowDirectNamedComplexNormalizedString) {
			return schemaElementTypeResult{}, unsupportedLocalSchemaScalarType(input, version, complexTargetSuffix)
		}
	case "integer", "decimal":
	case "int", "short", "byte", "unsignedLong", "negativeInteger", "nonNegativeInteger":
	case "nonPositiveInteger", "positiveInteger":
		if scope != schemaScalarTypeGlobalElement && !allowDirectBuiltinPositiveOrNonPositiveInteger {
			return schemaElementTypeResult{}, unsupportedLocalSchemaScalarType(input, version, complexTargetSuffix)
		}
	case "long":
	case "boolean":
		if !scope.allowsBoolean() {
			return schemaElementTypeResult{}, unsupportedLocalSchemaScalarType(input, version, complexTargetSuffix)
		}
	case "precisionDecimal":
		return resolveBuiltinPrecisionDecimalSchemaScalarType(input, version, allowPrecisionDecimal)
	default:
		return schemaElementTypeResult{}, newSchemaSyntaxUnsupportedForVersion(
			input.typeLoc,
			fmt.Sprintf("element type %q is not implemented", input.declaredType),
			version,
		)
	}
	return resolveBuiltinSchemaScalarTypeReference(input, version)
}

func builtinStringSchemaScalarTypeAllowedInScope(local string, scope schemaScalarTypeScope, allowDirectNamedComplexNormalizedString bool) bool {
	if scope == schemaScalarTypeGlobalElement {
		return true
	}
	if local == "normalizedString" {
		return allowDirectNamedComplexNormalizedString
	}
	if local == "language" || local == "anyURI" {
		return scope == schemaScalarTypeLocalDirectAll
	}
	return local == "string" || local == "token" || local == "NMTOKEN"
}

func resolveBuiltinPrecisionDecimalSchemaScalarType(input *schemaElementInput, version XSDVersion, allowPrecisionDecimal bool) (schemaElementTypeResult, error) {
	if version == XSDVersion10 {
		return schemaElementTypeResult{}, precisionDecimalSchemaVersionDiagnostic(input.typeLoc, input.declaredType)
	}
	if !allowPrecisionDecimal {
		return schemaElementTypeResult{}, unsupportedSequencePrecisionDecimal(input, version)
	}
	return resolveBuiltinSchemaScalarTypeReference(input, version)
}

func resolveBuiltinSchemaScalarTypeReference(input *schemaElementInput, version XSDVersion) (schemaElementTypeResult, error) {
	reference, err := builtinSchemaElementTypeReference(input, version)
	if err != nil {
		return schemaElementTypeResult{}, err
	}
	return schemaElementTypeResult{
		present:          true,
		declaredType:     input.declaredType,
		typeReference:    reference,
		hasTypeReference: true,
		abstract:         input.abstract,
		abstractLoc:      input.abstractLoc,
		nillable:         input.nillable,
		nillableLoc:      input.nillableLoc,
		block:            input.block,
	}, nil
}

func builtinSchemaElementTypeReference(input *schemaElementInput, version XSDVersion) (schemaSimpleTypeReferenceComponent, error) {
	return resolveBuiltinSchemaSimpleTypeReference(schemaSimpleTypeReferenceInput{
		kind: schemaSimpleTypeQNameReferenceInput,
		name: input.declaredType,
		loc:  input.typeLoc,
	}, version)
}

func rejectUnsupportedLocalScalarType(input *schemaElementInput, simpleType schemaSimpleTypeResult, version XSDVersion, complexTargetSuffix string, scope schemaScalarTypeScope, allowPrecisionDecimal, allowDirectNamedComplexPositiveOrNonPositiveInteger, allowDirectNamedComplexNormalizedString bool) error {
	if !scope.isLocalParticle() {
		return nil
	}
	if input.inlineSimpleType != nil && (simpleType.atomicKind == schemaSimpleTypeAtomicString || simpleType.atomicKind == schemaSimpleTypeAtomicToken || simpleType.atomicKind == schemaSimpleTypeAtomicNMTOKEN || simpleType.atomicKind == schemaSimpleTypeAtomicPrecisionDecimal) {
		return unsupportedLocalSchemaScalarType(input, version, complexTargetSuffix)
	}
	switch simpleType.atomicKind {
	case schemaSimpleTypeAtomicString:
		return nil
	case schemaSimpleTypeAtomicNormalizedString:
		if input.inlineSimpleType == nil && allowDirectNamedComplexNormalizedString && simpleType.variety == SimpleTypeVarietyAtomicRestriction {
			return nil
		}
		return unsupportedLocalSchemaScalarType(input, version, complexTargetSuffix)
	case schemaSimpleTypeAtomicLanguage, schemaSimpleTypeAtomicAnyURI:
		return rejectUnsupportedDirectAllAtomicLanguageAnyURI(input, simpleType, scope, version, complexTargetSuffix)
	case schemaSimpleTypeAtomicNCName,
		schemaSimpleTypeAtomicID,
		schemaSimpleTypeAtomicQName:
		return unsupportedLocalSchemaScalarType(input, version, complexTargetSuffix)
	case schemaSimpleTypeAtomicUnknown,
		schemaSimpleTypeAtomicToken,
		schemaSimpleTypeAtomicNMTOKEN,
		schemaSimpleTypeAtomicInteger,
		schemaSimpleTypeAtomicNegativeInteger,
		schemaSimpleTypeAtomicDecimal,
		schemaSimpleTypeAtomicPrecisionDecimal:
		break
	case schemaSimpleTypeAtomicLong, schemaSimpleTypeAtomicInt, schemaSimpleTypeAtomicShort, schemaSimpleTypeAtomicByte, schemaSimpleTypeAtomicUnsignedLong, schemaSimpleTypeAtomicNonNegativeInteger:
		if input.inlineSimpleType == nil {
			break
		}
		return unsupportedLocalSchemaScalarType(input, version, complexTargetSuffix)
	case schemaSimpleTypeAtomicPositiveInteger, schemaSimpleTypeAtomicNonPositiveInteger:
		if input.inlineSimpleType == nil && allowDirectNamedComplexPositiveOrNonPositiveInteger && simpleType.variety == SimpleTypeVarietyAtomicRestriction {
			break
		}
		return unsupportedLocalSchemaScalarType(input, version, complexTargetSuffix)
	}
	if allowPrecisionDecimal {
		return nil
	}
	if _, ok := simpleType.facets.(schemaPrecisionDecimalFacetVariant); !ok {
		return nil
	}
	return unsupportedSequencePrecisionDecimal(input, version)
}

func rejectUnsupportedDirectAllAtomicLanguageAnyURI(input *schemaElementInput, simpleType schemaSimpleTypeResult, scope schemaScalarTypeScope, version XSDVersion, context string) error {
	if input.inlineSimpleType != nil || scope != schemaScalarTypeLocalDirectAll || simpleType.variety != SimpleTypeVarietyAtomicRestriction {
		return unsupportedLocalSchemaScalarType(input, version, context)
	}
	_, ok := simpleType.facets.(schemaAtomicFacetVariant)
	if !ok {
		return unsupportedLocalSchemaScalarType(input, version, context)
	}
	return nil
}

func unsupportedLocalSchemaScalarType(input *schemaElementInput, version XSDVersion, complexTargetSuffix string) Diagnostic {
	if input.declaredType.IsZero() {
		return newSchemaSyntaxUnsupportedForVersion(
			input.typeLoc,
			"inline anonymous simple type is not implemented "+complexTargetSuffix,
			version,
		)
	}
	return newSchemaSyntaxUnsupportedForVersion(
		input.typeLoc,
		fmt.Sprintf("element type %q is not implemented %s", input.declaredType, complexTargetSuffix),
		version,
	)
}

func unsupportedSequencePrecisionDecimal(input *schemaElementInput, version XSDVersion) Diagnostic {
	return newSchemaSyntaxUnsupportedForVersion(
		input.typeLoc,
		fmt.Sprintf("element type %q is not implemented for local sequence elements", input.declaredType),
		version,
	)
}

type schemaComplexTypeResult struct {
	present                 bool
	abstract                bool
	final                   schemaComplexTypeFinalPolicy
	body                    schemaComplexTypeBodyResult
	prohibitedSubstitutions schemaBlockPolicy
}

type schemaComplexTypeBodyResult interface {
	schemaComplexTypeBodyResult()
}

// schemaComplexTypeExcludedGroupBodyResult retains an owner exclusion privately
// while its member, sibling, and derivation dependencies are checked.
type schemaComplexTypeExcludedGroupBodyResult struct {
	pendingUnsupported error
	pendingTerm        int
}

// A pending diagnostic belongs to its authored top-level term or owner tail.
type schemaExcludedParticlePending struct {
	err       error
	termIndex int
}

func (pending *schemaExcludedParticlePending) stage(err error, termIndex int) {
	if pending != nil && pending.err == nil {
		pending.err = err
		pending.termIndex = termIndex
	}
}

func (*schemaComplexTypeExcludedGroupBodyResult) schemaComplexTypeBodyResult() {}

type schemaComplexTypeDirectBodyResult struct {
	particle      Particle
	attributeUses []AttributeUse
	anyAttribute  schemaAnyAttributeResult
}

func (*schemaComplexTypeDirectBodyResult) schemaComplexTypeBodyResult() {}

type schemaComplexTypeEmptyBodyResult struct {
	anyAttribute schemaAnyAttributeResult
}

func (*schemaComplexTypeEmptyBodyResult) schemaComplexTypeBodyResult() {}

type schemaComplexTypeAttributeOnlyBodyResult struct {
	attributeUses []AttributeUse
	anyAttribute  schemaAnyAttributeResult
}

func (*schemaComplexTypeAttributeOnlyBodyResult) schemaComplexTypeBodyResult() {}

type schemaComplexTypeSimpleContentBodyResult struct {
	extension     schemaSimpleContentExtension
	attributeUses []AttributeUse
}

func (*schemaComplexTypeSimpleContentBodyResult) schemaComplexTypeBodyResult() {}

type schemaComplexTypeRestrictionBodyResult struct {
	complexContentLoc Loc
	restrictionLoc    Loc
	base              schemaComplexTypeReferenceComponent
	anyAttribute      schemaAnyAttributeResult
}

func (*schemaComplexTypeRestrictionBodyResult) schemaComplexTypeBodyResult() {}

type schemaComplexTypeExtensionBodyResult struct {
	complexContentLoc Loc
	extensionLoc      Loc
	base              schemaComplexTypeReferenceComponent
	particle          Particle
	attributeUses     []AttributeUse
	anyAttribute      schemaAnyAttributeResult
}

func (*schemaComplexTypeExtensionBodyResult) schemaComplexTypeBodyResult() {}

type schemaComplexTypeGroupedExtensionBodyResult struct {
	complexContentLoc Loc
	extensionLoc      Loc
	base              schemaComplexTypeReferenceComponent
	content           schemaComplexTypeBodyResult
	anyAttribute      schemaAnyAttributeResult
}

func (*schemaComplexTypeGroupedExtensionBodyResult) schemaComplexTypeBodyResult() {}

type schemaAnyAttributeResult struct {
	present             bool
	loc                 Loc
	namespaceConstraint schemaWildcardNamespaceConstraint
	qnameConstraint     schemaWildcardQNameConstraint
	processContents     string
	processContentsLoc  Loc
}

type schemaModelGroupResult struct {
	present  bool
	particle Particle
}

func resolveSchemaGroupedExtensionReferences(
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	version XSDVersion,
) ([]schemaModelGroupResult, error) {
	results := make([]schemaModelGroupResult, len(records))
	for index, record := range records {
		body, ok := record.complexTypeBody().(*schemaComplexTypeGroupedExtensionBodyInput)
		if !ok {
			continue
		}
		if body == nil || body.group == nil {
			return nil, newSchemaBridgeInvariant(record.loc, "grouped extension has no group reference input")
		}
		particle, err := resolveSchemaModelGroupReferenceParticle(body.group, record, records, byName, visibleSources, version)
		if err != nil {
			return nil, err
		}
		results[index] = schemaModelGroupResult{present: true, particle: particle}
	}
	return results, nil
}

func resolveSchemaComplexTypes(
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	finalDefaults map[SourceID]schemaSimpleTypeFinalPolicy,
	attributes []schemaAttributeTypeResult,
	groupedExtensions []schemaModelGroupResult,
	version XSDVersion,
) ([]schemaComplexTypeResult, error) {
	if len(simpleTypes.results) != len(records) || simpleTypes.byInput == nil || len(attributes) != len(records) || len(groupedExtensions) != len(records) {
		return nil, newSchemaBridgeInvariant(Loc{}, "complex type resolution has incomplete simple type results")
	}
	resolver := schemaComplexTypeResolver{
		records:           records,
		byName:            byName,
		visibleSources:    visibleSources,
		simpleTypes:       simpleTypes,
		finalDefaults:     finalDefaults,
		attributes:        attributes,
		groupedExtensions: groupedExtensions,
		version:           version,
		results:           make([]schemaComplexTypeResult, len(records)),
		state:             make([]uint8, len(records)),
		stack:             make([]int, 0),
	}
	for index, record := range records {
		if record.complexType == nil && (record.element == nil || record.element.inlineComplexType == nil) {
			continue
		}
		if err := resolver.resolve(index); err != nil {
			return nil, err
		}
	}
	return resolver.results, nil
}

type schemaComplexTypeResolver struct {
	records           []schemaComponentRecord
	byName            map[QName][]int
	visibleSources    map[SourceID][]SourceID
	simpleTypes       schemaSimpleTypeResolution
	finalDefaults     map[SourceID]schemaSimpleTypeFinalPolicy
	attributes        []schemaAttributeTypeResult
	groupedExtensions []schemaModelGroupResult
	version           XSDVersion
	results           []schemaComplexTypeResult
	state             []uint8
	stack             []int
}

//nolint:gocognit // Keep dependency resolution and the final deferred source gate in one phase.
func (resolver *schemaComplexTypeResolver) resolve(index int) error {
	if index < 0 || index >= len(resolver.records) {
		return newSchemaBridgeInvariant(Loc{}, "complex type resolution has an invalid record index")
	}
	input := resolver.records[index].complexType
	if resolver.records[index].element != nil && resolver.records[index].element.inlineComplexType != nil {
		input = resolver.records[index].element.inlineComplexType
	}
	if input == nil {
		return newSchemaBridgeInvariant(resolver.records[index].loc, "complex type resolution has no input")
	}
	if resolver.state[index] == 2 {
		return nil
	}
	if resolver.state[index] == 1 {
		return resolver.cycleDiagnostic(index, resolver.records[index].loc)
	}
	resolver.state[index] = 1
	resolver.stack = append(resolver.stack, index)
	record := resolver.records[index]
	if input.body == nil {
		return newSchemaBridgeInvariant(record.loc, "complex type resolution has no body input")
	}
	final, err := resolver.effectiveFinalPolicy(record, input)
	if err != nil {
		return err
	}
	body, err := resolver.resolveBody(input.body, index)
	if err != nil {
		return err
	}
	excluded, private := body.(*schemaComplexTypeExcludedGroupBodyResult)
	if loc, modelPresent := schemaDeferredNegativeExtensionWildcard(input.body); !loc.IsZero() {
		unsupported := newSchemaDeferredNegativeExtensionWildcardUnsupported(loc, resolver.version, modelPresent)
		if !private {
			return unsupported
		}
		if excluded.pendingUnsupported == nil {
			excluded.pendingUnsupported = unsupported
			excluded.pendingTerm = schemaComplexTypeBodyTermCount(input.body)
		}
	}
	for _, use := range schemaComplexTypeAttributeUseInputs(input.body) {
		if use.deferredFalseInheritableLoc.IsZero() {
			continue
		}
		if _, grouped := input.body.(*schemaComplexTypeGroupedExtensionBodyInput); grouped && record.element != nil {
			continue
		}
		diagnostic := newSchemaSyntaxUnsupportedForVersion(use.deferredFalseInheritableLoc, "local attribute inheritable is not implemented", resolver.version)
		if _, grouped := input.body.(*schemaComplexTypeGroupedExtensionBodyInput); grouped {
			diagnostic.specRef = schemaComplexTypeExtensionSpecRef(resolver.version)
		}
		if !private {
			return diagnostic
		}
		if excluded.pendingUnsupported == nil {
			excluded.pendingUnsupported = diagnostic
			excluded.pendingTerm = schemaComplexTypeBodyTermCount(input.body)
		}
	}
	resolver.stack = resolver.stack[:len(resolver.stack)-1]
	resolver.state[index] = 2
	resolver.results[index] = schemaComplexTypeResult{
		present:                 true,
		abstract:                input.abstract,
		final:                   final,
		body:                    body,
		prohibitedSubstitutions: input.prohibitedSubstitutions,
	}
	return nil
}

func (resolver *schemaComplexTypeResolver) effectiveFinalPolicy(record schemaComponentRecord, input *schemaComplexTypeInput) (schemaComplexTypeFinalPolicy, error) {
	if input == nil {
		return schemaComplexTypeFinalPolicy{}, newSchemaBridgeInvariant(record.loc, "complex type final policy has no input")
	}
	if input.hasExplicitFinal {
		return input.final, nil
	}
	defaultPolicy, ok := resolver.finalDefaults[record.id.Source()]
	if !ok {
		return schemaComplexTypeFinalPolicy{}, newSchemaBridgeInvariant(
			record.loc,
			"complex type final policy has no source default",
		)
	}
	return schemaComplexTypeFinalPolicyFromCanonicalDefault(defaultPolicy), nil
}

//nolint:gocognit // Keep body variant dispatch and deferred-base propagation together.
func (resolver *schemaComplexTypeResolver) resolveBody(
	input schemaComplexTypeBodyInput,
	ownerIndex int,
) (schemaComplexTypeBodyResult, error) {
	owner := resolver.records[ownerIndex]
	switch body := input.(type) {
	case *schemaComplexTypeDirectBodyInput:
		return resolveSchemaComplexTypeDirectBody(body, owner, resolver.records, resolver.byName, resolver.visibleSources, resolver.simpleTypes, resolver.attributes, resolver.version)
	case *schemaComplexTypeAttributeOnlyBodyInput:
		return resolveSchemaComplexTypeAttributeOnlyBody(body, owner, resolver.records, resolver.byName, resolver.visibleSources, resolver.simpleTypes, resolver.attributes, resolver.version)
	case *schemaComplexTypeSimpleContentBodyInput:
		return resolver.resolveSchemaComplexTypeSimpleContentBody(body, ownerIndex)
	case *schemaComplexTypeRestrictionBodyInput:
		return resolver.resolveRestrictionBody(body, ownerIndex)
	case *schemaComplexTypeEmptyBodyInput:
		if body == nil {
			return nil, newSchemaBridgeInvariant(owner.loc, "empty complex type body is nil")
		}
		return &schemaComplexTypeEmptyBodyResult{}, nil
	case *schemaComplexTypeExtensionBodyInput:
		if body == nil {
			return nil, newSchemaBridgeInvariant(owner.loc, "extension complex type body is nil")
		}
		_, _, preflightBase, preflightErr := resolver.resolveExtensionBaseFacts(body.base, ownerIndex)
		if preflightErr == nil {
			if _, deferred := preflightBase.body.(*schemaComplexTypeExcludedGroupBodyResult); deferred {
				return resolver.resolveExcludedExtensionBody(body, owner)
			}
		}
		var particle Particle
		if body.particle != nil {
			resolvedParticle, particleErr := resolveSchemaComplexTypeParticle(
				body.particle,
				owner,
				resolver.records,
				resolver.byName,
				resolver.visibleSources,
				resolver.simpleTypes,
				resolver.version,
			)
			if particleErr != nil {
				return nil, particleErr
			}
			particle = resolvedParticle
		}
		attributeUses, err := resolveSchemaAttributeUses(body.attributeUses, owner, resolver.records, resolver.byName, resolver.visibleSources, resolver.simpleTypes, resolver.attributes, resolver.version)
		if err != nil {
			return nil, reframeSchemaSimpleTypeBuildError(resolver.records, resolver.byName, err, resolver.version)
		}
		if preflightErr != nil {
			return nil, preflightErr
		}
		_, group := body.particle.(*schemaModelGroupReferenceParticleInput)
		base, anyAttribute, deferred, err := resolver.resolveExtensionBase(body.base, ownerIndex, group, particle, attributeUses)
		if err != nil {
			return nil, err
		}
		if deferred {
			return &schemaComplexTypeExcludedGroupBodyResult{}, nil
		}
		return &schemaComplexTypeExtensionBodyResult{
			complexContentLoc: body.complexContentLoc,
			extensionLoc:      body.extensionLoc,
			base:              base,
			particle:          particle,
			attributeUses:     attributeUses,
			anyAttribute:      anyAttribute,
		}, nil
	case *schemaComplexTypeGroupedExtensionBodyInput:
		return resolver.resolveGroupedExtensionBody(body, owner, ownerIndex)
	default:
		return nil, newSchemaBridgeInvariant(owner.loc, "complex type body has an unknown input variant")
	}
}

// Resolve an extension over an excluded base without publishing its own particle.
func (resolver *schemaComplexTypeResolver) resolveExcludedExtensionBody(body *schemaComplexTypeExtensionBodyInput, owner schemaComponentRecord) (schemaComplexTypeBodyResult, error) {
	pending := schemaExcludedParticlePending{termIndex: -1}
	if body.particle != nil {
		var err error
		switch particle := body.particle.(type) {
		case *schemaChoiceParticleInput:
			_, err = resolveSchemaChoiceParticleWithOptions(particle, owner, resolver.records, resolver.byName, resolver.visibleSources, resolver.simpleTypes, resolver.version, false, &pending)
		case *schemaSequenceParticleInput:
			_, err = resolveSchemaSequenceParticleWithOptions(particle, owner, resolver.records, resolver.byName, resolver.visibleSources, resolver.simpleTypes, resolver.version, &pending)
		default:
			_, err = resolveSchemaComplexTypeParticle(body.particle, owner, resolver.records, resolver.byName, resolver.visibleSources, resolver.simpleTypes, resolver.version)
			if err != nil && schemaZeroOccurrenceMayOmitUnsupported(err) {
				pending.stage(err, 0)
				err = nil
			}
		}
		if err != nil {
			return nil, err
		}
	}
	_, err := resolveSchemaAttributeUsesWithPending(body.attributeUses, owner, resolver.records, resolver.byName, resolver.visibleSources, resolver.simpleTypes, resolver.attributes, resolver.version, &pending, schemaComplexTypeParticleTermCount(body.particle))
	if err != nil {
		return nil, reframeSchemaSimpleTypeBuildError(resolver.records, resolver.byName, err, resolver.version)
	}
	return &schemaComplexTypeExcludedGroupBodyResult{pendingUnsupported: pending.err, pendingTerm: pending.termIndex}, nil
}

func schemaComplexTypeParticleTermCount(particle schemaComplexTypeParticleInput) int {
	switch model := particle.(type) {
	case *schemaChoiceParticleInput:
		return len(model.alternatives)
	case *schemaSequenceParticleInput:
		return len(model.particles)
	default:
		if particle != nil {
			return 1
		}
		return 0
	}
}

func schemaComplexTypeBodyTermCount(body schemaComplexTypeBodyInput) int {
	switch typed := body.(type) {
	case *schemaComplexTypeDirectBodyInput:
		return schemaDirectBodyTermCount(typed) + len(typed.attributeUses) + 1
	case *schemaComplexTypeExtensionBodyInput:
		return schemaComplexTypeParticleTermCount(typed.particle) + len(typed.attributeUses) + 1
	default:
		return 0
	}
}

func (resolver *schemaComplexTypeResolver) resolveGroupedExtensionBody(
	body *schemaComplexTypeGroupedExtensionBodyInput,
	owner schemaComponentRecord,
	ownerIndex int,
) (schemaComplexTypeBodyResult, error) {
	if body == nil || body.group == nil || len(body.attributeUses) == 0 {
		return nil, newSchemaBridgeInvariant(owner.loc, "grouped extension has incomplete input")
	}
	grouped := resolver.groupedExtensions[ownerIndex]
	if !grouped.present {
		return nil, newSchemaBridgeInvariant(body.group.loc, "grouped extension reference was not resolved")
	}
	attributeUses, err := resolveSchemaAttributeUses(body.attributeUses, owner, resolver.records, resolver.byName, resolver.visibleSources, resolver.simpleTypes, resolver.attributes, resolver.version)
	if err != nil {
		return nil, reframeSchemaSimpleTypeBuildError(resolver.records, resolver.byName, err, resolver.version)
	}
	base, anyAttribute, deferred, err := resolver.resolveExtensionBase(body.base, ownerIndex, true, grouped.particle, attributeUses)
	if err != nil {
		return nil, err
	}
	if deferred {
		return &schemaComplexTypeExcludedGroupBodyResult{}, nil
	}
	var content schemaComplexTypeBodyResult = &schemaComplexTypeAttributeOnlyBodyResult{attributeUses: attributeUses}
	if grouped.particle != nil {
		content = &schemaComplexTypeDirectBodyResult{particle: grouped.particle, attributeUses: attributeUses}
	}
	return &schemaComplexTypeGroupedExtensionBodyResult{
		complexContentLoc: body.complexContentLoc,
		extensionLoc:      body.extensionLoc,
		base:              base,
		content:           content,
		anyAttribute:      anyAttribute,
	}, nil
}

//nolint:gocognit // Direct owner resolution keeps pending particle, use, and wildcard exits in phase order.
func resolveSchemaComplexTypeDirectBody(
	body *schemaComplexTypeDirectBodyInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	attributes []schemaAttributeTypeResult,
	version XSDVersion,
) (schemaComplexTypeBodyResult, error) {
	if body == nil || body.particle == nil {
		return nil, newSchemaBridgeInvariant(owner.loc, "direct complex type body has no particle input")
	}
	deferred := schemaDirectBodyHasExcludedGroupReference(body)
	var particle Particle
	pending := schemaExcludedParticlePending{termIndex: -1}
	if !deferred {
		resolved, err := resolveSchemaComplexTypeParticle(body.particle, owner, records, byName, visibleSources, simpleTypes, version)
		if err != nil {
			return nil, err
		}
		particle = resolved
	}
	if deferred {
		var err error
		switch model := body.particle.(type) {
		case *schemaChoiceParticleInput:
			_, err = resolveSchemaChoiceParticleWithOptions(model, owner, records, byName, visibleSources, simpleTypes, version, false, &pending)
		case *schemaSequenceParticleInput:
			_, err = resolveSchemaSequenceParticleWithOptions(model, owner, records, byName, visibleSources, simpleTypes, version, &pending)
		default:
			return nil, newSchemaBridgeInvariant(owner.loc, "excluded group owner has no choice or sequence")
		}
		if err != nil {
			return nil, err
		}
	}
	var excludedPending *schemaExcludedParticlePending
	if deferred {
		excludedPending = &pending
	}
	attributeUses, err := resolveSchemaAttributeUsesWithPending(body.attributeUses, owner, records, byName, visibleSources, simpleTypes, attributes, version, excludedPending, schemaDirectBodyTermCount(body))
	if err != nil {
		return nil, err
	}
	anyAttribute, err := schemaAnyAttributeResultFromInput(body.anyAttribute, owner)
	if err != nil {
		if !deferred || !schemaZeroOccurrenceMayOmitUnsupported(err) {
			return nil, err
		}
		pending.stage(err, schemaDirectBodyTermCount(body)+1)
	}
	if body.anyAttribute != nil && body.anyAttribute.qnameConstraint.present &&
		(body.anyAttribute.processContents != "strict" ||
			body.anyAttribute.namespaceConstraint.lexical == "##other") &&
		(body.anyAttribute.namespaceConstraint.variety != WildcardNamespaceConstraintNot ||
			body.anyAttribute.namespaceConstraint.lexical == "##other" ||
			body.anyAttribute.qnameConstraint.lexical != "" && !wildcardQNameOnlyExplicitTokens(body.anyAttribute.qnameConstraint.lexical)) {
		unsupported := newSchemaAnyAttributeUnsupported(body.anyAttribute.loc, version)
		if !deferred {
			return nil, unsupported
		}
		pending.stage(unsupported, schemaDirectBodyTermCount(body)+1)
	}
	if deferred {
		return &schemaComplexTypeExcludedGroupBodyResult{pendingUnsupported: pending.err, pendingTerm: pending.termIndex}, nil
	}
	if particle != nil {
		return &schemaComplexTypeDirectBodyResult{
			particle:      particle,
			attributeUses: attributeUses,
			anyAttribute:  anyAttribute,
		}, nil
	}
	if len(attributeUses) > 0 {
		return &schemaComplexTypeAttributeOnlyBodyResult{
			attributeUses: attributeUses,
			anyAttribute:  anyAttribute,
		}, nil
	}
	return &schemaComplexTypeEmptyBodyResult{anyAttribute: anyAttribute}, nil
}

func schemaDirectBodyHasExcludedGroupReference(body *schemaComplexTypeDirectBodyInput) bool {
	switch particle := body.particle.(type) {
	case *schemaChoiceParticleInput:
		for _, term := range particle.alternatives {
			if _, ok := term.(*schemaExcludedGroupReferenceInput); ok {
				return true
			}
		}
	case *schemaSequenceParticleInput:
		for _, term := range particle.particles {
			if _, ok := term.(*schemaExcludedGroupReferenceInput); ok {
				return true
			}
		}
	}
	return false
}

func schemaDirectBodyTermCount(body *schemaComplexTypeDirectBodyInput) int {
	switch particle := body.particle.(type) {
	case *schemaChoiceParticleInput:
		return len(particle.alternatives)
	case *schemaSequenceParticleInput:
		return len(particle.particles)
	default:
		return 0
	}
}

func resolveSchemaComplexTypeAttributeOnlyBody(
	body *schemaComplexTypeAttributeOnlyBodyInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	attributes []schemaAttributeTypeResult,
	version XSDVersion,
) (schemaComplexTypeBodyResult, error) {
	if body == nil {
		return nil, newSchemaBridgeInvariant(owner.loc, "attribute-only complex type body is nil")
	}
	attributeUses, err := resolveSchemaAttributeUses(body.attributeUses, owner, records, byName, visibleSources, simpleTypes, attributes, version)
	if err != nil {
		return nil, err
	}
	anyAttribute, err := schemaAnyAttributeResultFromInput(body.anyAttribute, owner)
	if err != nil {
		return nil, err
	}
	return &schemaComplexTypeAttributeOnlyBodyResult{
		attributeUses: attributeUses,
		anyAttribute:  anyAttribute,
	}, nil
}

func (resolver *schemaComplexTypeResolver) resolveSchemaComplexTypeSimpleContentBody(
	body *schemaComplexTypeSimpleContentBodyInput,
	ownerIndex int,
) (schemaComplexTypeBodyResult, error) {
	owner := resolver.records[ownerIndex]
	if body == nil {
		return nil, newSchemaBridgeInvariant(owner.loc, "simple-content complex type body is nil")
	}
	extension, err := resolver.resolveSimpleContentExtension(body, ownerIndex)
	if err != nil {
		return nil, err
	}
	if baseKind := schemaSimpleContentNamedOnlyBaseKind(extension.typeReference.atomicKind); baseKind != "" {
		if owner.kind != ComponentKindComplexTypeDefinition || owner.complexType == nil {
			return nil, unsupportedSchemaSimpleContentBase(
				body.simpleContentLoc,
				baseKind+" simpleContent requires a named complex type",
				nil,
				resolver.version,
				errSchemaSimpleContentBaseUnsupported,
			)
		}
		if len(body.attributeUses) != 0 {
			return nil, unsupportedSchemaSimpleContentBase(
				body.attributeUses[0].loc,
				baseKind+" simpleContent attributes are not implemented",
				nil,
				resolver.version,
				errSchemaSimpleContentBaseUnsupported,
			)
		}
	}
	attributeUses, err := resolveSchemaAttributeUses(body.attributeUses, owner, resolver.records, resolver.byName, resolver.visibleSources, resolver.simpleTypes, resolver.attributes, resolver.version)
	if err != nil {
		return nil, err
	}
	return &schemaComplexTypeSimpleContentBodyResult{
		extension:     extension,
		attributeUses: attributeUses,
	}, nil
}

func (resolver *schemaComplexTypeResolver) resolveSimpleContentExtension(body *schemaComplexTypeSimpleContentBodyInput, ownerIndex int) (schemaSimpleContentExtension, error) {
	owner := resolver.records[ownerIndex]
	extension, err := resolveSchemaSimpleContentExtension(body, owner, resolver.records, resolver.simpleTypes, resolver.version)
	if err == nil || !errors.Is(err, errSchemaSimpleContentBaseWrongKind) {
		return extension, err
	}
	visible, visibleErr := schemaVisibleCandidates(resolver.byName[body.base.name], owner.id.Source(), resolver.records, resolver.visibleSources, body.base.loc)
	if visibleErr != nil {
		return schemaSimpleContentExtension{}, visibleErr
	}
	if len(visible) != 1 {
		return schemaSimpleContentExtension{}, err
	}
	targetIndex := visible[0]
	target := resolver.records[targetIndex]
	if target.kind != ComponentKindComplexTypeDefinition {
		return schemaSimpleContentExtension{}, err
	}
	if _, ok := target.complexTypeBody().(*schemaComplexTypeSimpleContentBodyInput); !ok {
		return schemaSimpleContentExtension{}, err
	}
	if resolver.state[targetIndex] == 1 {
		return schemaSimpleContentExtension{}, resolver.simpleContentCycleDiagnostic(targetIndex, body.base.loc)
	}
	if resolveErr := resolver.resolve(targetIndex); resolveErr != nil {
		return schemaSimpleContentExtension{}, resolveErr
	}
	base := resolver.results[targetIndex]
	targetBody, ok := base.body.(*schemaComplexTypeSimpleContentBodyResult)
	if !ok || targetBody == nil {
		return schemaSimpleContentExtension{}, newSchemaBridgeInvariant(body.base.loc, "simple-content base has no completed body")
	}
	if finalErr := resolver.rejectExtensionFinal(base, body.base.name, body.base.loc); finalErr != nil {
		return schemaSimpleContentExtension{}, finalErr
	}
	return schemaSimpleContentExtension{}, unsupportedSchemaSimpleContentBase(
		body.base.loc,
		fmt.Sprintf("simpleContent complex base %q is not implemented", body.base.name),
		[]Loc{target.loc},
		resolver.version,
		errSchemaSimpleContentBaseUnsupported,
	)
}

//nolint:gocognit // Keep base preflight and publication in one resolver edge.
func (resolver *schemaComplexTypeResolver) resolveRestrictionBody(
	body *schemaComplexTypeRestrictionBodyInput,
	ownerIndex int,
) (schemaComplexTypeBodyResult, error) {
	owner := resolver.records[ownerIndex]
	if body == nil {
		return nil, newSchemaBridgeInvariant(owner.loc, "restriction complex type body is nil")
	}
	candidate, base, err := resolveSchemaComplexTypeReference(body.base, owner, resolver.records, resolver.byName, resolver.visibleSources, resolver.version)
	if err != nil {
		return nil, err
	}
	if body.anyAttribute == nil {
		return nil, newSchemaBridgeInvariant(owner.loc, "restriction complex type body has no wildcard input")
	}
	var wildcard schemaAnyAttributeResult
	if candidate >= 0 {
		if resolver.state[candidate] == 1 {
			return nil, resolver.restrictionCycleDiagnostic(candidate, body.base.loc)
		}
		if resolveErr := resolver.resolve(candidate); resolveErr != nil {
			return nil, resolveErr
		}
		completed := resolver.results[candidate]
		if !completed.present || completed.body == nil {
			return nil, newSchemaBridgeInvariant(body.base.loc, "restriction base has no completed complex type")
		}
		if completed.final.set&schemaComplexTypeFinalRestriction != 0 {
			return nil, newSchemaComplexTypeBaseDiagnostic(body.base.loc,
				fmt.Sprintf("complex type restriction base %q prohibits restriction derivation", body.base.name),
				[]Loc{completed.final.loc}, resolver.version,
				fmt.Errorf("%w: restriction is prohibited by base final", errSchemaComplexTypeBaseUnsupported))
		}
		if _, deferred := completed.body.(*schemaComplexTypeExcludedGroupBodyResult); deferred {
			if _, wildcardErr := schemaAnyAttributeResultFromInput(body.anyAttribute, owner); wildcardErr != nil {
				return nil, wildcardErr
			}
			return &schemaComplexTypeExcludedGroupBodyResult{}, nil
		}
		baseWildcard, baseErr := resolver.restrictionBaseWildcard(completed.body, resolver.records[candidate].loc, body.base.loc)
		if baseErr != nil {
			return nil, baseErr
		}
		wildcard, err = schemaAnyAttributeResultFromInput(body.anyAttribute, owner)
		if err != nil {
			return nil, err
		}
		if checkErr := resolver.checkRestrictionWildcard(wildcard, baseWildcard, resolver.records[candidate].loc); checkErr != nil {
			return nil, checkErr
		}
		base.id = resolver.records[candidate].id
		base.hasID = true
	}
	if candidate < 0 {
		wildcard, err = schemaAnyAttributeResultFromInput(body.anyAttribute, owner)
		if err != nil {
			return nil, err
		}
		if wildcard.qnameConstraint.present {
			return nil, resolver.unsupportedRestrictionQName(wildcard, schemaAnyAttributeResult{}, body.base.loc)
		}
		if wildcard.namespaceConstraint.variety == WildcardNamespaceConstraintNot {
			return nil, resolver.unsupportedRestrictionNegativeNamespace(wildcard, schemaAnyAttributeResult{}, body.base.loc)
		}
	}
	return &schemaComplexTypeRestrictionBodyResult{
		complexContentLoc: body.complexContentLoc,
		restrictionLoc:    body.restrictionLoc,
		base:              base,
		anyAttribute:      wildcard,
	}, nil
}

func (resolver *schemaComplexTypeResolver) checkRestrictionWildcard(derived, base schemaAnyAttributeResult, baseLoc Loc) error {
	if !base.present {
		return newSchemaComplexTypeBaseDiagnostic(derived.loc,
			"derived attribute wildcard has no base wildcard",
			[]Loc{baseLoc}, resolver.version,
			fmt.Errorf("%w: base has no attribute wildcard", errSchemaComplexTypeWildcardRestriction))
	}
	if derived.qnameConstraint.present || base.qnameConstraint.present {
		return resolver.unsupportedRestrictionQName(derived, base, baseLoc)
	}
	if derived.namespaceConstraint.variety == WildcardNamespaceConstraintNot || base.namespaceConstraint.variety == WildcardNamespaceConstraintNot {
		return resolver.unsupportedRestrictionNegativeNamespace(derived, base, baseLoc)
	}
	if !restrictionWildcardNamespaceSubset(derived.namespaceConstraint, base.namespaceConstraint, resolver.version) {
		return newSchemaComplexTypeBaseDiagnostic(derived.namespaceConstraint.loc,
			"derived attribute wildcard namespace is not a subset of its base",
			[]Loc{base.namespaceConstraint.loc}, resolver.version,
			fmt.Errorf("%w: attribute wildcard namespace subset", errSchemaComplexTypeWildcardRestriction))
	}
	if restrictionWildcardProcessRank(derived.processContents) < restrictionWildcardProcessRank(base.processContents) {
		return newSchemaComplexTypeBaseDiagnostic(derived.processContentsLoc,
			"derived attribute wildcard processContents is weaker than its base",
			[]Loc{base.processContentsLoc}, resolver.version,
			fmt.Errorf("%w: attribute wildcard processContents", errSchemaComplexTypeWildcardRestriction))
	}
	return nil
}

func (resolver *schemaComplexTypeResolver) unsupportedRestrictionQName(derived, base schemaAnyAttributeResult, baseLoc Loc) error {
	loc := derived.qnameConstraint.loc
	if loc.IsZero() {
		loc = derived.loc
	}
	related := []Loc{baseLoc}
	if base.present {
		related = []Loc{base.loc}
	}
	if !base.qnameConstraint.loc.IsZero() {
		related = append([]Loc{base.qnameConstraint.loc}, related...)
	}
	return newSchemaComplexTypeUnsupportedWithSpec(
		loc,
		"attribute wildcard restriction with notQName is not implemented",
		related,
		resolver.version,
		fmt.Errorf("%w: attribute wildcard QName restriction", errSchemaComplexTypeBaseUnsupported),
		schemaComplexTypeDerivationSpecRef(resolver.version),
	)
}

func (resolver *schemaComplexTypeResolver) unsupportedRestrictionNegativeNamespace(derived, base schemaAnyAttributeResult, baseLoc Loc) error {
	loc := derived.namespaceConstraint.loc
	if loc.IsZero() {
		loc = derived.loc
	}
	related := []Loc{baseLoc}
	if base.present {
		related = []Loc{base.namespaceConstraint.loc}
	}
	return newSchemaComplexTypeUnsupportedWithSpec(
		loc,
		"attribute wildcard restriction with notNamespace is not implemented",
		related,
		resolver.version,
		fmt.Errorf("%w: attribute wildcard negative namespace restriction", errSchemaComplexTypeBaseUnsupported),
		schemaComplexTypeDerivationSpecRef(resolver.version),
	)
}

func restrictionWildcardProcessRank(value string) int {
	switch value {
	case "strict":
		return 3
	case "lax":
		return 2
	case "skip":
		return 1
	default:
		return 0
	}
}

func restrictionWildcardNamespaceSubset(derived, base schemaWildcardNamespaceConstraint, version XSDVersion) bool {
	if base.lexical == "##any" {
		return true
	}
	if base.variety == WildcardNamespaceConstraintEnumeration {
		return restrictionWildcardPositiveSetSubset(derived, base)
	}
	if base.lexical != "##other" {
		return false
	}
	if derived.lexical == "##other" {
		return restrictionOtherNamespaceSubset(derived.otherNamespace, base.otherNamespace, version)
	}
	if derived.variety != WildcardNamespaceConstraintEnumeration {
		return false
	}
	for _, namespace := range derived.namespaces {
		if namespace == "" || namespace == base.otherNamespace {
			return false
		}
	}
	return true
}

func restrictionOtherNamespaceSubset(derived, base string, version XSDVersion) bool {
	if version == XSDVersion10 {
		return derived == base
	}
	return base == "" || derived == base
}

func restrictionWildcardPositiveSetSubset(derived, base schemaWildcardNamespaceConstraint) bool {
	if derived.variety != WildcardNamespaceConstraintEnumeration {
		return false
	}
	for _, namespace := range derived.namespaces {
		index := sort.SearchStrings(base.namespaces, namespace)
		if index == len(base.namespaces) || base.namespaces[index] != namespace {
			return false
		}
	}
	return true
}

//nolint:gocognit,funlen // Every completed body variant is classified before restriction admission.
func (resolver *schemaComplexTypeResolver) restrictionBaseWildcard(body schemaComplexTypeBodyResult, baseLoc, referenceLoc Loc) (schemaAnyAttributeResult, error) {
	var detail Loc
	cause := fmt.Errorf("%w", errSchemaComplexTypeBaseUnsupported)
	switch typed := body.(type) {
	case *schemaComplexTypeEmptyBodyResult:
		if typed == nil {
			return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "empty restriction base result is nil")
		}
		return typed.anyAttribute, nil
	case *schemaComplexTypeAttributeOnlyBodyResult:
		if typed == nil {
			return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "attribute-only restriction base result is nil")
		}
		if len(typed.attributeUses) == 0 {
			return typed.anyAttribute, nil
		}
		detail = typed.attributeUses[0].Loc()
	case *schemaComplexTypeRestrictionBodyResult:
		if typed == nil {
			return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "restriction base result is nil")
		}
		return typed.anyAttribute, nil
	case *schemaComplexTypeExtensionBodyResult:
		if typed == nil {
			return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "extension restriction base result is nil")
		}
		inherited, err := resolver.completedRestrictionExtensionBase(typed.base)
		if err != nil {
			return schemaAnyAttributeResult{}, err
		}
		if typed.particle == nil && len(typed.attributeUses) == 0 {
			if inherited.kind == schemaRestrictionBaseEmpty {
				return typed.anyAttribute, nil
			}
		}
		related := append([]Loc{baseLoc}, restrictedRelatedLocations(inherited)...)
		if typed.particle != nil {
			related = append(related, typed.particle.Loc())
			cause = errors.Join(cause, errSchemaComplexTypeBaseNonEmpty)
		}
		for _, use := range typed.attributeUses {
			related = append(related, use.Loc())
		}
		if inherited.kind == schemaRestrictionBaseSequence {
			cause = errors.Join(cause, errSchemaComplexTypeBaseNonEmpty)
		}
		return schemaAnyAttributeResult{}, resolver.unsupportedRestrictionBase(referenceLoc, related, cause)
	case *schemaComplexTypeDirectBodyResult:
		if typed == nil {
			return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "direct restriction base result is nil")
		}
		if typed.particle == nil && len(typed.attributeUses) == 0 {
			return typed.anyAttribute, nil
		}
		if typed.particle != nil {
			detail = typed.particle.Loc()
			cause = errors.Join(cause, errSchemaComplexTypeBaseNonEmpty)
		}
		if len(typed.attributeUses) > 0 {
			detail = typed.attributeUses[0].Loc()
		}
	case *schemaComplexTypeGroupedExtensionBodyResult:
		if typed == nil {
			return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "grouped restriction base result is nil")
		}
		inherited, err := resolver.completedRestrictionExtensionBase(typed.base)
		if err != nil {
			return schemaAnyAttributeResult{}, err
		}
		if inherited.kind == schemaRestrictionBaseSequence {
			cause = errors.Join(cause, errSchemaComplexTypeBaseNonEmpty)
			related := append([]Loc{baseLoc}, restrictedRelatedLocations(inherited)...)
			switch content := typed.content.(type) {
			case *schemaComplexTypeDirectBodyResult:
				if content.particle != nil {
					related = append(related, content.particle.Loc())
				}
				for _, use := range content.attributeUses {
					related = append(related, use.Loc())
				}
			case *schemaComplexTypeAttributeOnlyBodyResult:
				for _, use := range content.attributeUses {
					related = append(related, use.Loc())
				}
			default:
				return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "grouped restriction base has an unknown content")
			}
			return schemaAnyAttributeResult{}, resolver.unsupportedRestrictionBase(referenceLoc, related, cause)
		}
	case *schemaComplexTypeSimpleContentBodyResult:
		if typed == nil {
			return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "simple-content restriction base result is nil")
		}
		// Simple content is outside this empty complex-content relation.
	default:
		return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "restriction base has an unknown completed body")
	}
	related := []Loc{baseLoc}
	if !detail.IsZero() {
		related = append(related, detail)
	}
	return schemaAnyAttributeResult{}, resolver.unsupportedRestrictionBase(referenceLoc, related, cause)
}

func (resolver *schemaComplexTypeResolver) unsupportedRestrictionBase(referenceLoc Loc, related []Loc, cause error) error {
	return newSchemaComplexTypeUnsupported(referenceLoc,
		"named complex type restriction base has unsupported content or attribute uses",
		related, resolver.version,
		fmt.Errorf("%w: nonempty particle or attribute uses", cause))
}

type schemaRestrictionBaseKind uint8

const (
	schemaRestrictionBaseUnrecognized schemaRestrictionBaseKind = iota
	schemaRestrictionBaseEmpty
	schemaRestrictionBaseSequence
)

type schemaRestrictionCompletedBase struct {
	kind     schemaRestrictionBaseKind
	sequence SequenceParticle
	uses     []AttributeUse
}

func restrictedRelatedLocations(base schemaRestrictionCompletedBase) []Loc {
	if base.kind != schemaRestrictionBaseSequence {
		return nil
	}
	related := []Loc{base.sequence.Loc()}
	for _, use := range base.uses {
		related = append(related, use.Loc())
	}
	return related
}

// Classify the completed immediate base by identity; an unrecognized base is
// never evidence that an extension is effectively empty.
func (resolver *schemaComplexTypeResolver) completedRestrictionExtensionBase(reference schemaComplexTypeReferenceComponent) (schemaRestrictionCompletedBase, error) {
	if reference.kind != ComplexTypeReferenceNamed || !reference.hasID || reference.id.IsZero() {
		return schemaRestrictionCompletedBase{}, newSchemaBridgeInvariant(reference.loc, "extension base has no resolved named identity")
	}
	for index, record := range resolver.records {
		if record.id != reference.id {
			continue
		}
		completed := resolver.results[index]
		if !completed.present || completed.body == nil {
			return schemaRestrictionCompletedBase{}, newSchemaBridgeInvariant(reference.loc, "extension base has no completed body")
		}
		if content, uses, ok := schemaComposeOptionalReferenceSequenceUseBase(completed.body, nil); ok {
			return schemaRestrictionCompletedBase{kind: schemaRestrictionBaseSequence, sequence: content.base, uses: uses}, nil
		}
		if content, ok := schemaComposeOptionalReferenceSequenceBase(completed.body, nil); ok {
			return schemaRestrictionCompletedBase{kind: schemaRestrictionBaseSequence, sequence: content.base}, nil
		}
		switch completed.body.(type) {
		case *schemaComplexTypeEmptyBodyResult, *schemaComplexTypeRestrictionBodyResult:
			return schemaRestrictionCompletedBase{kind: schemaRestrictionBaseEmpty}, nil
		default:
			return schemaRestrictionCompletedBase{kind: schemaRestrictionBaseUnrecognized}, nil
		}
	}
	return schemaRestrictionCompletedBase{}, newSchemaBridgeInvariant(reference.loc, "extension base identity is absent")
}

type schemaAttributeUseTypeResult struct {
	declaredType     QName
	typeID           ComponentID
	hasTypeID        bool
	typeReference    schemaSimpleTypeReferenceComponent
	hasTypeReference bool
}

func resolveSchemaAttributeUses(
	inputs []schemaAttributeUseInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	attributes []schemaAttributeTypeResult,
	version XSDVersion,
) ([]AttributeUse, error) {
	return resolveSchemaAttributeUsesWithPending(inputs, owner, records, byName, visibleSources, simpleTypes, attributes, version, nil, 0)
}

func resolveSchemaAttributeUsesWithPending(
	inputs []schemaAttributeUseInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	attributes []schemaAttributeTypeResult,
	version XSDVersion,
	pending *schemaExcludedParticlePending,
	ownerTermCount int,
) ([]AttributeUse, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	if len(attributes) != len(records) {
		return nil, newSchemaBridgeInvariant(owner.loc, "attribute use resolution has incomplete global attribute results")
	}
	if err := rejectDuplicateSchemaAttributeUses(inputs, version); err != nil {
		return nil, err
	}
	uses := make([]AttributeUse, 0, len(inputs))
	var firstID Loc
	for _, input := range inputs {
		use, present, err := resolveSchemaAttributeUse(input, owner, records, byName, visibleSources, simpleTypes, attributes, version)
		if err != nil {
			if pending != nil && schemaZeroOccurrenceMayOmitUnsupported(err) {
				pending.stage(err, ownerTermCount)
				continue
			}
			return nil, err
		}
		if !present {
			continue
		}
		firstID, err = schemaAttributeUseIDCardinality(firstID, use, version)
		if err != nil {
			return nil, err
		}
		uses = append(uses, use)
	}
	return uses, nil
}

func schemaAttributeUseIDCardinality(firstID Loc, use AttributeUse, version XSDVersion) (Loc, error) {
	if version != XSDVersion10 {
		return firstID, nil
	}
	local, ok := use.(LocalAttributeUse)
	if !ok || local.facts.typeReference.atomicKind != schemaSimpleTypeAtomicID {
		return firstID, nil
	}
	if !firstID.IsZero() {
		return Loc{}, newSchemaAttributeUseIDDuplicateDiagnostic(local.Loc(), firstID)
	}
	return local.Loc(), nil
}

func resolveSchemaAttributeUse(
	input schemaAttributeUseInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	attributes []schemaAttributeTypeResult,
	version XSDVersion,
) (AttributeUse, bool, error) {
	if input.reference != nil {
		use, err := resolveSchemaAttributeReferenceUse(input, owner, records, byName, visibleSources, attributes, version)
		if err != nil {
			return nil, false, err
		}
		return use, input.use != AttributeUseProhibited, nil
	}
	typeResult, err := resolveSchemaAttributeUseType(input, owner, simpleTypes, version)
	if err != nil {
		return nil, false, err
	}
	if input.use == AttributeUseProhibited {
		return nil, false, nil
	}
	return LocalAttributeUse{facts: &schemaLocalAttributeUse{
		loc:              input.loc,
		name:             input.name,
		nameLoc:          input.nameLoc,
		formLoc:          input.formLoc,
		declaredType:     typeResult.declaredType,
		typeLoc:          input.typeLoc,
		typeID:           typeResult.typeID,
		hasTypeID:        typeResult.hasTypeID,
		typeReference:    typeResult.typeReference,
		hasTypeReference: typeResult.hasTypeReference,
		use:              input.use,
		useLoc:           input.useLoc,
	}}, true, nil
}

func resolveSchemaAttributeUseType(
	input schemaAttributeUseInput,
	owner schemaComponentRecord,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
) (schemaAttributeUseTypeResult, error) {
	if simpleTypes.resolver == nil {
		return schemaAttributeUseTypeResult{}, newSchemaBridgeInvariant(input.typeLoc, "attribute use type resolution has no simple type resolver")
	}
	typeLoc := input.typeLoc
	if typeLoc.IsZero() {
		typeLoc = input.loc
	}
	reference, err := resolveSchemaAttributeUseTypeReference(input, owner, simpleTypes.resolver, typeLoc, version)
	if err != nil {
		return schemaAttributeUseTypeResult{}, err
	}
	if err := rejectSchemaExtensionLocalVariety(input, reference, owner, simpleTypes.resolver, typeLoc, version); err != nil {
		return schemaAttributeUseTypeResult{}, err
	}
	if !schemaLocalAttributeSimpleTypeSupported(reference) && !schemaNamedDirectLocalLanguageAnyURIAttributeTypeSupported(reference, owner) && !schemaNamedDirectLocalTokenFamilyAttributeTypeSupported(reference, owner) && !schemaAnonymousSequenceExtensionTokenAnyURIAttributeTypeSupported(reference, owner) && !schemaNamedDirectLocalLongAttributeTypeSupported(reference, owner) && !schemaNamedLocalBoundedIntegerAttributeTypeSupported(reference, owner) && !schemaDirectLocalIDAttributeTypeSupported(reference, owner) && !schemaNamedLocalNCNameAttributeTypeSupported(reference, owner) && !schemaNamedLocalNormalizedStringAttributeTypeSupported(reference, owner) && !schemaNamedLocalQNameAttributeTypeSupported(reference, owner) && !schemaLocalAttributeBoundedPrecisionVariety(reference, simpleTypes.resolver) && !schemaLocalSimpleDerivationFinalUseSupported(input, reference, owner, simpleTypes.resolver) {
		name := input.declaredType
		if name.IsZero() {
			name = reference.name
		}
		return schemaAttributeUseTypeResult{}, unsupportedSchemaLocalAttributeType(
			name,
			typeLoc,
			version,
		)
	}
	result := schemaAttributeUseTypeResult{
		declaredType:     input.declaredType,
		typeReference:    reference,
		hasTypeReference: true,
	}
	if reference.kind == SimpleTypeReferenceNamed {
		if !reference.hasID || reference.id.IsZero() {
			return schemaAttributeUseTypeResult{}, newSchemaBridgeInvariant(typeLoc, "named local attribute type has no component identity")
		}
		result.typeID = reference.id
		result.hasTypeID = true
	}
	return result, nil
}

func rejectSchemaExtensionLocalVariety(
	input schemaAttributeUseInput,
	reference schemaSimpleTypeReferenceComponent,
	owner schemaComponentRecord,
	resolver *schemaSimpleTypeResolver,
	typeLoc Loc,
	version XSDVersion,
) error {
	if reference.variety == SimpleTypeVarietyAtomicRestriction {
		return nil
	}
	if schemaLocalSimpleDerivationFinalUseSupported(input, reference, owner, resolver) {
		return nil
	}
	var hasExtensionUses bool
	description := "direct-sequence extension local attribute list and union types are not implemented"
	switch extension := owner.complexTypeBody().(type) {
	case *schemaComplexTypeExtensionBodyInput:
		hasExtensionUses = extension != nil && len(extension.attributeUses) > 0
	case *schemaComplexTypeGroupedExtensionBodyInput:
		hasExtensionUses = extension != nil && len(extension.attributeUses) > 0 && owner.element != nil
		description = "anonymous grouped extension local attribute list and union types are not implemented"
	}
	if !hasExtensionUses {
		return nil
	}
	diagnostic := unsupportedSchemaAttributeUse(typeLoc, description, version)
	for _, loc := range resolver.simpleTypeReferenceRelatedLocations(reference) {
		if loc != typeLoc {
			diagnostic.related = append(diagnostic.related, loc)
		}
	}
	return diagnostic
}

func schemaLocalSimpleDerivationFinalUseSupported(input schemaAttributeUseInput, reference schemaSimpleTypeReferenceComponent, owner schemaComponentRecord, resolver *schemaSimpleTypeResolver) bool {
	if input.reference != nil || input.inlineSimple != nil || input.name.Local() != "final" || input.use != AttributeUseOptional {
		return false
	}
	if owner.complexType == nil {
		return false
	}
	if _, ok := owner.complexType.body.(*schemaComplexTypeGroupedExtensionBodyInput); !ok {
		return false
	}
	return schemaSimpleDerivationSetReferenceSupported(reference, resolver)
}

func schemaSimpleDerivationSetReferenceSupported(reference schemaSimpleTypeReferenceComponent, resolver *schemaSimpleTypeResolver) bool {
	if reference.kind != SimpleTypeReferenceNamed || !reference.hasID || reference.name.Namespace() != xsdNamespaceURI || reference.name.Local() != "simpleDerivationSet" || resolver == nil {
		return false
	}
	for index, record := range resolver.records {
		if record.id != reference.id {
			continue
		}
		result := resolver.results[index]
		if !result.present || result.variety != SimpleTypeVarietyUnion || len(result.memberTypes) != 2 {
			return false
		}
		return schemaSimpleDerivationSetMembersSupported(result.memberTypes, resolver)
	}
	return false
}

func schemaSimpleDerivationSetMembersSupported(members []schemaSimpleTypeReferenceComponent, resolver *schemaSimpleTypeResolver) bool {
	first := members[0]
	if first.kind != SimpleTypeReferenceAnonymous || first.anonymous == nil || first.anonymous.variety != SimpleTypeVarietyAtomicRestriction || first.anonymous.atomicKind != schemaSimpleTypeAtomicToken || first.anonymous.baseReference.kind != SimpleTypeReferenceBuiltin || first.anonymous.baseReference.name.Local() != "token" || !schemaStringEnumerationMatches(first.facets, "#all") {
		return false
	}
	second := members[1]
	if second.kind != SimpleTypeReferenceAnonymous || second.anonymous == nil || second.anonymous.variety != SimpleTypeVarietyList || !second.anonymous.hasItemType {
		return false
	}
	item := second.anonymous.itemType
	if item.kind != SimpleTypeReferenceAnonymous || item.anonymous == nil || item.anonymous.variety != SimpleTypeVarietyAtomicRestriction || item.anonymous.atomicKind != schemaSimpleTypeAtomicNMTOKEN || !item.anonymous.hasBaseReference {
		return false
	}
	base := item.anonymous.baseReference
	if base.kind != SimpleTypeReferenceNamed || !base.hasID || base.name.Namespace() != xsdNamespaceURI || base.name.Local() != "derivationControl" {
		return false
	}
	if !schemaStringEnumerationMatches(base.facets, "substitution", "extension", "restriction", "list", "union") {
		return false
	}
	if !schemaDerivationControlReferenceSupported(base, resolver) {
		return false
	}
	return schemaStringEnumerationMatches(item.facets, "list", "union", "restriction") ||
		schemaStringEnumerationMatches(item.facets, "list", "union", "restriction", "extension")
}

func schemaDerivationControlReferenceSupported(reference schemaSimpleTypeReferenceComponent, resolver *schemaSimpleTypeResolver) bool {
	for index, record := range resolver.records {
		if record.id != reference.id {
			continue
		}
		result := resolver.results[index]
		return result.present && result.variety == SimpleTypeVarietyAtomicRestriction && result.atomicKind == schemaSimpleTypeAtomicNMTOKEN && result.hasBaseReference && result.baseReference.kind == SimpleTypeReferenceBuiltin && result.baseReference.name.Namespace() == xsdNamespaceURI && result.baseReference.name.Local() == "NMTOKEN"
	}
	return false
}

func schemaStringEnumerationMatches(facets schemaSimpleTypeFacetVariant, want ...string) bool {
	stringFacets, ok := facets.(schemaStringFacetVariant)
	if !ok {
		return false
	}
	values := stringFacets.enumeration.Values()
	return slices.Equal(values, want)
}

func resolveSchemaAttributeUseTypeReference(
	input schemaAttributeUseInput,
	owner schemaComponentRecord,
	resolver *schemaSimpleTypeResolver,
	typeLoc Loc,
	version XSDVersion,
) (schemaSimpleTypeReferenceComponent, error) {
	if input.inlineSimple != nil {
		reference, err := resolver.resolveReference(schemaSimpleTypeReferenceInput{
			kind:      schemaSimpleTypeAnonymousReferenceInput,
			loc:       typeLoc,
			anonymous: input.inlineSimple,
		}, owner.id.Source(), version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		return reference, nil
	}
	if input.declaredType.IsZero() {
		return schemaSimpleTypeReferenceComponent{}, unsupportedSchemaAttributeUse(
			typeLoc,
			"local attribute declarations without a supported scalar type are not implemented",
			version,
		)
	}
	reference, err := resolver.resolveReference(schemaSimpleTypeReferenceInput{
		kind: schemaSimpleTypeQNameReferenceInput,
		name: input.declaredType,
		loc:  typeLoc,
	}, owner.id.Source(), version)
	if err != nil {
		return schemaSimpleTypeReferenceComponent{}, reframeSchemaAttributeReferenceError(
			&schemaAttributeInput{declaredType: input.declaredType, typeLoc: typeLoc},
			err,
			version,
		)
	}
	return reference, nil
}

func unsupportedSchemaLocalAttributeType(name QName, typeLoc Loc, version XSDVersion) Diagnostic {
	diagnostic := unsupportedSchemaAttributeType(
		&schemaAttributeInput{declaredType: name, typeLoc: typeLoc},
		version,
		fmt.Sprintf("local attribute type %q is not an allowed scalar type", name),
	)
	diagnostic.cause = errors.Join(diagnostic.cause, errSchemaAttributeUseUnsupported)
	return diagnostic
}

func schemaLocalAttributeSimpleTypeSupported(reference schemaSimpleTypeReferenceComponent) bool {
	if reference.variety != SimpleTypeVarietyAtomicRestriction {
		return false
	}
	if _, ok := reference.facets.(schemaBooleanFacetVariant); ok {
		return true
	}
	switch reference.atomicKind {
	case schemaSimpleTypeAtomicInteger, schemaSimpleTypeAtomicDecimal, schemaSimpleTypeAtomicPrecisionDecimal:
		return true
	case schemaSimpleTypeAtomicUnknown,
		schemaSimpleTypeAtomicString,
		schemaSimpleTypeAtomicNormalizedString,
		schemaSimpleTypeAtomicToken,
		schemaSimpleTypeAtomicNMTOKEN,
		schemaSimpleTypeAtomicInt,
		schemaSimpleTypeAtomicShort,
		schemaSimpleTypeAtomicByte,
		schemaSimpleTypeAtomicLong,
		schemaSimpleTypeAtomicUnsignedLong,
		schemaSimpleTypeAtomicNegativeInteger,
		schemaSimpleTypeAtomicNonNegativeInteger,
		schemaSimpleTypeAtomicNonPositiveInteger,
		schemaSimpleTypeAtomicPositiveInteger,
		schemaSimpleTypeAtomicLanguage,
		schemaSimpleTypeAtomicNCName,
		schemaSimpleTypeAtomicAnyURI,
		schemaSimpleTypeAtomicID,
		schemaSimpleTypeAtomicQName:
		return false
	default:
		return false
	}
}

func schemaDirectLocalIDAttributeTypeSupported(reference schemaSimpleTypeReferenceComponent, owner schemaComponentRecord) bool {
	if reference.kind != SimpleTypeReferenceBuiltin && reference.kind != SimpleTypeReferenceNamed {
		return false
	}
	if reference.variety != SimpleTypeVarietyAtomicRestriction || reference.atomicKind != schemaSimpleTypeAtomicID {
		return false
	}
	_, ok := reference.facets.(schemaAtomicFacetVariant)
	return ok && schemaNamedLocalIDAttributeOwnerSupported(owner)
}

func schemaNamedLocalIDAttributeOwnerSupported(owner schemaComponentRecord) bool {
	if schemaNamedLocalAtomicAttributeOwnerSupported(owner) || schemaNamedDirectGroupLocalStringAttributeOwnerSupported(owner) {
		return true
	}
	if owner.complexType == nil {
		return false
	}
	body, ok := owner.complexType.body.(*schemaComplexTypeDirectBodyInput)
	if !ok || body == nil {
		return false
	}
	_, all := body.particle.(*schemaAllParticleInput)
	return all
}

func schemaNamedDirectLocalLanguageAnyURIAttributeTypeSupported(reference schemaSimpleTypeReferenceComponent, owner schemaComponentRecord) bool {
	if reference.kind != SimpleTypeReferenceBuiltin && reference.kind != SimpleTypeReferenceNamed {
		return false
	}
	if reference.variety != SimpleTypeVarietyAtomicRestriction {
		return false
	}
	if reference.atomicKind != schemaSimpleTypeAtomicLanguage && reference.atomicKind != schemaSimpleTypeAtomicAnyURI {
		return false
	}
	if _, ok := reference.facets.(schemaAtomicFacetVariant); !ok {
		return false
	}
	if owner.complexType == nil {
		return false
	}
	return schemaNamedLanguageAnyURIOwnerSupported(owner)
}

func schemaNamedLanguageAnyURIOwnerSupported(owner schemaComponentRecord) bool {
	switch body := owner.complexType.body.(type) {
	case *schemaComplexTypeAttributeOnlyBodyInput:
		return true
	case *schemaComplexTypeDirectBodyInput:
		if body == nil {
			return false
		}
		switch body.particle.(type) {
		case *schemaChoiceParticleInput, *schemaSequenceParticleInput, *schemaAllParticleInput:
			return true
		case *schemaModelGroupReferenceParticleInput:
			return true
		}
	case *schemaComplexTypeGroupedExtensionBodyInput:
		return body != nil
	case *schemaComplexTypeExtensionBodyInput:
		if body == nil {
			return false
		}
		sequence, ok := body.particle.(*schemaSequenceParticleInput)
		return ok && sequence != nil
	}
	return false
}

func schemaNamedDirectLocalTokenFamilyAttributeTypeSupported(reference schemaSimpleTypeReferenceComponent, owner schemaComponentRecord) bool {
	if reference.kind != SimpleTypeReferenceBuiltin && reference.kind != SimpleTypeReferenceNamed {
		return false
	}
	if reference.variety != SimpleTypeVarietyAtomicRestriction || (reference.atomicKind != schemaSimpleTypeAtomicToken && reference.atomicKind != schemaSimpleTypeAtomicNMTOKEN) {
		return false
	}
	if _, ok := reference.facets.(schemaStringFacetVariant); !ok || owner.complexType == nil {
		return false
	}
	switch body := owner.complexType.body.(type) {
	case *schemaComplexTypeAttributeOnlyBodyInput:
		return true
	case *schemaComplexTypeDirectBodyInput:
		if body == nil {
			return false
		}
		switch body.particle.(type) {
		case *schemaChoiceParticleInput, *schemaSequenceParticleInput:
			return true
		case *schemaModelGroupReferenceParticleInput:
			return true
		}
	case *schemaComplexTypeGroupedExtensionBodyInput:
		return body != nil
	case *schemaComplexTypeExtensionBodyInput:
		return schemaNamedSequenceExtensionTokenFamilySupported(body)
	}
	return false
}

func schemaNamedSequenceExtensionTokenFamilySupported(body *schemaComplexTypeExtensionBodyInput) bool {
	if body == nil {
		return false
	}
	sequence, ok := body.particle.(*schemaSequenceParticleInput)
	return ok && sequence != nil
}

func schemaAnonymousSequenceExtensionTokenAnyURIAttributeTypeSupported(reference schemaSimpleTypeReferenceComponent, owner schemaComponentRecord) bool {
	if !schemaAnonymousSequenceExtensionTokenAnyURITypeSupported(reference) || owner.element == nil || owner.element.inlineComplexType == nil || owner.complexType != nil {
		return false
	}
	body, ok := owner.element.inlineComplexType.body.(*schemaComplexTypeExtensionBodyInput)
	if !ok || body == nil {
		return false
	}
	sequence, ok := body.particle.(*schemaSequenceParticleInput)
	if !ok || sequence == nil || len(sequence.particles) == 0 {
		return false
	}
	for _, term := range sequence.particles {
		child, ok := term.(schemaElementParticleInput)
		if !ok || child.reference == nil {
			return false
		}
	}
	return true
}

func schemaAnonymousSequenceExtensionTokenAnyURITypeSupported(reference schemaSimpleTypeReferenceComponent) bool {
	if reference.kind != SimpleTypeReferenceBuiltin || reference.variety != SimpleTypeVarietyAtomicRestriction {
		return false
	}
	if reference.atomicKind == schemaSimpleTypeAtomicToken {
		_, ok := reference.facets.(schemaStringFacetVariant)
		return ok
	}
	if reference.atomicKind == schemaSimpleTypeAtomicAnyURI {
		_, ok := reference.facets.(schemaAtomicFacetVariant)
		return ok
	}
	return false
}

func schemaNamedDirectLocalLongAttributeTypeSupported(reference schemaSimpleTypeReferenceComponent, owner schemaComponentRecord) bool {
	if reference.kind != SimpleTypeReferenceBuiltin && reference.kind != SimpleTypeReferenceNamed {
		return false
	}
	if reference.variety != SimpleTypeVarietyAtomicRestriction || reference.atomicKind != schemaSimpleTypeAtomicLong {
		return false
	}
	if owner.complexType == nil {
		return false
	}
	switch reference.facets.(type) {
	case schemaDigitFacetVariant, schemaIntegerFacetVariant:
	default:
		return false
	}
	switch body := owner.complexType.body.(type) {
	case *schemaComplexTypeAttributeOnlyBodyInput:
		return true
	case *schemaComplexTypeDirectBodyInput:
		if body == nil {
			return false
		}
		switch body.particle.(type) {
		case *schemaChoiceParticleInput, *schemaSequenceParticleInput, *schemaAllParticleInput, *schemaModelGroupReferenceParticleInput:
			return true
		}
	case *schemaComplexTypeExtensionBodyInput:
		if body == nil {
			return false
		}
		_, ok := body.particle.(*schemaSequenceParticleInput)
		return ok
	case *schemaComplexTypeGroupedExtensionBodyInput:
		return body != nil
	}
	return false
}

func schemaNamedLocalBoundedIntegerAttributeTypeSupported(reference schemaSimpleTypeReferenceComponent, owner schemaComponentRecord) bool {
	if reference.kind != SimpleTypeReferenceBuiltin && reference.kind != SimpleTypeReferenceNamed {
		return false
	}
	if reference.variety != SimpleTypeVarietyAtomicRestriction || owner.complexType == nil {
		return false
	}
	if reference.atomicKind != schemaSimpleTypeAtomicShort && reference.atomicKind != schemaSimpleTypeAtomicInt && reference.atomicKind != schemaSimpleTypeAtomicByte && reference.atomicKind != schemaSimpleTypeAtomicUnsignedLong {
		return false
	}
	switch reference.facets.(type) {
	case schemaDigitFacetVariant, schemaIntegerFacetVariant:
	default:
		return false
	}
	if _, ok := owner.complexType.body.(*schemaComplexTypeAttributeOnlyBodyInput); ok {
		return true
	}
	if body, ok := owner.complexType.body.(*schemaComplexTypeGroupedExtensionBodyInput); ok {
		return body != nil
	}
	if body, ok := owner.complexType.body.(*schemaComplexTypeExtensionBodyInput); ok {
		return schemaNamedSequenceExtensionTokenFamilySupported(body)
	}
	if body, ok := owner.complexType.body.(*schemaComplexTypeDirectBodyInput); ok && body != nil {
		switch body.particle.(type) {
		case *schemaChoiceParticleInput, *schemaSequenceParticleInput:
			return true
		}
	}
	return schemaNamedDirectAllLocalStringAttributeOwnerSupported(owner)
}

func schemaNamedLocalNCNameAttributeTypeSupported(reference schemaSimpleTypeReferenceComponent, owner schemaComponentRecord) bool {
	if reference.kind != SimpleTypeReferenceBuiltin && reference.kind != SimpleTypeReferenceNamed {
		return false
	}
	if reference.variety != SimpleTypeVarietyAtomicRestriction || reference.atomicKind != schemaSimpleTypeAtomicNCName {
		return false
	}
	_, ok := reference.facets.(schemaStringFacetVariant)
	return ok && (schemaNamedLocalAtomicAttributeOwnerSupported(owner) || schemaNamedDirectAllLocalStringAttributeOwnerSupported(owner) || schemaNamedDirectGroupLocalStringAttributeOwnerSupported(owner))
}

func schemaNamedLocalNormalizedStringAttributeTypeSupported(reference schemaSimpleTypeReferenceComponent, owner schemaComponentRecord) bool {
	if reference.kind != SimpleTypeReferenceBuiltin && reference.kind != SimpleTypeReferenceNamed {
		return false
	}
	if reference.variety != SimpleTypeVarietyAtomicRestriction || reference.atomicKind != schemaSimpleTypeAtomicNormalizedString {
		return false
	}
	_, ok := reference.facets.(schemaStringFacetVariant)
	return ok && (schemaNamedLocalAtomicAttributeOwnerSupported(owner) || schemaNamedDirectAllLocalStringAttributeOwnerSupported(owner) || schemaNamedDirectGroupLocalStringAttributeOwnerSupported(owner))
}

func schemaNamedLocalQNameAttributeTypeSupported(reference schemaSimpleTypeReferenceComponent, owner schemaComponentRecord) bool {
	if reference.kind != SimpleTypeReferenceBuiltin && reference.kind != SimpleTypeReferenceNamed {
		return false
	}
	if !schemaGlobalQNameAttributeTypeSupported(reference) || owner.complexType == nil {
		return false
	}
	if schemaNamedDirectAllLocalStringAttributeOwnerSupported(owner) || schemaNamedDirectGroupLocalStringAttributeOwnerSupported(owner) {
		return true
	}
	switch body := owner.complexType.body.(type) {
	case *schemaComplexTypeAttributeOnlyBodyInput:
		return body != nil
	case *schemaComplexTypeGroupedExtensionBodyInput:
		return body != nil
	case *schemaComplexTypeExtensionBodyInput:
		return schemaNamedSequenceExtensionTokenFamilySupported(body)
	case *schemaComplexTypeDirectBodyInput:
		if body == nil {
			return false
		}
		switch body.particle.(type) {
		case *schemaChoiceParticleInput, *schemaSequenceParticleInput:
			return true
		}
	}
	return false
}

func schemaNamedDirectGroupLocalStringAttributeOwnerSupported(owner schemaComponentRecord) bool {
	if owner.complexType == nil {
		return false
	}
	body, ok := owner.complexType.body.(*schemaComplexTypeDirectBodyInput)
	if !ok || body == nil {
		return false
	}
	_, group := body.particle.(*schemaModelGroupReferenceParticleInput)
	return group
}

func schemaNamedDirectAllLocalStringAttributeOwnerSupported(owner schemaComponentRecord) bool {
	if owner.complexType == nil {
		return false
	}
	body, ok := owner.complexType.body.(*schemaComplexTypeDirectBodyInput)
	if !ok || body == nil {
		return false
	}
	_, all := body.particle.(*schemaAllParticleInput)
	return all
}

func schemaNamedLocalAtomicAttributeOwnerSupported(owner schemaComponentRecord) bool {
	if owner.complexType == nil {
		return false
	}
	switch body := owner.complexType.body.(type) {
	case *schemaComplexTypeAttributeOnlyBodyInput, *schemaComplexTypeGroupedExtensionBodyInput:
		return true
	case *schemaComplexTypeExtensionBodyInput:
		if body == nil {
			return false
		}
		_, sequence := body.particle.(*schemaSequenceParticleInput)
		return sequence
	case *schemaComplexTypeDirectBodyInput:
		if body == nil {
			return false
		}
		switch body.particle.(type) {
		case *schemaChoiceParticleInput, *schemaSequenceParticleInput:
			return true
		}
	}
	return false
}

func schemaLocalAttributeBoundedPrecisionVariety(reference schemaSimpleTypeReferenceComponent, resolver *schemaSimpleTypeResolver) bool {
	var definition *schemaSimpleTypeComponent
	if reference.kind == SimpleTypeReferenceAnonymous {
		definition = reference.anonymous
	}
	if reference.kind == SimpleTypeReferenceNamed && resolver != nil {
		for index, record := range resolver.records {
			if record.id == reference.id && resolver.results[index].present {
				definition = schemaSimpleTypeComponentFromResult(resolver.results[index], false)
				break
			}
		}
	}
	if definition == nil {
		return false
	}
	if reference.variety == SimpleTypeVarietyList {
		item := definition.itemType
		_, precision := item.facets.(schemaPrecisionDecimalFacetVariant)
		return definition.hasItemType && item.variety == SimpleTypeVarietyAtomicRestriction && precision
	}
	if reference.variety != SimpleTypeVarietyUnion {
		return false
	}
	members := definition.memberTypes
	if len(members) != 2 {
		return false
	}
	_, precision := members[0].facets.(schemaPrecisionDecimalFacetVariant)
	return precision && members[0].variety == SimpleTypeVarietyAtomicRestriction &&
		members[1].variety == SimpleTypeVarietyAtomicRestriction && members[1].atomicKind == schemaSimpleTypeAtomicNegativeInteger
}

func resolveSchemaContextScalarType(
	input *schemaAttributeInput,
	records []schemaComponentRecord,
	referringSource SourceID,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
) (schemaSimpleTypeReferenceComponent, error) {
	if input == nil {
		return schemaSimpleTypeReferenceComponent{}, newSchemaBridgeInvariant(Loc{}, "context scalar type resolution has no type input")
	}
	if simpleTypes.resolver == nil {
		return schemaSimpleTypeReferenceComponent{}, newSchemaBridgeInvariant(input.typeLoc, "context scalar type resolution has no simple type resolver")
	}
	if input.declaredType.IsZero() {
		return schemaSimpleTypeReferenceComponent{}, newSchemaBridgeInvariant(input.typeLoc, "context scalar type resolution has an empty type name")
	}
	if input.declaredType.Namespace() == xsdNamespaceURI {
		return resolveBuiltinSchemaSimpleTypeReference(schemaSimpleTypeReferenceInput{
			kind: schemaSimpleTypeQNameReferenceInput,
			name: input.declaredType,
			loc:  input.typeLoc,
		}, version)
	}
	if len(records) != len(simpleTypes.results) {
		return schemaSimpleTypeReferenceComponent{}, newSchemaBridgeInvariant(input.typeLoc, "context scalar type resolution has incomplete simple type results")
	}
	reference, err := simpleTypes.resolver.resolveReference(schemaSimpleTypeReferenceInput{
		kind: schemaSimpleTypeQNameReferenceInput,
		name: input.declaredType,
		loc:  input.typeLoc,
	}, referringSource, version)
	if err != nil {
		return schemaSimpleTypeReferenceComponent{}, err
	}
	return reference, nil
}

func schemaSimpleContentScalarTypeSupported(reference schemaSimpleTypeReferenceComponent) bool {
	if reference.variety != SimpleTypeVarietyAtomicRestriction {
		return false
	}
	if _, ok := reference.facets.(schemaBooleanFacetVariant); ok {
		return true
	}
	switch reference.atomicKind {
	case schemaSimpleTypeAtomicString,
		schemaSimpleTypeAtomicNormalizedString,
		schemaSimpleTypeAtomicToken,
		schemaSimpleTypeAtomicNMTOKEN,
		schemaSimpleTypeAtomicInteger,
		schemaSimpleTypeAtomicDecimal,
		schemaSimpleTypeAtomicPrecisionDecimal:
		return true
	case schemaSimpleTypeAtomicLanguage, schemaSimpleTypeAtomicAnyURI:
		_, ok := reference.facets.(schemaAtomicFacetVariant)
		return ok
	case schemaSimpleTypeAtomicUnknown,
		schemaSimpleTypeAtomicInt,
		schemaSimpleTypeAtomicShort,
		schemaSimpleTypeAtomicByte,
		schemaSimpleTypeAtomicLong,
		schemaSimpleTypeAtomicUnsignedLong,
		schemaSimpleTypeAtomicNegativeInteger,
		schemaSimpleTypeAtomicNonNegativeInteger,
		schemaSimpleTypeAtomicNonPositiveInteger,
		schemaSimpleTypeAtomicPositiveInteger,
		schemaSimpleTypeAtomicNCName,
		schemaSimpleTypeAtomicID,
		schemaSimpleTypeAtomicQName:
		return false
	default:
		return false
	}
}

func schemaSimpleContentNamedOnlyBaseKind(kind schemaSimpleTypeAtomicKind) string {
	switch kind {
	case schemaSimpleTypeAtomicToken:
		return "token"
	case schemaSimpleTypeAtomicNMTOKEN:
		return "NMTOKEN"
	case schemaSimpleTypeAtomicNormalizedString:
		return "normalizedString"
	case schemaSimpleTypeAtomicLanguage:
		return "language"
	case schemaSimpleTypeAtomicAnyURI:
		return "anyURI"
	case schemaSimpleTypeAtomicUnknown,
		schemaSimpleTypeAtomicString,
		schemaSimpleTypeAtomicInteger,
		schemaSimpleTypeAtomicLong,
		schemaSimpleTypeAtomicInt,
		schemaSimpleTypeAtomicShort,
		schemaSimpleTypeAtomicByte,
		schemaSimpleTypeAtomicUnsignedLong,
		schemaSimpleTypeAtomicNegativeInteger,
		schemaSimpleTypeAtomicNonNegativeInteger,
		schemaSimpleTypeAtomicNonPositiveInteger,
		schemaSimpleTypeAtomicPositiveInteger,
		schemaSimpleTypeAtomicDecimal,
		schemaSimpleTypeAtomicPrecisionDecimal,
		schemaSimpleTypeAtomicNCName,
		schemaSimpleTypeAtomicID,
		schemaSimpleTypeAtomicQName:
		return ""
	default:
		return ""
	}
}

func resolveSchemaSimpleContentExtension(
	input *schemaComplexTypeSimpleContentBodyInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
) (schemaSimpleContentExtension, error) {
	if input == nil {
		return schemaSimpleContentExtension{}, newSchemaBridgeInvariant(owner.loc, "simple-content extension input is nil")
	}
	baseInput := &schemaAttributeInput{declaredType: input.base.name, typeLoc: input.base.loc}
	base, err := resolveSchemaContextScalarType(
		baseInput,
		records,
		owner.id.Source(),
		simpleTypes,
		version,
	)
	if err != nil {
		return schemaSimpleContentExtension{}, reframeSchemaSimpleContentBaseError(
			err,
			input.base,
			version,
		)
	}
	if !schemaSimpleContentScalarTypeSupported(base) {
		return schemaSimpleContentExtension{}, unsupportedSchemaSimpleContentBase(
			input.base.loc,
			fmt.Sprintf("simpleContent base %q is not an implemented scalar type", input.base.name),
			nil,
			version,
			fmt.Errorf("%w: %q", errSchemaSimpleContentBaseUnsupported, input.base.name),
		)
	}
	if schemaSimpleContentNamedOnlyBaseKind(base.atomicKind) != "" {
		finalErr := simpleTypes.resolver.rejectSchemaSimpleTypeFinal(base, schemaSimpleTypeFinalExtension, "simpleContent extension base", input.base.loc, version)
		if finalErr != nil {
			var diagnostic Diagnostic
			if !errors.As(finalErr, &diagnostic) {
				return schemaSimpleContentExtension{}, finalErr
			}
			return schemaSimpleContentExtension{}, newSchemaSimpleContentBaseDiagnostic(
				diagnostic.Code(), input.base.loc, diagnostic.Message(), diagnostic.Related(), version, finalErr,
			)
		}
	}
	extension := schemaSimpleContentExtension{
		base:             input.base.name,
		baseLoc:          input.base.loc,
		typeReference:    base,
		hasTypeReference: true,
	}
	if base.kind == SimpleTypeReferenceNamed {
		if !base.hasID || base.id.IsZero() {
			return schemaSimpleContentExtension{}, newSchemaBridgeInvariant(input.base.loc, "simple-content named base has no component identity")
		}
		extension.typeID = base.id
		extension.hasTypeID = true
	}
	return extension, nil
}

func reframeSchemaSimpleContentBaseError(err error, input schemaSimpleTypeReferenceInput, version XSDVersion) error {
	var diagnostic Diagnostic
	if !errors.As(err, &diagnostic) {
		return err
	}
	if errors.Is(err, errLanguagePolicyMismatch) {
		return err
	}
	if diagnostic.Class() == FailureUnsupported {
		return unsupportedSchemaSimpleContentBase(
			input.loc,
			fmt.Sprintf("simpleContent base %q is not an implemented scalar type", input.name),
			diagnostic.Related(),
			version,
			errors.Join(err, errSchemaSimpleContentBaseUnsupported),
		)
	}
	code := diagnosticSchemaSimpleContentBaseUnresolvedCode
	cause := errSchemaSimpleContentBaseUnresolved
	message := fmt.Sprintf("simpleContent base %q cannot be resolved", input.name)
	if errors.Is(err, errSchemaSimpleTypeBaseWrongKind) {
		code = diagnosticSchemaSimpleContentBaseWrongKindCode
		cause = errSchemaSimpleContentBaseWrongKind
		message = fmt.Sprintf("simpleContent base %q does not name a simple type", input.name)
	}
	if errors.Is(err, errSchemaSimpleTypeBaseAmbiguous) {
		code = diagnosticSchemaSimpleContentBaseAmbiguousCode
		cause = errSchemaSimpleContentBaseAmbiguous
		message = fmt.Sprintf("simpleContent base %q is ambiguous", input.name)
	}
	return newSchemaSimpleContentBaseDiagnostic(code, input.loc, message, diagnostic.Related(), version, errors.Join(err, cause))
}

func unsupportedSchemaAttributeUse(loc Loc, message string, version XSDVersion) Diagnostic {
	feature, ok := LookupUnsupportedFeature(FeatureSchemaSyntax)
	if !ok {
		return newDiagnostic(
			FailureInternal,
			diagnosticUnregisteredFeatureCode,
			loc,
			"schema syntax feature is not registered",
			fmt.Errorf("%w: %s", errSchemaAttributeUseUnsupported, message),
		)
	}
	diagnostic := newUnsupportedForVersionWithCause(
		feature,
		UnsupportedSchemaSyntaxCode,
		loc,
		message,
		version,
		fmt.Errorf("%w: %s", errSchemaAttributeUseUnsupported, message),
	)
	if diagnostic.Class() == FailureUnsupported {
		diagnostic.specRef = schemaAttributeUseSpecRef(version)
	}
	return diagnostic
}

func newSchemaAttributeReferenceDiagnostic(code string, loc Loc, message string, related []Loc, version XSDVersion, cause error) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    code,
		loc:     loc,
		message: message,
		related: append([]Loc(nil), related...),
		specRef: schemaAttributeUseResolveSpecRef(version),
		cause:   cause,
	}
}

func schemaAttributeUseResolveSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaAttributeUseResolveXSD10SpecRef
	}
	return schemaAttributeUseResolveXSD11SpecRef
}

func newSchemaSimpleContentBaseDiagnostic(code string, loc Loc, message string, related []Loc, version XSDVersion, cause error) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    code,
		loc:     loc,
		message: message,
		related: append([]Loc(nil), related...),
		specRef: schemaSimpleContentSpecRef(version),
		cause:   cause,
	}
}

func schemaSimpleContentSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaSimpleContentXSD10SpecRef
	}
	return schemaSimpleContentXSD11SpecRef
}

func unsupportedSchemaSimpleContentBase(loc Loc, message string, related []Loc, version XSDVersion, cause error) Diagnostic {
	feature, ok := LookupUnsupportedFeature(FeatureSchemaSyntax)
	if !ok {
		return newDiagnostic(
			FailureInternal,
			diagnosticUnregisteredFeatureCode,
			loc,
			"schema syntax feature is not registered",
			cause,
		)
	}
	diagnostic := newUnsupportedForVersionWithCause(feature, UnsupportedSchemaSyntaxCode, loc, message, version, cause)
	if diagnostic.Class() == FailureUnsupported {
		diagnostic.specRef = schemaSimpleContentSpecRef(version)
		diagnostic.related = append([]Loc(nil), related...)
	}
	return diagnostic
}

func resolveSchemaAttributeReferenceUse(
	input schemaAttributeUseInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	attributes []schemaAttributeTypeResult,
	version XSDVersion,
) (AttributeReferenceUse, error) {
	if input.reference == nil {
		return AttributeReferenceUse{}, newSchemaBridgeInvariant(input.loc, "attribute reference input is nil")
	}
	reference := input.reference
	candidates := byName[reference.name]
	if len(candidates) == 0 {
		return AttributeReferenceUse{}, newSchemaAttributeReferenceDiagnostic(
			diagnosticSchemaAttributeReferenceUnresolvedCode,
			reference.loc,
			fmt.Sprintf("attribute reference %q is unresolved", reference.name),
			nil,
			version,
			errSchemaAttributeReferenceUnresolved,
		)
	}
	attributeCandidates, err := schemaAttributeReferenceAttributeCandidates(candidates, records, reference.loc)
	if err != nil {
		return AttributeReferenceUse{}, err
	}
	if len(attributeCandidates) == 0 {
		return AttributeReferenceUse{}, newSchemaAttributeReferenceDiagnostic(
			diagnosticSchemaAttributeReferenceWrongKindCode,
			reference.loc,
			fmt.Sprintf("attribute reference %q does not name a global attribute declaration", reference.name),
			schemaComponentLocations(records, candidates),
			version,
			errSchemaAttributeReferenceWrongKind,
		)
	}
	visible, err := schemaAttributeReferenceVisibleCandidates(attributeCandidates, owner, records, visibleSources)
	if err != nil {
		return AttributeReferenceUse{}, err
	}
	if len(visible) == 0 {
		return AttributeReferenceUse{}, schemaAttributeReferenceVisibilityDiagnostic(reference, owner, records, attributeCandidates, version)
	}
	if len(visible) > 1 {
		return AttributeReferenceUse{}, newSchemaAttributeReferenceDiagnostic(
			diagnosticSchemaAttributeReferenceAmbiguousCode,
			reference.loc,
			fmt.Sprintf("attribute reference %q is ambiguous", reference.name),
			schemaComponentLocations(records, visible),
			version,
			errSchemaAttributeReferenceAmbiguous,
		)
	}
	target := visible[0]
	if target < 0 || target >= len(attributes) {
		return AttributeReferenceUse{}, newSchemaBridgeInvariant(reference.loc, "attribute reference target result is out of range")
	}
	if !attributes[target].present {
		return AttributeReferenceUse{}, unsupportedSchemaAttributeReference(
			reference.loc,
			fmt.Sprintf("attribute reference %q targets an untyped or unsupported global attribute", reference.name),
			schemaComponentLocations(records, []int{target}),
			version,
		)
	}
	if !schemaLocalAttributeSimpleTypeSupported(attributes[target].typeReference) {
		return AttributeReferenceUse{}, unsupportedSchemaAttributeReference(
			reference.loc,
			fmt.Sprintf("attribute reference %q targets a global attribute with an unsupported scalar type", reference.name),
			schemaComponentLocations(records, []int{target}),
			version,
		)
	}
	return AttributeReferenceUse{facts: &schemaAttributeReferenceUse{
		loc:      input.loc,
		name:     reference.name,
		refLoc:   reference.loc,
		use:      input.use,
		useLoc:   input.useLoc,
		targetID: records[target].id,
	}}, nil
}

func schemaAttributeReferenceAttributeCandidates(candidates []int, records []schemaComponentRecord, loc Loc) ([]int, error) {
	attributeCandidates := make([]int, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate < 0 || candidate >= len(records) {
			return nil, newSchemaBridgeInvariant(loc, "attribute reference lookup has an invalid record index")
		}
		if records[candidate].kind != ComponentKindAttributeDeclaration {
			continue
		}
		attributeCandidates = append(attributeCandidates, candidate)
	}
	return attributeCandidates, nil
}

func schemaAttributeReferenceVisibleCandidates(
	attributeCandidates []int,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	visibleSources map[SourceID][]SourceID,
) ([]int, error) {
	available, ok := visibleSources[owner.id.Source()]
	if !ok {
		return nil, newSchemaBridgeInvariant(owner.loc, "attribute reference owner has no visibility entry")
	}
	visible := make([]int, 0, len(attributeCandidates))
	for _, candidate := range attributeCandidates {
		if sourceIDInList(available, records[candidate].id.Source()) {
			visible = append(visible, candidate)
		}
	}
	return visible, nil
}

func schemaAttributeReferenceVisibilityDiagnostic(
	reference *schemaAttributeReferenceInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	attributeCandidates []int,
	version XSDVersion,
) error {
	related := schemaComponentLocations(records, attributeCandidates)
	if reference.name.Namespace() != owner.name.Namespace() {
		return newSchemaAttributeReferenceDiagnostic(
			diagnosticSchemaAttributeReferenceNamespaceCode,
			reference.loc,
			fmt.Sprintf("attribute reference %q names a namespace that is not imported into %q", reference.name, owner.name.Namespace()),
			related,
			version,
			errSchemaAttributeReferenceNamespace,
		)
	}
	return newSchemaAttributeReferenceDiagnostic(
		diagnosticSchemaAttributeReferenceUnresolvedCode,
		reference.loc,
		fmt.Sprintf("attribute reference %q is not visible from its schema document", reference.name),
		related,
		version,
		errSchemaAttributeReferenceUnresolved,
	)
}

func unsupportedSchemaAttributeReference(loc Loc, message string, related []Loc, version XSDVersion) Diagnostic {
	feature, ok := LookupUnsupportedFeature(FeatureSchemaSyntax)
	if !ok {
		return newDiagnostic(
			FailureInternal,
			diagnosticUnregisteredFeatureCode,
			loc,
			"schema syntax feature is not registered",
			fmt.Errorf("%w: %s", errSchemaAttributeReferenceUnsupported, message),
		)
	}
	diagnostic := newUnsupportedForVersionWithCause(
		feature,
		UnsupportedSchemaSyntaxCode,
		loc,
		message,
		version,
		fmt.Errorf("%w: %s", errSchemaAttributeReferenceUnsupported, message),
	)
	if diagnostic.Class() == FailureUnsupported {
		diagnostic.specRef = schemaAttributeUseSpecRef(version)
		diagnostic.related = append([]Loc(nil), related...)
	}
	return diagnostic
}

func rejectDuplicateSchemaAttributeUses(inputs []schemaAttributeUseInput, version XSDVersion) error {
	firstByName := make(map[QName]Loc, len(inputs))
	for _, input := range inputs {
		name := input.name
		if input.reference != nil {
			name = input.reference.name
		}
		if name.IsZero() {
			return newSchemaBridgeInvariant(input.loc, "attribute use has no expanded name")
		}
		first, ok := firstByName[name]
		if ok {
			return newSchemaAttributeUseDuplicateDiagnostic(input.loc, name, first, version)
		}
		firstByName[name] = input.loc
	}
	return nil
}

func newSchemaAttributeUseDuplicateDiagnostic(loc Loc, name QName, first Loc, version XSDVersion) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    diagnosticSchemaAttributeUseDuplicateCode,
		loc:     loc,
		message: fmt.Sprintf("attribute use %q is duplicated", name),
		related: []Loc{first},
		specRef: schemaAttributeUseSpecRef(version),
		cause:   errSchemaAttributeUseDuplicate,
	}
}

func newSchemaAttributeUseIDDuplicateDiagnostic(loc, first Loc) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    diagnosticSchemaAttributeUseIDDuplicateCode,
		loc:     loc,
		message: "XSD 1.0 complex type has multiple effective ID attribute uses",
		related: []Loc{first},
		specRef: "xsd10-structures#ct-props-correct",
		cause:   errSchemaAttributeUseIDDuplicate,
	}
}

//nolint:gocognit // Keep final, completed-base composition, wildcard, and effective-use gates in phase order.
func (resolver *schemaComplexTypeResolver) resolveExtensionBase(
	input schemaComplexTypeReferenceInput,
	ownerIndex int,
	group bool,
	derived Particle,
	derivedUses []AttributeUse,
) (schemaComplexTypeReferenceComponent, schemaAnyAttributeResult, bool, error) {
	owner := resolver.records[ownerIndex]
	candidate, reference, base, err := resolver.resolveExtensionBaseFacts(input, ownerIndex)
	if err != nil {
		return schemaComplexTypeReferenceComponent{}, schemaAnyAttributeResult{}, false, err
	}
	if _, deferred := base.body.(*schemaComplexTypeExcludedGroupBodyResult); deferred {
		return reference, schemaAnyAttributeResult{}, true, nil
	}
	var composed bool
	var inherited schemaAnyAttributeResult
	if owner.complexType != nil && group {
		content, baseUses, ok := schemaComposeOptionalReferenceSequenceUseBase(base.body, derived)
		if ok {
			composed = true
			inherited, err = resolver.representableInheritedWildcard(content.wildcard, resolver.records[candidate].loc, input.loc)
			if err == nil {
				err = resolver.checkComposedAttributeUses(baseUses, derivedUses)
			}
			if err == nil {
				err = resolver.rejectComposedAttributeReferences(baseUses, derivedUses, resolver.records[candidate].loc)
			}
			if err == nil {
				if useLoc, found := schemaGroupedNamedBoundedUseLoc(derivedUses); found {
					err = resolver.unsupportedExtensionBase(
						input.loc,
						"named bounded integer uses over an inherited attribute base are not implemented",
						[]Loc{resolver.records[candidate].loc, useLoc},
						fmt.Errorf("%w: named bounded integer attribute-use composition", errSchemaComplexTypeBaseUnsupported),
					)
				}
			}
			if err == nil {
				if useLoc, found := schemaGroupedNamedQNameUseLoc(derivedUses); found {
					err = resolver.unsupportedExtensionBase(
						input.loc,
						"QName uses over an inherited attribute base are not implemented",
						[]Loc{resolver.records[candidate].loc, useLoc},
						fmt.Errorf("%w: QName attribute-use composition", errSchemaComplexTypeBaseUnsupported),
					)
				}
			}
		}
	}
	if owner.complexType != nil && group && len(derivedUses) == 0 && !composed {
		content, ok := schemaComposeOptionalReferenceSequenceBase(base.body, derived)
		if ok {
			composed = true
			inherited, err = resolver.representableInheritedWildcard(content.wildcard, resolver.records[candidate].loc, input.loc)
		}
	}
	if !composed {
		inherited, err = resolver.extensionBaseFacts(base.body, resolver.records[candidate].loc, input.loc)
	}
	if err != nil {
		return schemaComplexTypeReferenceComponent{}, schemaAnyAttributeResult{}, false, err
	}
	return reference, inherited, false, nil
}

func (resolver *schemaComplexTypeResolver) resolveExtensionBaseFacts(input schemaComplexTypeReferenceInput, ownerIndex int) (int, schemaComplexTypeReferenceComponent, schemaComplexTypeResult, error) {
	owner := resolver.records[ownerIndex]
	candidate, reference, err := resolveSchemaComplexTypeExtensionReference(
		input,
		owner,
		resolver.records,
		resolver.byName,
		resolver.visibleSources,
		resolver.version,
	)
	if err != nil {
		return -1, schemaComplexTypeReferenceComponent{}, schemaComplexTypeResult{}, err
	}
	if resolver.state[candidate] == 1 {
		return -1, schemaComplexTypeReferenceComponent{}, schemaComplexTypeResult{}, resolver.cycleDiagnostic(candidate, input.loc)
	}
	if resolveErr := resolver.resolve(candidate); resolveErr != nil {
		return -1, schemaComplexTypeReferenceComponent{}, schemaComplexTypeResult{}, resolveErr
	}
	base := resolver.results[candidate]
	if !base.present || base.body == nil {
		return -1, schemaComplexTypeReferenceComponent{}, schemaComplexTypeResult{}, newSchemaBridgeInvariant(
			input.loc,
			"extension base has no completed complex type result",
		)
	}
	if finalErr := resolver.rejectExtensionFinal(base, reference.name, input.loc); finalErr != nil {
		return -1, schemaComplexTypeReferenceComponent{}, schemaComplexTypeResult{}, finalErr
	}
	reference.id = resolver.records[candidate].id
	reference.hasID = true
	return candidate, reference, base, nil
}

// The authored base keeps its uses. Composition checks only the completed
// one-ID, optional-reference sequence boundary used by the annotated chain.
func schemaComposeOptionalReferenceSequenceUseBase(body schemaComplexTypeBodyResult, derived Particle) (schemaEffectiveExtensionContent, []AttributeUse, bool) {
	base, ok := body.(*schemaComplexTypeExtensionBodyResult)
	if !ok || base == nil || len(base.attributeUses) != 1 {
		return schemaEffectiveExtensionContent{}, nil, false
	}
	use, ok := base.attributeUses[0].(LocalAttributeUse)
	if !ok || use.Use() != AttributeUseOptional || use.facts == nil || use.facts.typeReference.atomicKind != schemaSimpleTypeAtomicID {
		return schemaEffectiveExtensionContent{}, nil, false
	}
	content, ok := schemaComposeOptionalReferenceSequenceParticle(base.particle, base.anyAttribute, derived)
	if !ok {
		return schemaEffectiveExtensionContent{}, nil, false
	}
	return content, base.attributeUses, true
}

func schemaGroupedNamedBoundedUseLoc(uses []AttributeUse) (Loc, bool) {
	for _, use := range uses {
		local, ok := use.(LocalAttributeUse)
		if !ok || local.facts == nil {
			continue
		}
		reference := local.facts.typeReference
		if reference.kind != SimpleTypeReferenceNamed || reference.variety != SimpleTypeVarietyAtomicRestriction {
			continue
		}
		if reference.atomicKind != schemaSimpleTypeAtomicShort && reference.atomicKind != schemaSimpleTypeAtomicInt && reference.atomicKind != schemaSimpleTypeAtomicByte && reference.atomicKind != schemaSimpleTypeAtomicUnsignedLong {
			continue
		}
		return local.Loc(), true
	}
	return Loc{}, false
}

func schemaGroupedNamedQNameUseLoc(uses []AttributeUse) (Loc, bool) {
	for _, use := range uses {
		local, ok := use.(LocalAttributeUse)
		if !ok || local.facts == nil {
			continue
		}
		if local.facts.typeReference.atomicKind == schemaSimpleTypeAtomicQName {
			return local.Loc(), true
		}
	}
	return Loc{}, false
}

func (resolver *schemaComplexTypeResolver) checkComposedAttributeUses(baseUses, derivedUses []AttributeUse) error {
	var firstID Loc
	for _, use := range baseUses {
		var err error
		firstID, err = schemaAttributeUseIDCardinality(firstID, use, resolver.version)
		if err != nil {
			return err
		}
	}
	for _, use := range derivedUses {
		for _, inherited := range baseUses {
			if use.Name() == inherited.Name() {
				return newSchemaAttributeUseDuplicateDiagnostic(use.Loc(), use.Name(), inherited.Loc(), resolver.version)
			}
		}
		var err error
		firstID, err = schemaAttributeUseIDCardinality(firstID, use, resolver.version)
		if err != nil {
			return err
		}
	}
	return nil
}

func (resolver *schemaComplexTypeResolver) rejectComposedAttributeReferences(baseUses, derivedUses []AttributeUse, baseLoc Loc) error {
	for _, use := range derivedUses {
		reference, ok := use.(AttributeReferenceUse)
		if !ok {
			continue
		}
		return newSchemaComplexTypeUnsupportedWithSpec(
			reference.RefLoc(),
			"inherited attribute-reference composition is not implemented",
			[]Loc{baseLoc, baseUses[0].Loc()},
			resolver.version,
			fmt.Errorf("%w: attribute reference composition", errSchemaComplexTypeBaseUnsupported),
			schemaAttributeUseSpecRef(resolver.version),
		)
	}
	return nil
}

// This phase value records the ordered source particles used by the bounded
// extension mapping. It is not published as a particle with a synthetic Loc.
type schemaEffectiveExtensionContent struct {
	base     SequenceParticle
	derived  Particle
	wildcard schemaAnyAttributeResult
}

func schemaComposeOptionalReferenceSequenceBase(body schemaComplexTypeBodyResult, derived Particle) (schemaEffectiveExtensionContent, bool) {
	var particle Particle
	var wildcard schemaAnyAttributeResult
	switch base := body.(type) {
	case *schemaComplexTypeDirectBodyResult:
		if base == nil || len(base.attributeUses) != 0 {
			return schemaEffectiveExtensionContent{}, false
		}
		particle, wildcard = base.particle, base.anyAttribute
	case *schemaComplexTypeExtensionBodyResult:
		if base == nil || len(base.attributeUses) != 0 {
			return schemaEffectiveExtensionContent{}, false
		}
		particle, wildcard = base.particle, base.anyAttribute
	default:
		return schemaEffectiveExtensionContent{}, false
	}
	return schemaComposeOptionalReferenceSequenceParticle(particle, wildcard, derived)
}

func schemaComposeOptionalReferenceSequenceParticle(particle Particle, wildcard schemaAnyAttributeResult, derived Particle) (schemaEffectiveExtensionContent, bool) {
	sequence, ok := particle.(SequenceParticle)
	if !ok || !sequence.Occurrences().IsDefault() {
		return schemaEffectiveExtensionContent{}, false
	}
	members := sequence.Particles()
	if len(members) != 1 {
		return schemaEffectiveExtensionContent{}, false
	}
	reference, ok := members[0].(ElementReferenceParticle)
	if !ok || reference.Occurrences().String() != "0/1" {
		return schemaEffectiveExtensionContent{}, false
	}
	if derived != nil {
		if _, ok := derived.(ModelGroupReferenceParticle); !ok {
			return schemaEffectiveExtensionContent{}, false
		}
	}
	return schemaEffectiveExtensionContent{base: sequence, derived: derived, wildcard: wildcard}, true
}

func (resolver *schemaComplexTypeResolver) rejectExtensionFinal(base schemaComplexTypeResult, name QName, loc Loc) error {
	if base.final.set&schemaComplexTypeFinalExtension == 0 {
		return nil
	}
	return newSchemaComplexTypeExtensionBaseDiagnostic(
		loc,
		fmt.Sprintf("complex type extension base %q prohibits extension derivation", name),
		[]Loc{base.final.loc},
		resolver.version,
		fmt.Errorf("%w: extension is prohibited by base final", errSchemaComplexTypeBaseUnsupported),
	)
}

func (resolver *schemaComplexTypeResolver) extensionBaseFacts(
	body schemaComplexTypeBodyResult,
	baseLoc Loc,
	baseReferenceLoc Loc,
) (schemaAnyAttributeResult, error) {
	switch typed := body.(type) {
	case *schemaComplexTypeEmptyBodyResult:
		if typed == nil {
			return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "empty extension base result is nil")
		}
		return resolver.representableInheritedWildcard(typed.anyAttribute, baseLoc, baseReferenceLoc)
	case *schemaComplexTypeAttributeOnlyBodyResult:
		if typed == nil {
			return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "attribute-only extension base result is nil")
		}
		return schemaAnyAttributeResult{}, resolver.unsupportedExtensionBase(
			baseReferenceLoc,
			"named complex type extension base has attribute uses",
			[]Loc{baseLoc},
			fmt.Errorf("%w: attribute-use composition", errSchemaComplexTypeBaseUnsupported),
		)
	case *schemaComplexTypeSimpleContentBodyResult:
		if typed == nil {
			return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "simple-content extension base result is nil")
		}
		return schemaAnyAttributeResult{}, resolver.unsupportedExtensionBase(
			baseReferenceLoc,
			"named complex type extension base has simple content",
			[]Loc{baseLoc},
			fmt.Errorf("%w: simple-content composition", errSchemaComplexTypeBaseUnsupported),
		)
	case *schemaComplexTypeRestrictionBodyResult:
		if typed == nil {
			return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "restriction extension base result is nil")
		}
		if typed.base.kind != ComplexTypeReferenceBuiltin || typed.base.name.Namespace() != xsdNamespaceURI || typed.base.name.Local() != "anyType" {
			return schemaAnyAttributeResult{}, resolver.unsupportedExtensionBase(
				baseReferenceLoc,
				"named complex type extension base has unsupported restriction composition",
				[]Loc{baseLoc, typed.restrictionLoc},
				fmt.Errorf("%w: restriction composition", errSchemaComplexTypeBaseUnsupported),
			)
		}
		return resolver.representableInheritedWildcard(typed.anyAttribute, baseLoc, baseReferenceLoc)
	case *schemaComplexTypeDirectBodyResult:
		if typed == nil {
			return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "direct extension base result is nil")
		}
		related := []Loc{baseLoc, typed.particle.Loc()}
		return schemaAnyAttributeResult{}, resolver.unsupportedExtensionBase(
			baseReferenceLoc,
			"named complex type extension base has nonempty content",
			related,
			fmt.Errorf("%w: %w", errSchemaComplexTypeBaseUnsupported, errSchemaComplexTypeBaseNonEmpty),
		)
	case *schemaComplexTypeExtensionBodyResult:
		return schemaAnyAttributeResult{}, resolver.unsupportedExtensionCompositionBase(typed, baseLoc, baseReferenceLoc)
	case *schemaComplexTypeGroupedExtensionBodyResult:
		return resolver.unsupportedGroupedExtensionBase(typed, baseLoc, baseReferenceLoc)
	default:
		return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "extension base has an unknown completed body")
	}
}

func (resolver *schemaComplexTypeResolver) unsupportedExtensionCompositionBase(
	body *schemaComplexTypeExtensionBodyResult,
	baseLoc Loc,
	baseReferenceLoc Loc,
) error {
	if body == nil {
		return newSchemaBridgeInvariant(baseLoc, "extension extension base result is nil")
	}
	related := []Loc{baseLoc, body.extensionLoc}
	if !body.particleIsNil() {
		related = append(related, body.particleLoc())
	}
	return resolver.unsupportedExtensionBase(
		baseReferenceLoc,
		"named complex type extension base has unsupported extension composition",
		related,
		fmt.Errorf("%w: extension composition", errSchemaComplexTypeBaseUnsupported),
	)
}

func (resolver *schemaComplexTypeResolver) unsupportedGroupedExtensionBase(
	body *schemaComplexTypeGroupedExtensionBodyResult,
	baseLoc, baseReferenceLoc Loc,
) (schemaAnyAttributeResult, error) {
	if body == nil {
		return schemaAnyAttributeResult{}, newSchemaBridgeInvariant(baseLoc, "grouped extension base result is nil")
	}
	related := []Loc{baseLoc, body.extensionLoc}
	if direct, ok := body.content.(*schemaComplexTypeDirectBodyResult); ok && direct.particle != nil {
		related = append(related, direct.particle.Loc())
	}
	return schemaAnyAttributeResult{}, resolver.unsupportedExtensionBase(
		baseReferenceLoc,
		"named complex type extension base has unsupported grouped extension composition",
		related,
		fmt.Errorf("%w: grouped extension composition", errSchemaComplexTypeBaseUnsupported),
	)
}

func (resolver *schemaComplexTypeResolver) representableInheritedWildcard(
	wildcard schemaAnyAttributeResult,
	baseLoc Loc,
	baseReferenceLoc Loc,
) (schemaAnyAttributeResult, error) {
	if !wildcard.present {
		return schemaAnyAttributeResult{}, nil
	}
	if wildcard.namespaceConstraint.lexical == "##other" && wildcard.processContents == "lax" {
		return wildcard, nil
	}
	return schemaAnyAttributeResult{}, resolver.unsupportedExtensionBase(
		baseReferenceLoc,
		"named complex type extension base has an unrepresentable attribute wildcard",
		[]Loc{baseLoc, wildcard.loc},
		fmt.Errorf("%w: attribute wildcard", errSchemaComplexTypeBaseUnsupported),
	)
}

func (resolver *schemaComplexTypeResolver) unsupportedExtensionBase(loc Loc, message string, related []Loc, cause error) error {
	return newSchemaComplexTypeUnsupportedWithSpec(
		loc,
		message,
		related,
		resolver.version,
		cause,
		schemaComplexTypeExtensionSpecRef(resolver.version),
	)
}

func (resolver *schemaComplexTypeResolver) cycleDiagnostic(target int, edgeLoc Loc) error {
	return newSchemaComplexTypeExtensionBaseDiagnostic(
		edgeLoc,
		"named complex type extension bases form a cycle",
		resolver.cycleRelatedBaseLocations(target, edgeLoc),
		resolver.version,
		errSchemaComplexTypeBaseCycle,
	)
}

func (resolver *schemaComplexTypeResolver) restrictionCycleDiagnostic(target int, edgeLoc Loc) error {
	return newSchemaComplexTypeBaseDiagnostic(edgeLoc,
		"named complex type restriction bases form a cycle",
		resolver.cycleRelatedBaseLocations(target, edgeLoc), resolver.version,
		errSchemaComplexTypeBaseCycle)
}

//nolint:gocognit // Keep base locations in resolver-stack order across both derivation forms.
func (resolver *schemaComplexTypeResolver) cycleRelatedBaseLocations(target int, edgeLoc Loc) []Loc {
	start := 0
	for index, node := range resolver.stack {
		if node == target {
			start = index
			break
		}
	}
	related := make([]Loc, 0, len(resolver.stack)-start+1)
	for _, node := range resolver.stack[start:] {
		var baseLoc Loc
		switch body := resolver.records[node].complexTypeBody().(type) {
		case *schemaComplexTypeExtensionBodyInput:
			if body != nil {
				baseLoc = body.base.loc
			}
		case *schemaComplexTypeGroupedExtensionBodyInput:
			if body != nil {
				baseLoc = body.base.loc
			}
		case *schemaComplexTypeSimpleContentBodyInput:
			if body != nil {
				baseLoc = body.base.loc
			}
		case *schemaComplexTypeRestrictionBodyInput:
			if body != nil {
				baseLoc = body.base.loc
			}
		}
		if baseLoc.IsZero() || baseLoc == edgeLoc {
			continue
		}
		related = append(related, baseLoc)
	}
	return related
}

func (resolver *schemaComplexTypeResolver) simpleContentCycleDiagnostic(target int, edgeLoc Loc) error {
	return newSchemaSimpleContentBaseDiagnostic(
		diagnosticSchemaSimpleContentBaseUnresolvedCode,
		edgeLoc,
		"simpleContent complex bases form a cycle",
		resolver.cycleRelatedBaseLocations(target, edgeLoc),
		resolver.version,
		errors.Join(errSchemaComplexTypeBaseCycle, errSchemaSimpleContentBaseUnresolved),
	)
}

func (body *schemaComplexTypeExtensionBodyResult) particleIsNil() bool {
	return body == nil || body.particle == nil
}

func (body *schemaComplexTypeExtensionBodyResult) particleLoc() Loc {
	if body == nil || body.particle == nil {
		return Loc{}
	}
	return body.particle.Loc()
}

func schemaAnyAttributeResultFromInput(input *schemaAnyAttributeInput, owner schemaComponentRecord) (schemaAnyAttributeResult, error) {
	if input == nil {
		return schemaAnyAttributeResult{}, nil
	}
	namespace, err := schemaAnyAttributeQNameNamespace(input, owner.name.Namespace())
	if err != nil {
		return schemaAnyAttributeResult{}, err
	}
	return schemaAnyAttributeResult{
		present:             true,
		loc:                 input.loc,
		namespaceConstraint: namespace,
		qnameConstraint:     sortedSchemaWildcardQNameConstraint(input.qnameConstraint),
		processContents:     input.processContents,
		processContentsLoc:  input.processContentsLoc,
	}, nil
}

func schemaAnyAttributeQNameNamespace(input *schemaAnyAttributeInput, ownerNamespace string) (schemaWildcardNamespaceConstraint, error) {
	namespace := resolveSchemaWildcardNamespaceConstraint(input.namespaceConstraint, ownerNamespace)
	for _, name := range input.qnameConstraint.names {
		if schemaWildcardNamespaceAllowsQName(namespace, name, ownerNamespace) {
			continue
		}
		return schemaWildcardNamespaceConstraint{}, newSchemaAnyAttributeQNameNamespaceDiagnostic(input, name, ownerNamespace)
	}
	return namespace, nil
}

//nolint:gocognit,funlen // Keep QName, visibility, kind, and built-in precedence together.
func resolveSchemaComplexTypeReference(
	input schemaComplexTypeReferenceInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	version XSDVersion,
) (int, schemaComplexTypeReferenceComponent, error) {
	if input.kind != schemaComplexTypeQNameReferenceInput {
		return -1, schemaComplexTypeReferenceComponent{}, newSchemaBridgeInvariant(input.loc, "complex type base reference has an unknown kind")
	}
	if input.name.IsZero() {
		return -1, schemaComplexTypeReferenceComponent{}, newSchemaBridgeInvariant(input.loc, "complex type base reference is empty")
	}
	if input.name.Namespace() == xsdNamespaceURI && input.name.Local() == "anyType" {
		return -1, schemaComplexTypeReferenceComponent{
			kind: ComplexTypeReferenceBuiltin,
			name: input.name,
			loc:  input.loc,
		}, nil
	}
	if input.name.Namespace() == xsdNamespaceURI {
		var knownBuiltin bool
		_, builtinErr := resolveBuiltinSchemaSimpleTypeReferenceWithKnown(schemaSimpleTypeReferenceInput{
			kind: schemaSimpleTypeQNameReferenceInput, name: input.name, loc: input.loc,
		}, XSDVersion11, &knownBuiltin)
		if builtinErr != nil && !errors.Is(builtinErr, ErrUnsupported) {
			return -1, schemaComplexTypeReferenceComponent{}, fmt.Errorf("classify complex type restriction base %q: %w", input.name, builtinErr)
		}
		if knownBuiltin {
			return -1, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeBaseDiagnostic(
				input.loc,
				fmt.Sprintf("complex type restriction base %q names a built-in simple type", input.name),
				nil,
				version,
				fmt.Errorf("%w: %q", errSchemaComplexTypeBaseWrongKind, input.name),
			)
		}
	}

	candidates := byName[input.name]
	if len(candidates) == 0 {
		return -1, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeBaseDiagnostic(
			input.loc,
			fmt.Sprintf("complex type restriction base %q cannot be resolved", input.name),
			nil,
			version,
			fmt.Errorf("%w: %q", errSchemaComplexTypeBaseUnresolved, input.name),
		)
	}
	visibleCandidates, err := schemaVisibleCandidates(candidates, owner.id.Source(), records, visibleSources, input.loc)
	if err != nil {
		return -1, schemaComplexTypeReferenceComponent{}, err
	}
	if len(visibleCandidates) == 0 {
		return -1, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeBaseDiagnostic(
			input.loc,
			fmt.Sprintf("complex type restriction base %q is not visible from its schema document", input.name),
			schemaComponentLocations(records, candidates),
			version,
			fmt.Errorf("%w: %q", errSchemaComplexTypeBaseUnresolved, input.name),
		)
	}
	typeCandidates := make([]int, 0, len(visibleCandidates))
	for _, candidate := range visibleCandidates {
		kind := records[candidate].kind
		if kind != ComponentKindSimpleTypeDefinition && kind != ComponentKindComplexTypeDefinition {
			continue
		}
		typeCandidates = append(typeCandidates, candidate)
	}
	if len(typeCandidates) > 1 {
		return -1, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeBaseDiagnostic(
			input.loc,
			fmt.Sprintf("complex type restriction base %q is ambiguous", input.name),
			schemaComponentLocations(records, typeCandidates),
			version,
			fmt.Errorf("%w: %q", errSchemaComplexTypeBaseAmbiguous, input.name),
		)
	}
	if len(typeCandidates) == 0 {
		return -1, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeBaseDiagnostic(
			input.loc,
			fmt.Sprintf("complex type restriction base %q does not name a type definition", input.name),
			schemaComponentLocations(records, visibleCandidates),
			version,
			fmt.Errorf("%w: %q", errSchemaComplexTypeBaseWrongKind, input.name),
		)
	}
	candidate := typeCandidates[0]
	if records[candidate].kind == ComponentKindComplexTypeDefinition {
		if records[candidate].complexType == nil {
			return -1, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeUnsupported(
				input.loc,
				fmt.Sprintf("named complex type restriction base %q has unsupported content", input.name),
				[]Loc{records[candidate].loc},
				version,
				fmt.Errorf("%w: %q", errSchemaComplexTypeBaseUnsupported, input.name),
			)
		}
		return candidate, schemaComplexTypeReferenceComponent{kind: ComplexTypeReferenceNamed, name: input.name, loc: input.loc}, nil
	}
	return -1, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeBaseDiagnostic(
		input.loc,
		fmt.Sprintf("complex type restriction base %q names a simple type", input.name),
		[]Loc{records[candidate].loc},
		version,
		fmt.Errorf("%w: %q", errSchemaComplexTypeBaseWrongKind, input.name),
	)
}

// resolveSchemaComplexTypeExtensionReference classifies the named base before
// the resolver follows its completed complex-type result. Component IDs are
// already allocated by the caller's declaration phase.
//
//nolint:gocognit,funlen // Keep visibility, kind, and representation precedence together.
func resolveSchemaComplexTypeExtensionReference(
	input schemaComplexTypeReferenceInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	version XSDVersion,
) (int, schemaComplexTypeReferenceComponent, error) {
	if input.kind != schemaComplexTypeQNameReferenceInput {
		return 0, schemaComplexTypeReferenceComponent{}, newSchemaBridgeInvariant(input.loc, "complex type extension base reference has an unknown kind")
	}
	if input.name.IsZero() {
		return 0, schemaComplexTypeReferenceComponent{}, newSchemaBridgeInvariant(input.loc, "complex type extension base reference is empty")
	}
	if input.name.Namespace() == xsdNamespaceURI && input.name.Local() == "anyType" {
		return 0, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeUnsupportedWithSpec(
			input.loc,
			fmt.Sprintf("complex type extension base %q is not a named complex type", input.name),
			nil,
			version,
			errSchemaComplexTypeBaseUnsupported,
			schemaComplexTypeExtensionSpecRef(version),
		)
	}
	if input.name.Namespace() == xsdNamespaceURI {
		var knownBuiltin bool
		_, builtinErr := resolveBuiltinSchemaSimpleTypeReferenceWithKnown(schemaSimpleTypeReferenceInput{
			kind: schemaSimpleTypeQNameReferenceInput,
			name: input.name,
			loc:  input.loc,
		}, XSDVersion11, &knownBuiltin)
		if builtinErr != nil && !errors.Is(builtinErr, ErrUnsupported) {
			return 0, schemaComplexTypeReferenceComponent{}, fmt.Errorf("classify complex type extension base %q: %w", input.name, builtinErr)
		}
		if knownBuiltin {
			return 0, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeExtensionBaseDiagnostic(
				input.loc,
				fmt.Sprintf("complex type extension base %q is not a supported complex type", input.name),
				nil,
				version,
				fmt.Errorf("%w: %q", errSchemaComplexTypeBaseWrongKind, input.name),
			)
		}
	}

	candidates := byName[input.name]
	if len(candidates) == 0 {
		if input.name.Namespace() == xsdNamespaceURI {
			return 0, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeExtensionBaseDiagnostic(
				input.loc,
				fmt.Sprintf("complex type extension base %q is not a supported complex type", input.name),
				nil,
				version,
				fmt.Errorf("%w: %q", errSchemaComplexTypeBaseWrongKind, input.name),
			)
		}
		return 0, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeExtensionBaseDiagnostic(
			input.loc,
			fmt.Sprintf("complex type extension base %q cannot be resolved", input.name),
			nil,
			version,
			fmt.Errorf("%w: %q", errSchemaComplexTypeBaseUnresolved, input.name),
		)
	}
	visibleCandidates, err := schemaVisibleCandidates(candidates, owner.id.Source(), records, visibleSources, input.loc)
	if err != nil {
		return 0, schemaComplexTypeReferenceComponent{}, err
	}
	if len(visibleCandidates) == 0 {
		return 0, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeExtensionBaseDiagnostic(
			input.loc,
			fmt.Sprintf("complex type extension base %q is not visible from its schema document", input.name),
			schemaComponentLocations(records, candidates),
			version,
			fmt.Errorf("%w: %q", errSchemaComplexTypeBaseUnresolved, input.name),
		)
	}
	typeCandidates := make([]int, 0, len(visibleCandidates))
	for _, candidate := range visibleCandidates {
		kind := records[candidate].kind
		if kind != ComponentKindSimpleTypeDefinition && kind != ComponentKindComplexTypeDefinition {
			continue
		}
		typeCandidates = append(typeCandidates, candidate)
	}
	if len(typeCandidates) > 1 {
		return 0, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeExtensionBaseDiagnostic(
			input.loc,
			fmt.Sprintf("complex type extension base %q is ambiguous", input.name),
			schemaComponentLocations(records, typeCandidates),
			version,
			fmt.Errorf("%w: %q", errSchemaComplexTypeBaseAmbiguous, input.name),
		)
	}
	if len(typeCandidates) == 0 {
		return 0, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeExtensionBaseDiagnostic(
			input.loc,
			fmt.Sprintf("complex type extension base %q does not name a type definition", input.name),
			schemaComponentLocations(records, visibleCandidates),
			version,
			fmt.Errorf("%w: %q", errSchemaComplexTypeBaseWrongKind, input.name),
		)
	}
	candidate := typeCandidates[0]
	if records[candidate].kind != ComponentKindComplexTypeDefinition {
		return 0, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeExtensionBaseDiagnostic(
			input.loc,
			fmt.Sprintf("complex type extension base %q names a simple type", input.name),
			[]Loc{records[candidate].loc},
			version,
			fmt.Errorf("%w: %q", errSchemaComplexTypeBaseWrongKind, input.name),
		)
	}
	if records[candidate].complexType == nil {
		return 0, schemaComplexTypeReferenceComponent{}, newSchemaComplexTypeUnsupportedWithSpec(
			input.loc,
			fmt.Sprintf("complex type extension base %q has unsupported content", input.name),
			[]Loc{records[candidate].loc},
			version,
			fmt.Errorf("%w: %q", errSchemaComplexTypeBaseUnsupported, input.name),
			schemaComplexTypeExtensionSpecRef(version),
		)
	}
	return candidate, schemaComplexTypeReferenceComponent{
		kind: ComplexTypeReferenceNamed,
		name: input.name,
		loc:  input.loc,
	}, nil
}

func newSchemaComplexTypeBaseDiagnostic(loc Loc, message string, related []Loc, version XSDVersion, cause error) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    invalidSchemaCompositionCode,
		loc:     loc,
		message: message,
		related: append([]Loc(nil), related...),
		specRef: schemaComplexTypeDerivationSpecRef(version),
		cause:   cause,
	}
}

func newSchemaComplexTypeUnsupported(loc Loc, message string, related []Loc, version XSDVersion, cause error) error {
	return newSchemaComplexTypeUnsupportedWithSpec(loc, message, related, version, cause, schemaComplexTypeDerivationSpecRef(version))
}

func newSchemaComplexTypeExtensionBaseDiagnostic(loc Loc, message string, related []Loc, version XSDVersion, cause error) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    invalidSchemaCompositionCode,
		loc:     loc,
		message: message,
		related: append([]Loc(nil), related...),
		specRef: schemaComplexTypeExtensionSpecRef(version),
		cause:   cause,
	}
}

func newSchemaComplexTypeUnsupportedWithSpec(loc Loc, message string, related []Loc, version XSDVersion, cause error, specRef string) error {
	feature, ok := LookupUnsupportedFeature(FeatureSchemaSyntax)
	if !ok {
		return newDiagnostic(
			FailureInternal,
			diagnosticSyntaxFeatureCode,
			loc,
			"schema syntax feature is not registered",
			cause,
		)
	}
	diagnostic := newUnsupportedForVersionWithCause(
		feature,
		UnsupportedSchemaSyntaxCode,
		loc,
		message,
		version,
		cause,
	)
	if diagnostic.Class() == FailureUnsupported {
		diagnostic.related = append([]Loc(nil), related...)
		diagnostic.specRef = specRef
	}
	return diagnostic
}

func schemaComplexTypeDerivationSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaComplexTypeDerivationXSD10SpecRef
	}
	return schemaComplexTypeDerivationXSD11SpecRef
}

func schemaComplexContentExtensionSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaComplexContentExtensionXSD10SpecRef
	}
	return schemaComplexContentExtensionXSD11SpecRef
}

func schemaGroupParticleSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaGroupParticleXSD10SpecRef
	}
	return schemaGroupParticleXSD11SpecRef
}

func schemaComplexTypeRepresentationSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaComplexTypeRepresentationXSD10SpecRef
	}
	return schemaComplexTypeRepresentationXSD11SpecRef
}

func schemaComplexTypeExtensionSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaComplexTypeExtensionXSD10SpecRef
	}
	return schemaComplexTypeExtensionXSD11SpecRef
}

func schemaComplexParticleExtensionSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaComplexParticleExtensionXSD10SpecRef
	}
	return schemaComplexParticleExtensionXSD11SpecRef
}

func resolveSchemaModelGroups(
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
) ([]schemaModelGroupResult, error) {
	if len(simpleTypes.results) != len(records) || simpleTypes.byInput == nil {
		return nil, newSchemaBridgeInvariant(Loc{}, "model group resolution has incomplete simple type results")
	}
	resolver := schemaModelGroupResolver{
		records: records, byName: byName, visibleSources: visibleSources,
		simpleTypes: simpleTypes, version: version,
		results: make([]schemaModelGroupResult, len(records)),
		states:  make([]uint8, len(records)),
	}
	for index, record := range records {
		if record.modelGroup == nil {
			continue
		}
		if err := resolver.visit(index, Loc{}); err != nil {
			return nil, err
		}
	}
	return resolver.results, nil
}

type schemaModelGroupResolver struct {
	records        []schemaComponentRecord
	byName         map[QName][]int
	visibleSources map[SourceID][]SourceID
	simpleTypes    schemaSimpleTypeResolution
	version        XSDVersion
	results        []schemaModelGroupResult
	states         []uint8
	stack          []int
	incoming       []Loc
}

func (resolver *schemaModelGroupResolver) visit(index int, incoming Loc) error {
	if resolver.states[index] == 2 {
		return nil
	}
	if resolver.states[index] == 1 {
		return resolver.cycleDiagnostic(index, incoming)
	}
	record := resolver.records[index]
	if record.modelGroup == nil || record.modelGroup.particle == nil {
		return newSchemaBridgeInvariant(record.loc, "model group resolution has no particle input")
	}
	resolver.states[index] = 1
	resolver.stack = append(resolver.stack, index)
	resolver.incoming = append(resolver.incoming, incoming)
	var particle Particle
	var err error
	switch input := record.modelGroup.particle.(type) {
	case *schemaAllParticleInput:
		if input == nil {
			return newSchemaBridgeInvariant(record.loc, "model group all particle input is nil")
		}
		particle, err = resolver.resolveAll(input, record)
	case *schemaChoiceParticleInput:
		if input == nil {
			return newSchemaBridgeInvariant(record.loc, "model group choice particle input is nil")
		}
		particle, err = resolver.resolveChoice(input, record)
	case *schemaSequenceParticleInput:
		if input == nil {
			return newSchemaBridgeInvariant(record.loc, "model group sequence particle input is nil")
		}
		particle, err = resolver.resolveSequence(input, record)
	default:
		return newSchemaBridgeInvariant(record.loc, "model group has an unknown particle input")
	}
	if err != nil {
		return err
	}
	resolver.results[index] = schemaModelGroupResult{present: true, particle: particle}
	resolver.states[index] = 2
	resolver.stack = resolver.stack[:len(resolver.stack)-1]
	resolver.incoming = resolver.incoming[:len(resolver.incoming)-1]
	return nil
}

func (resolver *schemaModelGroupResolver) resolveAll(input *schemaAllParticleInput, owner schemaComponentRecord) (Particle, error) {
	members := make([]Particle, 0, len(input.members))
	for _, term := range input.members {
		if group, ok := term.(*schemaModelGroupReferenceParticleInput); ok {
			if _, err := resolver.resolveChoiceGroup(group, owner); err != nil {
				return nil, err
			}
			continue
		}
		member, ok := schemaElementParticleInputValue(term)
		if !ok || member.reference == nil {
			return nil, newSchemaBridgeInvariant(input.loc, "named all member is not an element reference")
		}
		particle, err := resolveSchemaElementReferenceParticle(member, owner, resolver.records, resolver.byName, resolver.visibleSources, resolver.version)
		if err != nil {
			return nil, err
		}
		if member.occurrences.mapsToParticle() {
			members = append(members, particle)
		}
	}
	return AllParticle{facts: &schemaAllParticle{loc: input.loc, occurrences: input.occurrences.clone(), members: members}}, nil
}

func (resolver *schemaModelGroupResolver) cycleDiagnostic(index int, closing Loc) error {
	start := 0
	for start < len(resolver.stack) && resolver.stack[start] != index {
		start++
	}
	related := make([]Loc, 0, 2*(len(resolver.stack)-start))
	for offset := start; offset < len(resolver.stack); offset++ {
		related = append(related, resolver.records[resolver.stack[offset]].loc)
		if offset > start {
			related = append(related, resolver.incoming[offset])
		}
	}
	diagnostic := newSchemaModelGroupReferenceDiagnostic(
		diagnosticSchemaModelGroupReferenceCycleCode, closing,
		"model-group reference forms a cycle", related, resolver.version,
		errSchemaModelGroupReferenceCycle,
	)
	if resolver.version == XSDVersion10 {
		diagnostic.specRef = "xsd10-structures#mg-props-correct"
		return diagnostic
	}
	diagnostic.specRef = "xsd11-structures#mg-props-correct"
	return diagnostic
}

func (resolver *schemaModelGroupResolver) resolveChoice(input *schemaChoiceParticleInput, owner schemaComponentRecord) (Particle, error) {
	alternatives := make([]Particle, 0, len(input.alternatives))
	seenElements := make(map[QName]Loc)
	for _, term := range input.alternatives {
		var particle Particle
		var err error
		switch typed := term.(type) {
		case schemaElementParticleInput:
			particle, err = resolver.resolveChoiceElement(typed, owner, seenElements)
		case *schemaElementParticleInput:
			if typed == nil {
				return nil, newSchemaBridgeInvariant(input.loc, "model group choice has a nil element input")
			}
			particle, err = resolver.resolveChoiceElement(*typed, owner, seenElements)
		case *schemaModelGroupReferenceParticleInput:
			particle, err = resolver.resolveChoiceGroup(typed, owner)
		case *schemaSequenceParticleInput:
			if typed == nil {
				return nil, newSchemaBridgeInvariant(input.loc, "model group choice has a nil sequence input")
			}
			particle, err = resolver.resolveSequence(typed, owner)
		default:
			return nil, newSchemaBridgeInvariant(input.loc, "model group choice has an unsupported term input")
		}
		if err != nil {
			return nil, err
		}
		if particle != nil {
			alternatives = append(alternatives, particle)
		}
	}
	if !input.occurrences.mapsToParticle() {
		return nil, nil
	}
	return ChoiceParticle{facts: &schemaChoiceParticle{loc: input.loc, occurrences: input.occurrences.clone(), alternatives: alternatives}}, nil
}

func (resolver *schemaModelGroupResolver) resolveChoiceElement(input schemaElementParticleInput, owner schemaComponentRecord, seen map[QName]Loc) (Particle, error) {
	if input.reference == nil {
		return resolver.resolveLocalElement(input, owner)
	}
	particle, err := resolveSchemaElementReferenceParticle(input, owner, resolver.records, resolver.byName, resolver.visibleSources, resolver.version)
	if err != nil {
		return nil, err
	}
	if first, duplicate := seen[input.reference.name]; duplicate {
		return nil, newSchemaElementReferenceDuplicateDiagnostic(input.reference, first, resolver.version)
	}
	seen[input.reference.name] = input.reference.loc
	if !input.occurrences.mapsToParticle() {
		return nil, nil
	}
	return particle, nil
}

func (resolver *schemaModelGroupResolver) resolveChoiceGroup(input *schemaModelGroupReferenceParticleInput, owner schemaComponentRecord) (Particle, error) {
	if input == nil || input.reference == nil {
		return nil, newSchemaBridgeInvariant(owner.loc, "model group has a nil group reference input")
	}
	targetIndex, err := schemaModelGroupReferenceTarget(input, owner, resolver.records, resolver.byName, resolver.visibleSources, resolver.version)
	if err != nil {
		return nil, err
	}
	if err := resolver.visit(targetIndex, input.reference.loc); err != nil {
		return nil, err
	}
	return newSchemaModelGroupReferenceParticle(input, resolver.records[targetIndex]), nil
}

func (resolver *schemaModelGroupResolver) resolveSequence(input *schemaSequenceParticleInput, owner schemaComponentRecord) (Particle, error) {
	particles := make([]Particle, 0, len(input.particles))
	seenReferences := make(map[QName]Loc)
	for _, termInput := range input.particles {
		particle, err := resolver.resolveSequenceTerm(termInput, owner, seenReferences, input.loc)
		if err != nil {
			return nil, err
		}
		if particle != nil {
			particles = append(particles, particle)
		}
	}
	if !input.occurrences.mapsToParticle() {
		return nil, nil
	}
	sequence := &schemaSequenceParticle{
		loc:         input.loc,
		occurrences: input.occurrences.clone(),
		particles:   particles,
	}
	return SequenceParticle{facts: sequence}, nil
}

func (resolver *schemaModelGroupResolver) resolveSequenceTerm(term schemaParticleTermInput, owner schemaComponentRecord, seen map[QName]Loc, loc Loc) (Particle, error) {
	if choice, ok := term.(*schemaChoiceParticleInput); ok {
		if choice == nil {
			return nil, newSchemaBridgeInvariant(loc, "model group sequence has a nil choice input")
		}
		return resolver.resolveChoice(choice, owner)
	}
	if group, ok := term.(*schemaModelGroupReferenceParticleInput); ok {
		return resolver.resolveChoiceGroup(group, owner)
	}
	element, ok := schemaElementParticleInputValue(term)
	if !ok {
		return nil, newSchemaBridgeInvariant(loc, "model group sequence has an unsupported term input")
	}
	if element.reference == nil {
		return resolver.resolveLocalElement(element, owner)
	}
	return resolver.resolveSequenceElement(element, owner, seen)
}

func (resolver *schemaModelGroupResolver) resolveLocalElement(input schemaElementParticleInput, owner schemaComponentRecord) (Particle, error) { //nolint:gocognit // Resolve/omit each local type form before constructing an immutable particle.
	if input.typeInput == nil {
		if !input.occurrences.mapsToParticle() {
			return nil, nil
		}
		return nil, newSchemaSyntaxUnsupportedForVersion(input.loc, "untyped named model-group local elements are not implemented", resolver.version)
	}
	if input.typeInput.inlineSimpleType != nil {
		if resolver.simpleTypes.resolver == nil {
			return nil, newSchemaBridgeInvariant(input.typeInput.typeLoc, "model-group inline simple type has no resolver")
		}
		_, err := resolver.simpleTypes.resolver.resolveInput(input.typeInput.inlineSimpleType, input.typeInput.typeLoc, true, owner.id.Source(), resolver.version)
		if err != nil {
			return nil, versionDefaultNamedModelGroupSyntaxUnsupported(err, resolver.version)
		}
		if !input.occurrences.mapsToParticle() {
			return nil, nil
		}
		return nil, newSchemaSyntaxUnsupportedForVersion(input.typeInput.typeLoc, "inline named model-group local element types are not implemented", resolver.version)
	}
	if name := input.typeInput.declaredType; name.Namespace() != xsdNamespaceURI {
		candidates := resolver.byName[name]
		if len(candidates) > 0 {
			visible, err := schemaVisibleCandidates(candidates, owner.id.Source(), resolver.records, resolver.visibleSources, input.typeInput.typeLoc)
			if err != nil {
				return nil, err
			}
			if len(visible) == 0 {
				return nil, newSchemaElementTypeDiagnostic(
					diagnosticSchemaElementTypeUnresolvedCode, input.typeInput.typeLoc,
					fmt.Sprintf("element type %q is not visible from its schema document", name),
					schemaComponentLocations(resolver.records, candidates), resolver.version,
					errSchemaElementTypeUnresolved,
				)
			}
		}
	}
	resolved, err := resolveSchemaScalarType(
		input.typeInput, resolver.records, resolver.byName, resolver.visibleSources,
		owner.id.Source(), resolver.simpleTypes, resolver.version,
		"for named model-group local elements", schemaScalarTypeLocalParticle,
		true, false, true, true,
	)
	if err != nil {
		return nil, err
	}
	if !namedModelGroupLocalTypeAllowed(resolved) {
		return nil, newSchemaSyntaxUnsupportedForVersion(input.typeInput.typeLoc, "named model-group local element type is outside the supported atomic integer/string/token families", resolver.version)
	}
	if !input.occurrences.mapsToParticle() {
		return nil, nil
	}
	return newResolvedSchemaElementParticle(input, resolved), nil
}

func versionDefaultNamedModelGroupSyntaxUnsupported(err error, version XSDVersion) error {
	var diagnostic Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Class() != FailureUnsupported || diagnostic.Feature() != FeatureSchemaSyntax {
		return err
	}
	feature, ok := LookupUnsupportedFeature(FeatureSchemaSyntax)
	if !ok || diagnostic.SpecRef() != feature.SpecRef() {
		return err
	}
	return versionNamedModelGroupUnsupported(err, version)
}

func namedModelGroupLocalTypeAllowed(resolved schemaElementTypeResult) bool {
	if !resolved.hasTypeReference || resolved.typeReference.kind != SimpleTypeReferenceBuiltin && resolved.typeReference.kind != SimpleTypeReferenceNamed {
		return false
	}
	switch resolved.typeReference.atomicKind {
	case schemaSimpleTypeAtomicString, schemaSimpleTypeAtomicNormalizedString,
		schemaSimpleTypeAtomicToken, schemaSimpleTypeAtomicNMTOKEN,
		schemaSimpleTypeAtomicInteger, schemaSimpleTypeAtomicLong,
		schemaSimpleTypeAtomicInt, schemaSimpleTypeAtomicShort,
		schemaSimpleTypeAtomicByte, schemaSimpleTypeAtomicUnsignedLong,
		schemaSimpleTypeAtomicNegativeInteger, schemaSimpleTypeAtomicNonNegativeInteger,
		schemaSimpleTypeAtomicNonPositiveInteger, schemaSimpleTypeAtomicPositiveInteger:
		return true
	case schemaSimpleTypeAtomicUnknown, schemaSimpleTypeAtomicDecimal,
		schemaSimpleTypeAtomicPrecisionDecimal, schemaSimpleTypeAtomicLanguage,
		schemaSimpleTypeAtomicNCName, schemaSimpleTypeAtomicAnyURI,
		schemaSimpleTypeAtomicID, schemaSimpleTypeAtomicQName:
		return false
	}
	return false
}

func (resolver *schemaModelGroupResolver) resolveSequenceElement(input schemaElementParticleInput, owner schemaComponentRecord, seen map[QName]Loc) (Particle, error) {
	particle, err := resolveSchemaElementReferenceParticle(input, owner, resolver.records, resolver.byName, resolver.visibleSources, resolver.version)
	if err != nil {
		return nil, err
	}
	reference := input.reference
	if firstLoc, duplicate := seen[reference.name]; duplicate {
		return nil, newSchemaElementReferenceDuplicateDiagnosticForModel(reference, firstLoc, resolver.version, "sequence")
	}
	seen[reference.name] = reference.loc
	if !input.occurrences.mapsToParticle() {
		return nil, nil
	}
	if particle == nil {
		return nil, newSchemaBridgeInvariant(input.loc, "model group sequence reference resolved to no particle")
	}
	return particle, nil
}

func resolveSchemaComplexTypeParticle(
	input schemaComplexTypeParticleInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
) (Particle, error) {
	switch particle := input.(type) {
	case *schemaAllParticleInput:
		if particle == nil {
			return nil, newSchemaBridgeInvariant(Loc{}, "all particle input is nil")
		}
		return resolveSchemaAllParticle(particle, owner, records, byName, visibleSources, simpleTypes, version)
	case *schemaChoiceParticleInput:
		if particle == nil {
			return nil, newSchemaBridgeInvariant(Loc{}, "choice particle input is nil")
		}
		return resolveSchemaChoiceParticle(particle, owner, records, byName, visibleSources, simpleTypes, version)
	case *schemaSequenceParticleInput:
		if particle == nil {
			return nil, newSchemaBridgeInvariant(Loc{}, "sequence particle input is nil")
		}
		return resolveSchemaSequenceParticle(particle, owner, records, byName, visibleSources, simpleTypes, version)
	case *schemaModelGroupReferenceParticleInput:
		if particle == nil {
			return nil, newSchemaBridgeInvariant(Loc{}, "model-group reference particle input is nil")
		}
		return resolveSchemaModelGroupReferenceParticle(particle, owner, records, byName, visibleSources, version)
	default:
		return nil, newSchemaBridgeInvariant(Loc{}, "complex type has an unknown particle input")
	}
}

func resolveSchemaChoiceParticle(
	input *schemaChoiceParticleInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
) (Particle, error) {
	return resolveSchemaChoiceParticleWithOptions(
		input,
		owner,
		records,
		byName,
		visibleSources,
		simpleTypes,
		version,
		false,
		nil,
	)
}

//nolint:gocognit,funlen // Keep occurrence-sensitive choice resolution and duplicate checks together.
func resolveSchemaChoiceParticleWithOptions(
	input *schemaChoiceParticleInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
	rejectDuplicateReferences bool,
	pending *schemaExcludedParticlePending,
) (Particle, error) {
	mapsToParticle := input.occurrences.mapsToParticle()
	alternatives := make([]Particle, 0, len(input.alternatives))
	seenReferences := make(map[QName]Loc)
	for termIndex, termInput := range input.alternatives {
		if excluded, ok := termInput.(*schemaExcludedGroupReferenceInput); ok {
			if pending == nil || excluded == nil || excluded.reference == nil {
				return nil, newSchemaBridgeInvariant(input.loc, "choice has an unexpected excluded group reference")
			}
			if _, err := schemaModelGroupReferenceTarget(excluded.reference, owner, records, byName, visibleSources, version); err != nil {
				return nil, err
			}
			continue
		}
		termOccurrences, err := schemaParticleTermInputOccurrences(termInput)
		if err != nil {
			return nil, err
		}
		reference, hasReference, err := schemaParticleTermInputReference(termInput)
		if err != nil {
			return nil, err
		}
		elementInput, isElement := schemaElementParticleInputValue(termInput)
		if mapsToParticle && !input.occurrences.isDefault() && termOccurrences.mapsToParticle() && isElement && elementInput.typeInput != nil {
			isPrecisionDecimal, precisionErr := schemaScalarTypeIsPrecisionDecimal(
				elementInput.typeInput,
				records,
				byName,
				owner.id.Source(),
				visibleSources,
				simpleTypes,
				elementInput.loc,
				version,
			)
			if precisionErr != nil {
				return nil, precisionErr
			}
			if isPrecisionDecimal && mapsToParticle {
				unsupported := unsupportedChoicePrecisionDecimalParticle(input, version)
				if pending == nil {
					return nil, unsupported
				}
				pending.stage(unsupported, termIndex)
				continue
			}
		}
		particle, err := resolveSchemaParticleTerm(
			termInput,
			owner,
			records,
			byName,
			visibleSources,
			simpleTypes,
			version,
			"choice",
		)
		if err != nil {
			if !mapsToParticle && schemaZeroOccurrenceMayOmitUnsupported(err) {
				continue
			}
			if pending != nil && schemaZeroOccurrenceMayOmitUnsupported(err) {
				pending.stage(err, termIndex)
				continue
			}
			return nil, err
		}
		if rejectDuplicateReferences && hasReference {
			firstLoc, seen := seenReferences[reference.name]
			if seen {
				return nil, newSchemaElementReferenceDuplicateDiagnostic(
					reference,
					firstLoc,
					version,
				)
			}
			seenReferences[reference.name] = reference.loc
		}
		if particle == nil || !termOccurrences.mapsToParticle() {
			continue
		}
		alternatives = append(alternatives, particle)
	}
	if pending != nil {
		return nil, nil
	}
	if !mapsToParticle {
		return nil, nil
	}
	choice := &schemaChoiceParticle{
		loc:          input.loc,
		occurrences:  input.occurrences.clone(),
		alternatives: alternatives,
	}
	return ChoiceParticle{facts: choice}, nil
}

func resolveSchemaSequenceParticle(
	input *schemaSequenceParticleInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
) (Particle, error) {
	return resolveSchemaSequenceParticleWithOptions(input, owner, records, byName, visibleSources, simpleTypes, version, nil)
}

//nolint:gocognit,funlen // Resolve every scoped term before a private owner can be excluded.
func resolveSchemaSequenceParticleWithOptions(
	input *schemaSequenceParticleInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
	pending *schemaExcludedParticlePending,
) (Particle, error) {
	particles := make([]Particle, 0, len(input.particles))
	for termIndex, termInput := range input.particles {
		if excluded, ok := termInput.(*schemaExcludedGroupReferenceInput); ok {
			if pending == nil || excluded == nil || excluded.reference == nil {
				return nil, newSchemaBridgeInvariant(input.loc, "sequence has an unexpected excluded group reference")
			}
			if _, err := schemaModelGroupReferenceTarget(excluded.reference, owner, records, byName, visibleSources, version); err != nil {
				return nil, err
			}
			continue
		}
		if choice, ok := termInput.(*schemaChoiceParticleInput); ok {
			if choice == nil {
				return nil, newSchemaBridgeInvariant(input.loc, "sequence has a nil nested choice input")
			}
			particle, err := resolveSchemaChoiceParticleWithOptions(choice, owner, records, byName, visibleSources, simpleTypes, version, true, nil)
			if err != nil {
				if pending != nil && schemaZeroOccurrenceMayOmitUnsupported(err) {
					pending.stage(err, termIndex)
					continue
				}
				return nil, err
			}
			if particle != nil {
				particles = append(particles, particle)
			}
			continue
		}
		if nested, ok := termInput.(*schemaSequenceParticleInput); ok {
			if nested == nil {
				return nil, newSchemaBridgeInvariant(input.loc, "sequence has a nil nested sequence input")
			}
			particle, err := resolveSchemaInlineExtensionNestedSequence(nested, owner, records, byName, visibleSources, simpleTypes, version)
			if err != nil {
				if pending != nil && schemaZeroOccurrenceMayOmitUnsupported(err) {
					pending.stage(err, termIndex)
					continue
				}
				return nil, err
			}
			if particle != nil {
				particles = append(particles, particle)
			}
			continue
		}
		particle, err := resolveSchemaParticleTerm(
			termInput,
			owner,
			records,
			byName,
			visibleSources,
			simpleTypes,
			version,
			"sequence",
		)
		if err != nil {
			if !input.occurrences.mapsToParticle() && schemaZeroOccurrenceMayOmitUnsupported(err) {
				continue
			}
			if pending != nil && schemaZeroOccurrenceMayOmitUnsupported(err) {
				pending.stage(err, termIndex)
				continue
			}
			return nil, err
		}
		if particle == nil {
			continue
		}
		particles = append(particles, particle)
	}
	if pending != nil {
		return nil, nil
	}
	if !input.occurrences.mapsToParticle() {
		return nil, nil
	}
	sequence := &schemaSequenceParticle{
		loc:         input.loc,
		occurrences: input.occurrences.clone(),
		particles:   particles,
	}
	return SequenceParticle{facts: sequence}, nil
}

func resolveSchemaInlineExtensionNestedSequence(
	input *schemaSequenceParticleInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
) (Particle, error) {
	particles := make([]Particle, 0, len(input.particles))
	for _, term := range input.particles {
		var particle Particle
		var err error
		if group, ok := term.(*schemaModelGroupReferenceParticleInput); ok {
			particle, err = resolveSchemaModelGroupReferenceParticle(group, owner, records, byName, visibleSources, version)
			if err != nil {
				return nil, err
			}
			if particle != nil {
				particles = append(particles, particle)
			}
			continue
		}
		particle, err = resolveSchemaParticleTerm(term, owner, records, byName, visibleSources, simpleTypes, version, "sequence")
		if err != nil {
			return nil, err
		}
		if particle != nil {
			particles = append(particles, particle)
		}
	}
	if !input.occurrences.mapsToParticle() {
		return nil, nil
	}
	return SequenceParticle{facts: &schemaSequenceParticle{loc: input.loc, occurrences: input.occurrences.clone(), particles: particles}}, nil
}

// resolveSchemaAllParticle resolves every member before omission and publishes one
// completed ordered view only after all surviving names are unique.
//
//nolint:gocognit // Keep all-member resolution, omission, and duplicate checks in lexical order.
func resolveSchemaAllParticle(
	input *schemaAllParticleInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
) (Particle, error) {
	ownerOmitted := !input.occurrences.mapsToParticle()
	members := make([]Particle, 0, len(input.members))
	seen := make(map[QName]Loc)
	for _, termInput := range input.members {
		if group, ok := termInput.(*schemaModelGroupReferenceParticleInput); ok {
			if _, err := resolveSchemaModelGroupReferenceParticle(group, owner, records, byName, visibleSources, version); err != nil {
				return nil, err
			}
			continue
		}
		memberInput, ok := schemaElementParticleInputValue(termInput)
		if !ok {
			return nil, newSchemaBridgeInvariant(input.loc, "all member input is not an element")
		}
		member, err := resolveSchemaElementParticle(memberInput, owner, records, byName, visibleSources, simpleTypes, version, "all")
		if err != nil {
			if ownerOmitted && schemaZeroOccurrenceMayOmitUnsupported(err) {
				continue
			}
			return nil, err
		}
		if member == nil {
			continue
		}
		if ownerOmitted {
			continue
		}
		if declaration, ok := member.(ElementParticle); ok && (declaration.facts.typeReference.kind == SimpleTypeReferenceAnonymous || !schemaAllScalarAllowed(declaration.facts.typeReference)) {
			loc := memberInput.loc
			if memberInput.typeInput != nil {
				loc = memberInput.typeInput.typeLoc
			}
			diagnostic := newSchemaSyntaxUnsupportedForVersion(loc, "all member type is anonymous or outside supported integer, decimal, boolean, string, normalizedString, token, NMTOKEN, language, anyURI, negativeInteger, positiveInteger, nonPositiveInteger, nonNegativeInteger, long, int, short, byte, and unsignedLong scalars", version)
			diagnostic.specRef = schemaAllLimitedSpecRef(version)
			diagnostic.cause = errSchemaAllMemberScalar
			return nil, diagnostic
		}
		name, loc := schemaAllMemberNameAndLoc(member)
		if first, duplicate := seen[name]; duplicate {
			return nil, Diagnostic{
				class: FailureInvalid, code: diagnosticSchemaElementReferenceDuplicateCode, loc: loc,
				message: fmt.Sprintf("all member %q duplicates an earlier member", name),
				related: []Loc{first}, specRef: schemaAllLimitedSpecRef(version),
				cause: fmt.Errorf("%w: %q", errSchemaAllMemberDuplicate, name),
			}
		}
		seen[name] = loc
		members = append(members, member)
	}
	if ownerOmitted {
		return nil, nil
	}
	return AllParticle{facts: &schemaAllParticle{loc: input.loc, occurrences: input.occurrences.clone(), members: members}}, nil
}

func schemaAllScalarAllowed(reference schemaSimpleTypeReferenceComponent) bool {
	if reference.variety != SimpleTypeVarietyAtomicRestriction {
		return false
	}
	switch reference.atomicKind {
	case schemaSimpleTypeAtomicString:
		return reference.kind == SimpleTypeReferenceBuiltin || reference.kind == SimpleTypeReferenceNamed
	case schemaSimpleTypeAtomicInteger, schemaSimpleTypeAtomicDecimal:
		return true
	case schemaSimpleTypeAtomicUnknown:
		_, ok := reference.facets.(schemaBooleanFacetVariant)
		return ok
	case schemaSimpleTypeAtomicNormalizedString, schemaSimpleTypeAtomicToken:
		return reference.kind == SimpleTypeReferenceBuiltin || reference.kind == SimpleTypeReferenceNamed
	case schemaSimpleTypeAtomicNMTOKEN:
		return reference.kind == SimpleTypeReferenceBuiltin || reference.kind == SimpleTypeReferenceNamed
	case schemaSimpleTypeAtomicLanguage, schemaSimpleTypeAtomicAnyURI:
		if reference.kind != SimpleTypeReferenceBuiltin && reference.kind != SimpleTypeReferenceNamed {
			return false
		}
		_, ok := reference.facets.(schemaAtomicFacetVariant)
		return ok
	case schemaSimpleTypeAtomicNegativeInteger:
		return reference.kind == SimpleTypeReferenceBuiltin || reference.kind == SimpleTypeReferenceNamed
	case schemaSimpleTypeAtomicPositiveInteger, schemaSimpleTypeAtomicNonPositiveInteger:
		return reference.kind == SimpleTypeReferenceBuiltin || reference.kind == SimpleTypeReferenceNamed
	case schemaSimpleTypeAtomicNonNegativeInteger:
		return reference.kind == SimpleTypeReferenceBuiltin || reference.kind == SimpleTypeReferenceNamed
	case schemaSimpleTypeAtomicLong, schemaSimpleTypeAtomicInt, schemaSimpleTypeAtomicShort, schemaSimpleTypeAtomicByte, schemaSimpleTypeAtomicUnsignedLong:
		return reference.kind == SimpleTypeReferenceBuiltin || reference.kind == SimpleTypeReferenceNamed
	case schemaSimpleTypeAtomicPrecisionDecimal,
		schemaSimpleTypeAtomicNCName, schemaSimpleTypeAtomicID,
		schemaSimpleTypeAtomicQName:
		return false
	}
	return false
}

func schemaAllMemberNameAndLoc(member Particle) (QName, Loc) {
	switch typed := member.(type) {
	case ElementParticle:
		return typed.Name(), typed.Loc()
	case ElementReferenceParticle:
		return typed.Name(), typed.RefLoc()
	default:
		return QName{}, Loc{}
	}
}

func schemaAllLimitedSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return "xsd10-structures#cos-all-limited"
	}
	return "xsd11-structures#cos-all-limited"
}

func schemaParticleTermInputOccurrences(input schemaParticleTermInput) (particleOccurrenceRange, error) {
	switch term := input.(type) {
	case schemaElementParticleInput:
		return term.occurrences, nil
	case *schemaElementParticleInput:
		if term == nil {
			return particleOccurrenceRange{}, newSchemaBridgeInvariant(Loc{}, "particle term has a nil element input")
		}
		return term.occurrences, nil
	case schemaWildcardParticleInput:
		return term.occurrences, nil
	case *schemaWildcardParticleInput:
		if term == nil {
			return particleOccurrenceRange{}, newSchemaBridgeInvariant(Loc{}, "particle term has a nil wildcard input")
		}
		return term.occurrences, nil
	case *schemaModelGroupReferenceParticleInput:
		if term == nil {
			return particleOccurrenceRange{}, newSchemaBridgeInvariant(Loc{}, "particle term has a nil group reference input")
		}
		return term.occurrences, nil
	case *schemaExcludedGroupReferenceInput:
		if term == nil || term.reference == nil {
			return particleOccurrenceRange{}, newSchemaBridgeInvariant(Loc{}, "particle term has a nil excluded group reference input")
		}
		return term.reference.occurrences, nil
	default:
		return particleOccurrenceRange{}, newSchemaBridgeInvariant(Loc{}, "particle term has an unknown input")
	}
}

func schemaParticleTermInputReference(input schemaParticleTermInput) (*schemaElementReferenceInput, bool, error) {
	element, ok := schemaElementParticleInputValue(input)
	if !ok {
		switch term := input.(type) {
		case schemaWildcardParticleInput:
			return nil, false, nil
		case *schemaWildcardParticleInput:
			if term == nil {
				return nil, false, newSchemaBridgeInvariant(Loc{}, "particle term has a nil wildcard input")
			}
			return nil, false, nil
		default:
			return nil, false, newSchemaBridgeInvariant(Loc{}, "particle term has an unknown reference input")
		}
	}
	if element.reference == nil {
		return nil, false, nil
	}
	return element.reference, true, nil
}

func schemaElementParticleInputValue(input schemaParticleTermInput) (schemaElementParticleInput, bool) {
	switch term := input.(type) {
	case schemaElementParticleInput:
		return term, true
	case *schemaElementParticleInput:
		if term == nil {
			return schemaElementParticleInput{}, false
		}
		return *term, true
	default:
		return schemaElementParticleInput{}, false
	}
}

func resolveSchemaParticleTerm(
	input schemaParticleTermInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
	model string,
) (Particle, error) {
	switch term := input.(type) {
	case schemaElementParticleInput:
		return resolveSchemaElementParticle(term, owner, records, byName, visibleSources, simpleTypes, version, model)
	case *schemaElementParticleInput:
		if term == nil {
			return nil, newSchemaBridgeInvariant(Loc{}, "particle term has a nil element input")
		}
		return resolveSchemaElementParticle(*term, owner, records, byName, visibleSources, simpleTypes, version, model)
	case schemaWildcardParticleInput:
		return resolveSchemaWildcardParticle(term, owner, version)
	case *schemaWildcardParticleInput:
		if term == nil {
			return nil, newSchemaBridgeInvariant(Loc{}, "particle term has a nil wildcard input")
		}
		return resolveSchemaWildcardParticle(*term, owner, version)
	default:
		return nil, newSchemaBridgeInvariant(Loc{}, "particle term has an unknown input")
	}
}

func resolveSchemaWildcardParticle(input schemaWildcardParticleInput, owner schemaComponentRecord, version XSDVersion) (Particle, error) {
	if input.namespaceConstraint.variety == WildcardNamespaceConstraintNot && input.processContents != "strict" && input.processContents != "lax" && input.processContents != "skip" ||
		input.namespaceConstraint.variety != WildcardNamespaceConstraintNot && !isSupportedDirectAnyParticleFacts(input.namespaceConstraint.lexical, input.processContents, input.namespaceConstraint.variety == WildcardNamespaceConstraintEnumeration) {
		return nil, newSchemaBridgeInvariant(input.loc, "unsupported wildcard facts reached component resolution")
	}
	constraint, err := schemaWildcardParticleQNameNamespace(input, owner.name.Namespace())
	if err != nil {
		return nil, err
	}
	if input.namespaceConstraint.variety == WildcardNamespaceConstraintNot && input.qnameConstraint.lexical != "" &&
		input.processContents != "strict" && !wildcardQNameOnlyExplicitTokens(input.qnameConstraint.lexical) {
		return nil, newSchemaAnyParticleUnsupported(input.qnameConstraint.loc, "element wildcard notQName constraints are not implemented", version)
	}
	if !input.occurrences.mapsToParticle() {
		return nil, nil
	}
	return WildcardParticle{facts: &schemaWildcardParticle{
		loc:                 input.loc,
		occurrences:         input.occurrences.clone(),
		namespaceConstraint: constraint,
		qnameConstraint:     sortedSchemaWildcardQNameConstraint(input.qnameConstraint),
		processContents:     input.processContents,
		processContentsLoc:  input.processContentsLoc,
	}}, nil
}

func schemaWildcardParticleQNameNamespace(input schemaWildcardParticleInput, ownerNamespace string) (schemaWildcardNamespaceConstraint, error) {
	constraint := resolveSchemaWildcardNamespaceConstraint(input.namespaceConstraint, ownerNamespace)
	for _, name := range input.qnameConstraint.names {
		if schemaWildcardNamespaceAllowsQName(constraint, name, ownerNamespace) {
			continue
		}
		return schemaWildcardNamespaceConstraint{}, newSchemaWildcardQNameNamespaceDiagnostic(input, name, ownerNamespace)
	}
	return constraint, nil
}

func sortedSchemaWildcardQNameConstraint(input schemaWildcardQNameConstraint) schemaWildcardQNameConstraint {
	constraint := cloneSchemaWildcardQNameConstraint(input)
	sort.Slice(constraint.names, func(left, right int) bool {
		if constraint.names[left].Namespace() != constraint.names[right].Namespace() {
			return constraint.names[left].Namespace() < constraint.names[right].Namespace()
		}
		return constraint.names[left].Local() < constraint.names[right].Local()
	})
	if len(constraint.names) < 2 {
		return constraint
	}
	unique := constraint.names[:1]
	for _, name := range constraint.names[1:] {
		if name == unique[len(unique)-1] {
			continue
		}
		unique = append(unique, name)
	}
	constraint.names = unique
	return constraint
}

//nolint:gocognit // Keep reference, omission, and scalar admission in their required order.
func resolveSchemaElementParticle(
	input schemaElementParticleInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	version XSDVersion,
	model string,
) (Particle, error) {
	if input.reference != nil {
		element, err := resolveSchemaElementReferenceParticle(input, owner, records, byName, visibleSources, version)
		if err != nil {
			return nil, err
		}
		if !input.occurrences.mapsToParticle() {
			return nil, nil
		}
		return element, nil
	}
	if model == "choice" && input.occurrences.mapsToParticle() && !input.occurrences.isDefault() && input.typeInput != nil {
		isPrecisionDecimal, err := schemaScalarTypeIsPrecisionDecimal(
			input.typeInput,
			records,
			byName,
			owner.id.Source(),
			visibleSources,
			simpleTypes,
			input.loc,
			version,
		)
		if err != nil {
			return nil, err
		}
		if isPrecisionDecimal {
			return nil, unsupportedChoicePrecisionDecimalAlternative(input, version)
		}
	}
	if input.typeInput == nil {
		err := newSchemaSyntaxUnsupported(
			input.loc,
			fmt.Sprintf("local %s elements without declared types are not implemented", model),
		)
		if !input.occurrences.mapsToParticle() && schemaZeroOccurrenceMayOmitUnsupported(err) {
			return nil, nil
		}
		return nil, err
	}
	resolved, err := resolveSchemaScalarType(
		input.typeInput,
		records,
		byName,
		visibleSources,
		owner.id.Source(),
		simpleTypes,
		version,
		"for local "+model+" elements",
		schemaLocalParticleScope(owner, model),
		model != "sequence" || !schemaComplexTypeIsExtension(owner),
		model == "sequence" && !schemaComplexTypeIsExtension(owner),
		schemaDirectNamedComplexPositiveOrNonPositiveInteger(owner, model, input.typeInput),
		schemaDirectNamedComplexNormalizedString(owner, model),
	)
	if err != nil {
		if !input.occurrences.mapsToParticle() && schemaZeroOccurrenceMayOmitUnsupported(err) {
			return nil, nil
		}
		return nil, err
	}
	if !input.occurrences.mapsToParticle() {
		return nil, nil
	}
	return newResolvedSchemaElementParticle(input, resolved), nil
}

func newResolvedSchemaElementParticle(input schemaElementParticleInput, resolved schemaElementTypeResult) Particle {
	facts := &schemaElementParticle{
		loc:                     input.loc,
		occurrences:             input.occurrences.clone(),
		name:                    input.name,
		declaredType:            resolved.declaredType,
		typeReference:           resolved.typeReference,
		hasTypeReference:        resolved.hasTypeReference,
		nillable:                input.nillable,
		disallowedSubstitutions: input.block,
		typeID:                  resolved.typeID,
		hasTypeID:               resolved.hasTypeID,
	}
	return ElementParticle{facts: facts}
}

func schemaDirectNamedComplexPositiveOrNonPositiveInteger(owner schemaComponentRecord, model string, input *schemaElementInput) bool {
	if model != "choice" && model != "sequence" && model != "all" {
		return false
	}
	if owner.complexType == nil || input == nil || input.inlineSimpleType != nil {
		return false
	}
	if _, direct := owner.complexType.body.(*schemaComplexTypeDirectBodyInput); !direct {
		return false
	}
	return true
}

func schemaDirectNamedComplexNormalizedString(owner schemaComponentRecord, model string) bool {
	if (model != "sequence" && model != "choice" && model != "all") || owner.complexType == nil {
		return false
	}
	_, direct := owner.complexType.body.(*schemaComplexTypeDirectBodyInput)
	return direct
}

func schemaLocalParticleScope(owner schemaComponentRecord, model string) schemaScalarTypeScope {
	if model != "all" || owner.complexType == nil {
		return schemaScalarTypeLocalParticle
	}
	body, ok := owner.complexType.body.(*schemaComplexTypeDirectBodyInput)
	if !ok || body == nil {
		return schemaScalarTypeLocalParticle
	}
	if _, ok := body.particle.(*schemaAllParticleInput); !ok {
		return schemaScalarTypeLocalParticle
	}
	return schemaScalarTypeLocalDirectAll
}

func schemaComplexTypeIsExtension(owner schemaComponentRecord) bool {
	_, ok := owner.complexTypeBody().(*schemaComplexTypeExtensionBodyInput)
	return ok
}

func resolveSchemaElementReferenceParticle(
	input schemaElementParticleInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	version XSDVersion,
) (Particle, error) {
	if input.reference == nil {
		return nil, newSchemaBridgeInvariant(input.loc, "element reference input is nil")
	}
	reference := input.reference
	candidates := byName[reference.name]
	if len(candidates) == 0 {
		return nil, newSchemaElementReferenceDiagnostic(
			diagnosticSchemaElementReferenceUnresolvedCode,
			reference.loc,
			fmt.Sprintf("element reference %q is unresolved", reference.name),
			nil,
			version,
			errSchemaElementReferenceUnresolved,
		)
	}
	elementCandidates, err := schemaElementReferenceElementCandidates(candidates, records, reference.loc)
	if err != nil {
		return nil, err
	}
	if len(elementCandidates) == 0 {
		return nil, newSchemaElementReferenceDiagnostic(
			diagnosticSchemaElementReferenceWrongKindCode,
			reference.loc,
			fmt.Sprintf("element reference %q does not name a global element declaration", reference.name),
			schemaComponentLocations(records, candidates),
			version,
			errSchemaElementReferenceWrongKind,
		)
	}
	visible, err := schemaElementReferenceVisibleCandidates(elementCandidates, owner, records, visibleSources)
	if err != nil {
		return nil, err
	}
	if len(visible) == 0 {
		return nil, schemaElementReferenceVisibilityDiagnostic(reference, owner, records, elementCandidates, version)
	}
	if len(visible) > 1 {
		return nil, newSchemaElementReferenceDiagnostic(
			diagnosticSchemaElementReferenceAmbiguousCode,
			reference.loc,
			fmt.Sprintf("element reference %q is ambiguous", reference.name),
			schemaComponentLocations(records, visible),
			version,
			errSchemaElementReferenceAmbiguous,
		)
	}
	facts := &schemaElementReferenceParticle{
		loc:         input.loc,
		occurrences: input.occurrences.clone(),
		name:        reference.name,
		refLoc:      reference.loc,
		targetID:    records[visible[0]].id,
	}
	return ElementReferenceParticle{facts: facts}, nil
}

func resolveSchemaModelGroupReferenceParticle(
	input *schemaModelGroupReferenceParticleInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	version XSDVersion,
) (Particle, error) {
	if input == nil || input.reference == nil {
		return nil, newSchemaBridgeInvariant(owner.loc, "model-group reference input is nil")
	}
	targetIndex, err := schemaModelGroupReferenceTarget(input, owner, records, byName, visibleSources, version)
	if err != nil {
		return nil, err
	}
	return newSchemaModelGroupReferenceParticle(input, records[targetIndex]), nil
}

func schemaModelGroupReferenceTarget(
	input *schemaModelGroupReferenceParticleInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	version XSDVersion,
) (int, error) {
	if input == nil || input.reference == nil {
		return 0, newSchemaBridgeInvariant(owner.loc, "model-group reference input is nil")
	}
	reference := input.reference
	candidates := byName[reference.name]
	if len(candidates) == 0 {
		return 0, newSchemaModelGroupReferenceDiagnostic(
			diagnosticSchemaModelGroupReferenceUnresolvedCode,
			reference.loc,
			fmt.Sprintf("model-group reference %q is unresolved", reference.name),
			nil,
			version,
			errSchemaModelGroupReferenceUnresolved,
		)
	}
	groupCandidates, err := schemaModelGroupReferenceCandidates(candidates, records, reference.loc)
	if err != nil {
		return 0, err
	}
	if len(groupCandidates) == 0 {
		return 0, newSchemaModelGroupReferenceDiagnostic(
			diagnosticSchemaModelGroupReferenceWrongKindCode,
			reference.loc,
			fmt.Sprintf("model-group reference %q does not name a global model-group definition", reference.name),
			schemaComponentLocations(records, candidates),
			version,
			errSchemaModelGroupReferenceWrongKind,
		)
	}
	visible, err := schemaVisibleCandidates(groupCandidates, owner.id.Source(), records, visibleSources, reference.loc)
	if err != nil {
		return 0, err
	}
	if len(visible) == 0 {
		return 0, schemaModelGroupReferenceVisibilityDiagnostic(reference, owner, records, groupCandidates, version)
	}
	if len(visible) > 1 {
		return 0, newSchemaModelGroupReferenceDiagnostic(
			diagnosticSchemaModelGroupReferenceAmbiguousCode,
			reference.loc,
			fmt.Sprintf("model-group reference %q is ambiguous", reference.name),
			schemaComponentLocations(records, visible),
			version,
			errSchemaModelGroupReferenceAmbiguous,
		)
	}
	target := records[visible[0]]
	if target.modelGroup == nil {
		return 0, newSchemaBridgeInvariant(reference.loc, "model-group reference target has no model-group input")
	}
	if target.id.IsZero() || target.id.Source() == "" || target.id.Ordinal() == 0 {
		return 0, newSchemaBridgeInvariant(reference.loc, "model-group reference target has no allocated identity")
	}
	return visible[0], nil
}

func newSchemaModelGroupReferenceParticle(input *schemaModelGroupReferenceParticleInput, target schemaComponentRecord) Particle {
	facts := &schemaModelGroupReferenceParticle{
		loc:         input.loc,
		occurrences: input.occurrences.clone(),
		name:        input.reference.name,
		refLoc:      input.reference.loc,
		targetID:    target.id,
	}
	if !input.occurrences.mapsToParticle() {
		return nil
	}
	return ModelGroupReferenceParticle{facts: facts}
}

func schemaModelGroupReferenceCandidates(
	candidates []int,
	records []schemaComponentRecord,
	loc Loc,
) ([]int, error) {
	groupCandidates := make([]int, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate < 0 || candidate >= len(records) {
			return nil, newSchemaBridgeInvariant(loc, "model-group reference lookup has an invalid record index")
		}
		if records[candidate].kind != ComponentKindModelGroupDefinition {
			continue
		}
		groupCandidates = append(groupCandidates, candidate)
	}
	return groupCandidates, nil
}

func schemaModelGroupReferenceVisibilityDiagnostic(
	reference *schemaModelGroupReferenceInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	groupCandidates []int,
	version XSDVersion,
) error {
	related := schemaComponentLocations(records, groupCandidates)
	if reference.name.Namespace() != owner.name.Namespace() {
		return newSchemaModelGroupReferenceImportDiagnostic(
			diagnosticSchemaModelGroupReferenceNamespaceCode,
			reference.loc,
			fmt.Sprintf("model-group reference %q names a namespace that is not imported into %q", reference.name, owner.name.Namespace()),
			related,
			version,
			errSchemaModelGroupReferenceNamespace,
		)
	}
	return newSchemaModelGroupReferenceDiagnostic(
		diagnosticSchemaModelGroupReferenceUnresolvedCode,
		reference.loc,
		fmt.Sprintf("model-group reference %q is not visible from its schema document", reference.name),
		related,
		version,
		errSchemaModelGroupReferenceUnresolved,
	)
}

func schemaElementReferenceElementCandidates(
	candidates []int,
	records []schemaComponentRecord,
	loc Loc,
) ([]int, error) {
	elementCandidates := make([]int, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate < 0 || candidate >= len(records) {
			return nil, newSchemaBridgeInvariant(loc, "element reference lookup has an invalid record index")
		}
		if records[candidate].kind != ComponentKindElementDeclaration {
			continue
		}
		elementCandidates = append(elementCandidates, candidate)
	}
	return elementCandidates, nil
}

func schemaElementReferenceVisibleCandidates(
	elementCandidates []int,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	visibleSources map[SourceID][]SourceID,
) ([]int, error) {
	return schemaVisibleCandidates(elementCandidates, owner.id.Source(), records, visibleSources, owner.loc)
}

func schemaElementReferenceVisibilityDiagnostic(
	reference *schemaElementReferenceInput,
	owner schemaComponentRecord,
	records []schemaComponentRecord,
	elementCandidates []int,
	version XSDVersion,
) error {
	related := schemaComponentLocations(records, elementCandidates)
	if reference.name.Namespace() != owner.name.Namespace() {
		return newSchemaElementReferenceImportDiagnostic(
			diagnosticSchemaElementReferenceNamespaceCode,
			reference.loc,
			fmt.Sprintf("element reference %q names a namespace that is not imported into %q", reference.name, owner.name.Namespace()),
			related,
			version,
			errSchemaElementReferenceNamespace,
		)
	}
	return newSchemaElementReferenceDiagnostic(
		diagnosticSchemaElementReferenceUnresolvedCode,
		reference.loc,
		fmt.Sprintf("element reference %q is not visible from its schema document", reference.name),
		related,
		version,
		errSchemaElementReferenceUnresolved,
	)
}

// schemaScalarTypeIsPrecisionDecimal derives the resolved scalar relation from
// the phase-local type input and type records; completed particles do not
// duplicate this phase-local fact.
//
//nolint:gocognit // Keep inline and visible named precisionDecimal classification together.
func schemaScalarTypeIsPrecisionDecimal(
	input *schemaElementInput,
	records []schemaComponentRecord,
	byName map[QName][]int,
	referringSource SourceID,
	visibleSources map[SourceID][]SourceID,
	simpleTypes schemaSimpleTypeResolution,
	loc Loc,
	version XSDVersion,
) (bool, error) {
	if input == nil {
		return false, newSchemaBridgeInvariant(loc, "precisionDecimal type lookup has no type input")
	}
	if input.inlineSimpleType != nil {
		result, ok := simpleTypes.byInput[input.inlineSimpleType]
		if !ok || !result.present {
			return false, schemaMissingInlineLocalTypeResult(simpleTypes, input)
		}
		_, ok = result.facets.(schemaPrecisionDecimalFacetVariant)
		return ok, nil
	}
	declaredType := input.declaredType
	if declaredType.Namespace() == xsdNamespaceURI {
		return version != XSDVersion10 && declaredType.Local() == "precisionDecimal", nil
	}

	candidates := byName[declaredType]
	if len(candidates) == 0 {
		return false, nil
	}
	visibleCandidates, err := schemaVisibleCandidates(candidates, referringSource, records, visibleSources, loc)
	if err != nil {
		return false, err
	}
	typeCandidate := -1
	for _, candidate := range visibleCandidates {
		kind := records[candidate].kind
		if kind != ComponentKindSimpleTypeDefinition && kind != ComponentKindComplexTypeDefinition {
			continue
		}
		if typeCandidate >= 0 {
			return false, nil
		}
		typeCandidate = candidate
	}
	if typeCandidate < 0 || records[typeCandidate].kind != ComponentKindSimpleTypeDefinition {
		return false, nil
	}
	if typeCandidate >= len(simpleTypes.results) {
		return false, newSchemaBridgeInvariant(loc, "precisionDecimal type lookup has an incomplete simple type result")
	}
	if !simpleTypes.results[typeCandidate].present {
		return false, nil
	}
	_, ok := simpleTypes.results[typeCandidate].facets.(schemaPrecisionDecimalFacetVariant)
	return ok, nil
}

func schemaMissingInlineLocalTypeResult(simpleTypes schemaSimpleTypeResolution, input *schemaElementInput) error {
	if simpleTypes.resolver != nil {
		if omittedErr := simpleTypes.resolver.zeroOmitted[input.inlineSimpleType]; omittedErr != nil {
			return omittedErr
		}
	}
	return newSchemaBridgeInvariant(input.typeLoc, "inline local element simple type has no resolved result")
}

func unsupportedChoicePrecisionDecimalParticle(input *schemaChoiceParticleInput, version XSDVersion) Diagnostic {
	return newSchemaSyntaxUnsupportedForVersion(
		input.loc,
		fmt.Sprintf("non-default choice occurrence range %s with precisionDecimal alternatives is not implemented", input.occurrences),
		version,
	)
}

func unsupportedChoicePrecisionDecimalAlternative(input schemaElementParticleInput, version XSDVersion) Diagnostic {
	loc := input.loc
	if input.typeInput != nil {
		loc = input.typeInput.typeLoc
	}
	return newSchemaSyntaxUnsupportedForVersion(
		loc,
		fmt.Sprintf("non-default choice alternative occurrence range %s for precisionDecimal is not implemented", input.occurrences),
		version,
	)
}

func unresolvedSchemaElementType(input *schemaElementInput, version XSDVersion) (schemaElementTypeResult, error) {
	return schemaElementTypeResult{}, newSchemaElementTypeDiagnostic(
		diagnosticSchemaElementTypeUnresolvedCode,
		input.typeLoc,
		fmt.Sprintf("element type %q cannot be resolved", input.declaredType),
		nil,
		version,
		errSchemaElementTypeUnresolved,
	)
}

func newSchemaDuplicateDiagnostic(later, earliest schemaComponentRecord, space schemaSymbolSpace, version XSDVersion) Diagnostic {
	if space == schemaSymbolSpaceElement {
		return newSchemaElementDuplicateDiagnostic(later, earliest, version)
	}
	return Diagnostic{
		class:   FailureInvalid,
		code:    diagnosticSchemaGlobalDuplicateCode,
		loc:     later.loc,
		message: fmt.Sprintf("global %s %q is duplicated", schemaSymbolSpaceDescription(space), later.name),
		related: []Loc{earliest.loc},
		specRef: schemaGlobalDuplicateSpecRef(version),
		cause:   errSchemaGlobalDeclarationDuplicate,
	}
}

func newSchemaElementDuplicateDiagnostic(later, earliest schemaComponentRecord, version XSDVersion) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    diagnosticSchemaElementDuplicateCode,
		loc:     later.loc,
		message: fmt.Sprintf("global element declaration %q is duplicated", later.name),
		related: []Loc{earliest.loc},
		specRef: schemaElementDuplicateSpecRef(version),
		cause:   errSchemaElementDuplicate,
	}
}

func schemaSymbolSpaceDescription(space schemaSymbolSpace) string {
	switch space {
	case schemaSymbolSpaceElement:
		return "element declaration"
	case schemaSymbolSpaceAttribute:
		return "attribute declaration"
	case schemaSymbolSpaceType:
		return "type definition"
	case schemaSymbolSpaceModelGroup:
		return "model group definition"
	case schemaSymbolSpaceAttributeGroup:
		return "attribute group definition"
	case schemaSymbolSpaceNotation:
		return "notation declaration"
	default:
		return "declaration"
	}
}

func schemaGlobalDuplicateSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaGlobalDuplicateXSD10SpecRef
	}
	return schemaGlobalDuplicateXSD11SpecRef
}

func schemaElementDuplicateSpecRef(version XSDVersion) string {
	return schemaGlobalDuplicateSpecRef(version)
}

func wrongKindSchemaElementType(input *schemaElementInput, related []Loc, version XSDVersion) (schemaElementTypeResult, error) {
	return schemaElementTypeResult{}, newSchemaElementTypeDiagnostic(
		diagnosticSchemaElementTypeWrongKindCode,
		input.typeLoc,
		fmt.Sprintf("element type %q does not name a simple type", input.declaredType),
		related,
		version,
		fmt.Errorf("%w: %q", errSchemaElementTypeWrongKind, input.declaredType),
	)
}

func ambiguousSchemaElementType(input *schemaElementInput, related []Loc, version XSDVersion) (schemaElementTypeResult, error) {
	return schemaElementTypeResult{}, newSchemaElementTypeDiagnostic(
		diagnosticSchemaElementTypeAmbiguousCode,
		input.typeLoc,
		fmt.Sprintf("element type %q is ambiguous", input.declaredType),
		related,
		version,
		fmt.Errorf("%w: %q", errSchemaElementTypeAmbiguous, input.declaredType),
	)
}

func newSchemaElementTypeDiagnostic(code string, loc Loc, message string, related []Loc, version XSDVersion, cause error) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    code,
		loc:     loc,
		message: message,
		related: append([]Loc(nil), related...),
		specRef: schemaElementTypeSpecRef(version),
		cause:   cause,
	}
}

func schemaElementTypeSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaElementTypeXSD10SpecRef
	}
	return schemaElementTypeXSD11SpecRef
}

func newSchemaSubstitutionGroupCardinalityDiagnostic(loc Loc, message string, version XSDVersion, cause error) Diagnostic {
	return newSchemaSubstitutionGroupDiagnostic(
		invalidSchemaCompositionCode,
		loc,
		message,
		nil,
		cause,
		schemaSubstitutionAffiliationSpecRef(version),
	)
}

func newSchemaSubstitutionGroupQNameDiagnostic(loc Loc, message string, version XSDVersion, cause error) Diagnostic {
	return newSchemaSubstitutionGroupDiagnostic(
		invalidSchemaConditionalCode,
		loc,
		message,
		nil,
		cause,
		schemaSubstitutionQNameSpecRef(version),
	)
}

func newSchemaSubstitutionGroupQNameDiagnosticAtReference(loc Loc, message string, cause error, specRef string) Diagnostic {
	return newSchemaSubstitutionGroupDiagnostic(
		invalidSchemaConditionalCode,
		loc,
		message,
		nil,
		cause,
		specRef,
	)
}

func newSchemaSubstitutionGroupDiagnostic(code string, loc Loc, message string, related []Loc, cause error, specRef string) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    code,
		loc:     loc,
		message: message,
		related: append([]Loc(nil), related...),
		specRef: specRef,
		cause:   cause,
	}
}

func newSchemaSubstitutionUnsupported(loc Loc, message string, version XSDVersion, cause error) Diagnostic {
	feature, ok := LookupUnsupportedFeature(FeatureSchemaSyntax)
	if !ok {
		return newDiagnostic(
			FailureInternal,
			diagnosticUnregisteredFeatureCode,
			loc,
			"schema syntax feature is not registered",
			cause,
		)
	}
	return newUnsupportedForVersionWithCause(feature, UnsupportedSchemaSyntaxCode, loc, message, version, cause)
}

func schemaSubstitutionAffiliationSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaSubstitutionAffiliationXSD10SpecRef
	}
	return schemaSubstitutionAffiliationXSD11SpecRef
}

func schemaSubstitutionQNameSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaSubstitutionQNameXSD10SpecRef
	}
	return schemaSubstitutionQNameXSD11SpecRef
}

func schemaSubstitutionResolveSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaSubstitutionResolveXSD10SpecRef
	}
	return schemaSubstitutionResolveXSD11SpecRef
}

func schemaSubstitutionConstraintSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaSubstitutionConstraintXSD10SpecRef
	}
	return schemaSubstitutionConstraintXSD11SpecRef
}

func newSchemaElementReferenceDiagnostic(
	code string,
	loc Loc,
	message string,
	related []Loc,
	version XSDVersion,
	cause error,
) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    code,
		loc:     loc,
		message: message,
		related: append([]Loc(nil), related...),
		specRef: schemaElementReferenceSpecRef(version),
		cause:   cause,
	}
}

func newSchemaModelGroupReferenceDiagnostic(
	code string,
	loc Loc,
	message string,
	related []Loc,
	version XSDVersion,
	cause error,
) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    code,
		loc:     loc,
		message: message,
		related: append([]Loc(nil), related...),
		specRef: schemaModelGroupReferenceSpecRef(version),
		cause:   cause,
	}
}

func newSchemaElementReferenceBlockDiagnostic(attribute syntaxAttribute, version XSDVersion) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    diagnosticSchemaElementReferenceBlockCode,
		loc:     attribute.loc,
		message: `local element ref cannot combine with "block"`,
		specRef: schemaElementReferenceBlockSpecRef(version),
		cause:   errSchemaElementReferenceBlock,
	}
}

func newSchemaElementReferenceDuplicateDiagnostic(reference *schemaElementReferenceInput, firstLoc Loc, version XSDVersion) Diagnostic {
	return newSchemaElementReferenceDuplicateDiagnosticForModel(reference, firstLoc, version, "choice")
}

func newSchemaElementReferenceDuplicateDiagnosticForModel(reference *schemaElementReferenceInput, firstLoc Loc, version XSDVersion, model string) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    diagnosticSchemaElementReferenceDuplicateCode,
		loc:     reference.loc,
		message: fmt.Sprintf("element reference %q is duplicated in the %s", reference.name, model),
		related: []Loc{firstLoc},
		specRef: schemaElementReferenceDuplicateSpecRef(version),
		cause:   fmt.Errorf("%w: %q", errSchemaElementReferenceDuplicate, reference.name),
	}
}

func newSchemaElementReferenceImportDiagnostic(
	code string,
	loc Loc,
	message string,
	related []Loc,
	version XSDVersion,
	cause error,
) Diagnostic {
	diagnostic := newSchemaElementReferenceDiagnostic(code, loc, message, related, version, cause)
	diagnostic.specRef = schemaElementReferenceImportSpecRef(version)
	return diagnostic
}

func newSchemaModelGroupReferenceImportDiagnostic(
	code string,
	loc Loc,
	message string,
	related []Loc,
	version XSDVersion,
	cause error,
) Diagnostic {
	diagnostic := newSchemaModelGroupReferenceDiagnostic(code, loc, message, related, version, cause)
	diagnostic.specRef = schemaModelGroupReferenceImportSpecRef(version)
	return diagnostic
}

func schemaElementReferenceSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaElementReferenceXSD10SpecRef
	}
	return schemaElementReferenceXSD11SpecRef
}

func schemaModelGroupReferenceSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaModelGroupReferenceXSD10SpecRef
	}
	return schemaModelGroupReferenceXSD11SpecRef
}

func schemaModelGroupReferenceImportSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaModelGroupReferenceImportXSD10SpecRef
	}
	return schemaModelGroupReferenceImportXSD11SpecRef
}

func schemaElementReferenceBlockSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaElementReferenceBlockXSD10SpecRef
	}
	return schemaElementReferenceBlockXSD11SpecRef
}

func schemaElementReferenceDuplicateSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaElementReferenceDuplicateXSD10SpecRef
	}
	return schemaElementReferenceDuplicateXSD11SpecRef
}

func schemaElementReferenceImportSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaElementReferenceImportXSD10SpecRef
	}
	return schemaElementReferenceImportXSD11SpecRef
}

func newSchemaNotationDiagnostic(loc Loc, message string, version XSDVersion, cause error) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    diagnosticSchemaNotationCode,
		loc:     loc,
		message: message,
		specRef: schemaNotationSpecRef(version),
		cause:   cause,
	}
}

func schemaNotationSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaNotationXSD10SpecRef
	}
	return schemaNotationXSD11SpecRef
}

func precisionDecimalSchemaVersionDiagnostic(loc Loc, name QName) Diagnostic {
	return precisionDecimalSchemaVersionDiagnosticWithCause(
		loc,
		name,
		fmt.Errorf("%w: %q", errSchemaPrecisionDecimalVersion, name),
	)
}

func precisionDecimalSchemaVersionDiagnosticWithCause(loc Loc, name QName, cause error) Diagnostic {
	return newXSD11FeatureMismatchAtReference(
		FeatureDatatypeFacets,
		diagnosticSchemaPrecisionDecimalVersionCode,
		loc,
		fmt.Sprintf("precisionDecimal type %q is not available under the selected XSD 1.0 policy", name),
		"xsd11-datatypes#dt-primitive",
		cause,
	)
}

func (resolver *schemaSimpleTypeResolver) resolve(index int, version XSDVersion) (schemaSimpleTypeResult, error) {
	if index < 0 || index >= len(resolver.records) {
		return schemaSimpleTypeResult{}, newSchemaBridgeInvariant(Loc{}, "simple type resolution index is out of range")
	}
	input := resolver.records[index].simpleType
	if input == nil {
		return schemaSimpleTypeResult{}, newSchemaBridgeInvariant(
			resolver.records[index].loc,
			"simple type resolution has no model input",
		)
	}
	result, err := resolver.resolveInput(input, resolver.records[index].loc, false, resolver.records[index].id.Source(), version)
	if err != nil {
		return schemaSimpleTypeResult{}, err
	}
	resolver.results[index] = result
	return result, nil
}

func (resolver *schemaSimpleTypeResolver) resolveInput(input *schemaSimpleTypeInput, fallbackLoc Loc, anonymous bool, source SourceID, version XSDVersion) (schemaSimpleTypeResult, error) {
	if input == nil {
		return schemaSimpleTypeResult{}, newSchemaBridgeInvariant(fallbackLoc, "simple type resolution received a nil model input")
	}
	switch resolver.states[input] {
	case schemaSimpleTypeUnvisited:
	case schemaSimpleTypeResolved:
		return resolver.inputResults[input], nil
	case schemaSimpleTypeVisiting:
		return schemaSimpleTypeResult{}, resolver.cycleDiagnostic(input, version)
	default:
		return schemaSimpleTypeResult{}, newSchemaBridgeInvariant(fallbackLoc, "simple type resolution has an unknown state")
	}
	model, err := schemaSimpleTypeModel(input)
	if err != nil {
		return schemaSimpleTypeResult{}, err
	}
	resolver.states[input] = schemaSimpleTypeVisiting
	resolver.stack = append(resolver.stack, input)
	resolver.stackFallbackLoc = append(resolver.stackFallbackLoc, fallbackLoc)
	result, err := resolver.resolveModel(input, model, source, version, anonymous)
	if err != nil {
		if popErr := resolver.popInput(input, fallbackLoc); popErr != nil {
			return schemaSimpleTypeResult{}, popErr
		}
		return schemaSimpleTypeResult{}, err
	}
	result.present = true
	result.anonymous = anonymous
	result.final = input.final
	result.loc = input.loc
	if result.loc.IsZero() {
		result.loc = fallbackLoc
	}
	result.nodeID = input.nodeID
	result.hasNodeID = input.hasNodeID
	resolver.states[input] = schemaSimpleTypeResolved
	resolver.inputResults[input] = result
	if err := resolver.popInput(input, fallbackLoc); err != nil {
		return schemaSimpleTypeResult{}, err
	}
	return result, nil
}

func (resolver *schemaSimpleTypeResolver) popInput(input *schemaSimpleTypeInput, fallbackLoc Loc) error {
	last := len(resolver.stack) - 1
	if last < 0 || resolver.stack[last] != input {
		return newSchemaBridgeInvariant(fallbackLoc, "simple type resolution stack pop does not match current input")
	}
	if len(resolver.stackFallbackLoc) != len(resolver.stack) {
		return newSchemaBridgeInvariant(fallbackLoc, "simple type resolution stack locations are inconsistent")
	}
	resolver.stack = resolver.stack[:last]
	resolver.stackFallbackLoc = resolver.stackFallbackLoc[:last]
	return nil
}

func schemaSimpleTypeModel(input *schemaSimpleTypeInput) (schemaSimpleTypeModelInput, error) {
	if input.model != nil {
		return input.model, nil
	}
	if input.base.IsZero() {
		return nil, newSchemaBridgeInvariant(input.loc, "simple type input has no tagged model")
	}
	return &schemaSimpleTypeRestrictionModelInput{
		loc: input.loc,
		base: schemaSimpleTypeReferenceInput{
			kind: schemaSimpleTypeQNameReferenceInput,
			name: input.base,
			loc:  input.baseLoc,
		},
		facets: cloneSchemaFacetInputs(input.facets),
	}, nil
}

func (resolver *schemaSimpleTypeResolver) resolveModel(input *schemaSimpleTypeInput, model schemaSimpleTypeModelInput, source SourceID, version XSDVersion, anonymous bool) (schemaSimpleTypeResult, error) {
	switch typed := model.(type) {
	case *schemaSimpleTypeRestrictionModelInput:
		if typed == nil {
			return schemaSimpleTypeResult{}, newSchemaBridgeInvariant(input.loc, "simple type restriction model is nil")
		}
		return resolver.resolveRestrictionModel(input, typed, source, version, anonymous)
	case *schemaSimpleTypeListModelInput:
		if typed == nil {
			return schemaSimpleTypeResult{}, newSchemaBridgeInvariant(input.loc, "simple type list model is nil")
		}
		return resolver.resolveListModel(input, typed, source, version)
	case *schemaSimpleTypeUnionModelInput:
		if typed == nil {
			return schemaSimpleTypeResult{}, newSchemaBridgeInvariant(input.loc, "simple type union model is nil")
		}
		return resolver.resolveUnionModel(input, typed, source, version)
	default:
		return schemaSimpleTypeResult{}, newSchemaBridgeInvariant(input.loc, "simple type has an unknown tagged model")
	}
}

func (resolver *schemaSimpleTypeResolver) resolveRestrictionModel(input *schemaSimpleTypeInput, model *schemaSimpleTypeRestrictionModelInput, source SourceID, version XSDVersion, anonymous bool) (schemaSimpleTypeResult, error) {
	base, err := resolver.resolveReference(model.base, source, version)
	if err != nil {
		return schemaSimpleTypeResult{}, err
	}
	if base.variety != SimpleTypeVarietyAtomicRestriction {
		return schemaSimpleTypeResult{}, unsupportedSimpleTypeRestriction(
			model.base.loc,
			base,
			version,
		)
	}
	if finalErr := resolver.rejectSchemaSimpleTypeFinal(base, schemaSimpleTypeFinalRestriction, "restriction base", model.base.loc, version); finalErr != nil {
		return schemaSimpleTypeResult{}, finalErr
	}
	facets, err := restrictSchemaSimpleTypeFacets(base.facets, base.atomicKind, model.facets, version)
	if err != nil {
		if base.atomicKind == schemaSimpleTypeAtomicNCName && errors.Is(err, errSchemaNCNameValueViolation) {
			var diagnostic Diagnostic
			if errors.As(err, &diagnostic) && !model.base.loc.IsZero() && diagnostic.loc != model.base.loc {
				diagnostic.related = append(diagnostic.Related(), model.base.loc)
				return schemaSimpleTypeResult{}, diagnostic
			}
		}
		return schemaSimpleTypeResult{}, err
	}
	if enumerationErr := rejectAnonymousNonStringEnumeration(base, model.facets, version, anonymous); enumerationErr != nil {
		return schemaSimpleTypeResult{}, enumerationErr
	}
	result := schemaSimpleTypeResult{
		loc:              input.loc,
		variety:          SimpleTypeVarietyAtomicRestriction,
		varietyLoc:       model.loc,
		atomicKind:       base.atomicKind,
		baseReference:    base,
		hasBaseReference: true,
		facets:           facets,
		baseLoc:          model.base.loc,
	}
	if base.kind != SimpleTypeReferenceAnonymous {
		result.base = base.name
	}
	if base.hasID {
		result.baseID = base.id
		result.hasBaseID = true
	}
	return result, nil
}

func rejectAnonymousNonStringEnumeration(base schemaSimpleTypeReferenceComponent, inputs []schemaFacetInput, version XSDVersion, anonymous bool) error {
	if !anonymous {
		return nil
	}
	if _, ok := base.facets.(schemaStringFacetVariant); ok {
		return nil
	}
	if _, ok := base.facets.(schemaPrecisionDecimalFacetVariant); ok {
		return nil
	}
	for _, input := range inputs {
		if input.kind == schemaFacetEnumeration {
			return unsupportedSchemaDatatypeFacet(input, version)
		}
	}
	return nil
}

func (resolver *schemaSimpleTypeResolver) resolveListModel(input *schemaSimpleTypeInput, model *schemaSimpleTypeListModelInput, source SourceID, version XSDVersion) (schemaSimpleTypeResult, error) {
	itemType, err := resolver.resolveReference(model.itemType, source, version)
	if err != nil {
		return schemaSimpleTypeResult{}, err
	}
	if itemType.variety != SimpleTypeVarietyAtomicRestriction && itemType.variety != SimpleTypeVarietyUnion {
		return schemaSimpleTypeResult{}, invalidSimpleTypeDerivation(
			model.itemType.loc,
			fmt.Sprintf("simple type list item type %q has variety %q", itemType.name, itemType.variety),
			resolver.simpleTypeReferenceRelatedLocations(itemType),
			version,
		)
	}
	if version == XSDVersion11 && itemType.variety == SimpleTypeVarietyUnion {
		if err := resolver.validateAtomicUnionMembers(itemType, version, make(map[schemaSimpleTypeReferenceIdentity]struct{})); err != nil {
			return schemaSimpleTypeResult{}, err
		}
	}
	if err := resolver.rejectSchemaSimpleTypeFinal(itemType, schemaSimpleTypeFinalList, "list item type", model.itemType.loc, version); err != nil {
		return schemaSimpleTypeResult{}, err
	}
	if err := unsupportedNCNameEnumerationVarietyMember(itemType, model.itemType.loc, version, "list item"); err != nil {
		return schemaSimpleTypeResult{}, err
	}
	return schemaSimpleTypeResult{
		loc:         input.loc,
		variety:     SimpleTypeVarietyList,
		varietyLoc:  model.loc,
		itemType:    itemType,
		hasItemType: true,
	}, nil
}

type schemaSimpleTypeReferenceIdentity struct {
	kind        SimpleTypeReferenceKind
	name        QName
	id          ComponentID
	anonymousID SimpleTypeID
}

func simpleTypeReferenceIdentity(reference schemaSimpleTypeReferenceComponent) schemaSimpleTypeReferenceIdentity {
	return schemaSimpleTypeReferenceIdentity{
		kind:        reference.kind,
		name:        reference.name,
		id:          reference.id,
		anonymousID: reference.anonymousID,
	}
}

func (resolver *schemaSimpleTypeResolver) validateAtomicUnionMembers(
	reference schemaSimpleTypeReferenceComponent,
	version XSDVersion,
	seen map[schemaSimpleTypeReferenceIdentity]struct{},
) error {
	identity := simpleTypeReferenceIdentity(reference)
	if _, ok := seen[identity]; ok {
		return nil
	}
	seen[identity] = struct{}{}
	if reference.variety == SimpleTypeVarietyAtomicRestriction {
		return nil
	}
	if reference.variety != SimpleTypeVarietyUnion {
		return invalidSimpleTypeDerivation(
			reference.loc,
			fmt.Sprintf("simple type list item type %q has non-atomic transitive member variety %q", reference.name, reference.variety),
			resolver.simpleTypeReferenceRelatedLocations(reference),
			version,
		)
	}
	memberTypes, err := resolver.simpleTypeUnionMembers(reference, version)
	if err != nil {
		return err
	}
	for _, member := range memberTypes {
		if member.variety == SimpleTypeVarietyAtomicRestriction {
			continue
		}
		if err := resolver.validateAtomicUnionMembers(member, version, seen); err != nil {
			return err
		}
	}
	return nil
}

func (resolver *schemaSimpleTypeResolver) simpleTypeUnionMembers(
	reference schemaSimpleTypeReferenceComponent,
	version XSDVersion,
) ([]schemaSimpleTypeReferenceComponent, error) {
	if reference.kind == SimpleTypeReferenceAnonymous {
		if reference.anonymous == nil {
			return nil, newSchemaBridgeInvariant(reference.loc, "anonymous union reference has no model")
		}
		return reference.anonymous.memberTypes, nil
	}
	if reference.kind != SimpleTypeReferenceNamed {
		return nil, newSchemaBridgeInvariant(reference.loc, "union reference is not named or anonymous")
	}
	if !reference.hasID || reference.id.IsZero() {
		return nil, newSchemaBridgeInvariant(reference.loc, "named union reference has no component identity")
	}
	for index, record := range resolver.records {
		if record.id != reference.id {
			continue
		}
		result, err := resolver.resolve(index, version)
		if err != nil {
			return nil, err
		}
		return result.memberTypes, nil
	}
	return nil, newSchemaBridgeInvariant(reference.loc, "named union reference component identity is unresolved")
}

func (resolver *schemaSimpleTypeResolver) simpleTypeReferenceDefinitionLoc(reference schemaSimpleTypeReferenceComponent) Loc {
	if reference.kind == SimpleTypeReferenceAnonymous {
		if reference.anonymous != nil {
			return reference.anonymous.loc
		}
		return Loc{}
	}
	if reference.kind != SimpleTypeReferenceNamed || !reference.hasID {
		return Loc{}
	}
	for _, record := range resolver.records {
		if record.id == reference.id {
			return record.loc
		}
	}
	return Loc{}
}

func (resolver *schemaSimpleTypeResolver) simpleTypeReferenceRelatedLocations(reference schemaSimpleTypeReferenceComponent) []Loc {
	related := make([]Loc, 0, 2)
	definitionLoc := resolver.simpleTypeReferenceDefinitionLoc(reference)
	if !definitionLoc.IsZero() && definitionLoc != reference.loc {
		related = append(related, definitionLoc)
	}
	if !reference.varietyLoc.IsZero() && reference.varietyLoc != reference.loc && reference.varietyLoc != definitionLoc {
		related = append(related, reference.varietyLoc)
	}
	return related
}

func unsupportedSimpleTypeRestriction(loc Loc, base schemaSimpleTypeReferenceComponent, version XSDVersion) Diagnostic {
	feature, ok := LookupUnsupportedFeature(FeatureSchemaSyntax)
	if !ok {
		return newDiagnostic(
			FailureInternal,
			diagnosticUnregisteredFeatureCode,
			loc,
			"schema syntax feature is not registered",
			fmt.Errorf("%w: %s", errSchemaSimpleTypeRestrictionUnsupported, base.variety),
		)
	}
	message := fmt.Sprintf("simple type restriction base %q has variety %q, which is not implemented", base.name, base.variety)
	if base.name.IsZero() {
		message = fmt.Sprintf("simple type restriction base has variety %q, which is not implemented", base.variety)
	}
	diagnostic := newUnsupportedForVersionWithCause(
		feature,
		UnsupportedSchemaSyntaxCode,
		loc,
		message,
		version,
		fmt.Errorf("%w: %s", errSchemaSimpleTypeRestrictionUnsupported, message),
	)
	if diagnostic.Class() == FailureUnsupported {
		diagnostic.specRef = schemaSimpleTypeSpecRef(version)
		if !base.varietyLoc.IsZero() && base.varietyLoc != loc {
			diagnostic.related = []Loc{base.varietyLoc}
		}
	}
	return diagnostic
}

func (resolver *schemaSimpleTypeResolver) resolveUnionModel(input *schemaSimpleTypeInput, model *schemaSimpleTypeUnionModelInput, source SourceID, version XSDVersion) (schemaSimpleTypeResult, error) {
	if len(model.members) == 0 {
		return schemaSimpleTypeResult{}, newSchemaCompositionDiagnostic(model.loc, "simple type union requires at least one member type")
	}
	members := make([]schemaSimpleTypeReferenceComponent, 0, len(model.members))
	for _, member := range model.members {
		resolved, err := resolver.resolveReference(member, source, version)
		if err != nil {
			return schemaSimpleTypeResult{}, err
		}
		if version == XSDVersion10 && resolved.variety == SimpleTypeVarietyUnion {
			return schemaSimpleTypeResult{}, invalidSimpleTypeDerivation(
				member.loc,
				fmt.Sprintf("simple type union member type %q has variety %q", resolved.name, resolved.variety),
				resolver.simpleTypeReferenceRelatedLocations(resolved),
				version,
			)
		}
		if err := resolver.rejectSchemaSimpleTypeFinal(resolved, schemaSimpleTypeFinalUnion, "union member type", member.loc, version); err != nil {
			return schemaSimpleTypeResult{}, err
		}
		if err := unsupportedNCNameEnumerationVarietyMember(resolved, member.loc, version, "union member"); err != nil {
			return schemaSimpleTypeResult{}, err
		}
		members = append(members, resolved)
	}
	return schemaSimpleTypeResult{
		loc:         input.loc,
		variety:     SimpleTypeVarietyUnion,
		varietyLoc:  model.loc,
		memberTypes: members,
	}, nil
}

func unsupportedNCNameEnumerationVarietyMember(reference schemaSimpleTypeReferenceComponent, useLoc Loc, version XSDVersion, role string) error {
	if reference.atomicKind != schemaSimpleTypeAtomicNCName || reference.variety != SimpleTypeVarietyAtomicRestriction {
		return nil
	}
	facets, ok := reference.facets.(schemaStringFacetVariant)
	if !ok {
		return newSchemaBridgeInvariant(useLoc, "NCName variety member has no string facet facts")
	}
	if !facets.enumeration.HasEnumeration() {
		return nil
	}
	locations := facets.enumeration.Locations()
	if len(locations) == 0 || locations[0].IsZero() {
		return newSchemaBridgeInvariant(useLoc, "enumerated NCName variety member has no facet location")
	}
	err := unsupportedSchemaDatatypeFacet(schemaFacetInput{kind: schemaFacetEnumeration, loc: locations[0]}, version)
	var diagnostic Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Class() != FailureUnsupported {
		return err
	}
	diagnostic.message = "enumerated NCName is not implemented as a " + role
	if !useLoc.IsZero() && useLoc != diagnostic.loc {
		diagnostic.related = []Loc{useLoc}
	}
	return diagnostic
}

func (resolver *schemaSimpleTypeResolver) resolveReference(input schemaSimpleTypeReferenceInput, source SourceID, version XSDVersion) (schemaSimpleTypeReferenceComponent, error) {
	switch input.kind {
	case schemaSimpleTypeAnonymousReferenceInput:
		if input.anonymous == nil {
			return schemaSimpleTypeReferenceComponent{}, newSchemaBridgeInvariant(input.loc, "anonymous simple type reference has no model")
		}
		result, err := resolver.resolveInput(input.anonymous, input.loc, true, source, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		if !result.hasNodeID || result.nodeID.IsZero() {
			return schemaSimpleTypeReferenceComponent{}, newSchemaBridgeInvariant(input.loc, "anonymous simple type reference has no allocated model identity")
		}
		return schemaSimpleTypeReferenceComponent{
			kind:           SimpleTypeReferenceAnonymous,
			loc:            input.loc,
			anonymousID:    result.nodeID,
			hasAnonymousID: result.hasNodeID,
			anonymous:      schemaSimpleTypeComponentFromResult(result, true),
			variety:        result.variety,
			varietyLoc:     result.varietyLoc,
			atomicKind:     result.atomicKind,
			facets:         result.facets,
		}, nil
	case schemaSimpleTypeQNameReferenceInput:
		if input.name.IsZero() {
			return schemaSimpleTypeReferenceComponent{}, newSchemaBridgeInvariant(input.loc, "simple type QName reference is empty")
		}
		if input.name.Namespace() == xsdNamespaceURI {
			return resolver.resolveXSDSimpleTypeReference(input, source, version)
		}
		return resolver.resolveNamedSchemaSimpleTypeReference(input, source, version)
	default:
		return schemaSimpleTypeReferenceComponent{}, newSchemaBridgeInvariant(input.loc, "simple type reference has an unknown kind")
	}
}

func (resolver *schemaSimpleTypeResolver) resolveXSDSimpleTypeReference(input schemaSimpleTypeReferenceInput, source SourceID, version XSDVersion) (schemaSimpleTypeReferenceComponent, error) {
	if input.name.Local() == "derivationControl" || input.name.Local() == "simpleDerivationSet" {
		return resolver.resolveNamedSchemaSimpleTypeReference(input, source, version)
	}
	return resolveBuiltinSchemaSimpleTypeReference(input, version)
}

func resolveBuiltinSchemaSimpleTypeReference(input schemaSimpleTypeReferenceInput, version XSDVersion) (schemaSimpleTypeReferenceComponent, error) {
	return resolveBuiltinSchemaSimpleTypeReferenceWithKnown(input, version, nil)
}

//nolint:gocognit,funlen // Keep supported and known unsupported built-in names in one switch.
func resolveBuiltinSchemaSimpleTypeReferenceWithKnown(input schemaSimpleTypeReferenceInput, version XSDVersion, known *bool) (schemaSimpleTypeReferenceComponent, error) {
	if known != nil {
		*known = true
	}
	result := schemaSimpleTypeResult{
		variety:    SimpleTypeVarietyAtomicRestriction,
		varietyLoc: input.loc,
	}
	switch input.name.Local() {
	case "string":
		return resolveBuiltinStringSchemaSimpleTypeReference(input, version)
	case "normalizedString":
		return resolveBuiltinNormalizedStringSchemaSimpleTypeReference(input, version)
	case "token":
		return resolveBuiltinTokenSchemaSimpleTypeReference(input, version)
	case "NMTOKEN":
		return resolveBuiltinNMTOKENSchemaSimpleTypeReference(input, version)
	case "NCName":
		return resolveBuiltinStringLikeSchemaSimpleTypeReference(input, version, schemaSimpleTypeAtomicNCName, defaultTokenWhiteSpaceFacet())
	case "integer":
		facets, err := NewIntegerDigitFacets(nil, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		bounds, err := NewIntegerBoundFacets(nil, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		result.atomicKind = schemaSimpleTypeAtomicInteger
		result.facets = schemaDigitFacetVariant{value: facets, integerBounds: bounds}
	case "negativeInteger":
		facets, err := NewIntegerDigitFacets(nil, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		maxInclusive, err := ParseIntegerMaxInclusiveFacet("-1", Loc{}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		bounds, err := NewIntegerBoundFacets([]IntegerBoundFacet{maxInclusive}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		result.atomicKind = schemaSimpleTypeAtomicNegativeInteger
		result.facets = schemaDigitFacetVariant{value: facets, integerBounds: bounds}
	case "nonNegativeInteger":
		facets, err := NewIntegerDigitFacets(nil, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		minInclusive, err := ParseIntegerMinInclusiveFacet("0", Loc{}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		bounds, err := NewIntegerBoundFacets([]IntegerBoundFacet{minInclusive}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		result.atomicKind = schemaSimpleTypeAtomicNonNegativeInteger
		result.facets = schemaDigitFacetVariant{value: facets, integerBounds: bounds}
	case "positiveInteger":
		facets, err := NewIntegerDigitFacets(nil, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		minInclusive, err := ParseIntegerMinInclusiveFacet("1", Loc{}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		bounds, err := NewIntegerBoundFacets([]IntegerBoundFacet{minInclusive}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		result.atomicKind = schemaSimpleTypeAtomicPositiveInteger
		result.facets = schemaDigitFacetVariant{value: facets, integerBounds: bounds}
	case "nonPositiveInteger":
		facets, err := NewIntegerDigitFacets(nil, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		maxInclusive, err := ParseIntegerMaxInclusiveFacet("0", Loc{}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		bounds, err := NewIntegerBoundFacets([]IntegerBoundFacet{maxInclusive}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		result.atomicKind = schemaSimpleTypeAtomicNonPositiveInteger
		result.facets = schemaDigitFacetVariant{value: facets, integerBounds: bounds}
	case "long":
		facets, err := NewIntegerDigitFacets(nil, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		minInclusive, err := ParseIntegerMinInclusiveFacet("-9223372036854775808", Loc{}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		maxInclusive, err := ParseIntegerMaxInclusiveFacet("9223372036854775807", Loc{}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		bounds, err := NewIntegerBoundFacets([]IntegerBoundFacet{minInclusive, maxInclusive}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		result.atomicKind = schemaSimpleTypeAtomicLong
		result.facets = schemaDigitFacetVariant{value: facets, integerBounds: bounds}
	case "int":
		facets, err := NewIntegerDigitFacets(nil, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		minInclusive, err := ParseIntegerMinInclusiveFacet("-2147483648", Loc{}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		maxInclusive, err := ParseIntegerMaxInclusiveFacet("2147483647", Loc{}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		bounds, err := NewIntegerBoundFacets([]IntegerBoundFacet{minInclusive, maxInclusive}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		result.atomicKind = schemaSimpleTypeAtomicInt
		result.facets = schemaDigitFacetVariant{value: facets, integerBounds: bounds}
	case "short":
		facets, err := NewIntegerDigitFacets(nil, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		minInclusive, err := ParseIntegerMinInclusiveFacet("-32768", Loc{}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		maxInclusive, err := ParseIntegerMaxInclusiveFacet("32767", Loc{}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		bounds, err := NewIntegerBoundFacets([]IntegerBoundFacet{minInclusive, maxInclusive}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		result.atomicKind = schemaSimpleTypeAtomicShort
		result.facets = schemaDigitFacetVariant{value: facets, integerBounds: bounds}
	case "byte":
		facets, err := NewIntegerDigitFacets(nil, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		minInclusive, err := ParseIntegerMinInclusiveFacet("-128", Loc{}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		maxInclusive, err := ParseIntegerMaxInclusiveFacet("127", Loc{}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		bounds, err := NewIntegerBoundFacets([]IntegerBoundFacet{minInclusive, maxInclusive}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		result.atomicKind = schemaSimpleTypeAtomicByte
		result.facets = schemaDigitFacetVariant{value: facets, integerBounds: bounds}
	case "unsignedLong":
		facets, err := NewIntegerDigitFacets(nil, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		minInclusive, err := ParseIntegerMinInclusiveFacet("0", Loc{}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		maxInclusive, err := ParseIntegerMaxInclusiveFacet("18446744073709551615", Loc{}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		bounds, err := NewIntegerBoundFacets([]IntegerBoundFacet{minInclusive, maxInclusive}, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		result.atomicKind = schemaSimpleTypeAtomicUnsignedLong
		result.facets = schemaDigitFacetVariant{value: facets, integerBounds: bounds}
	case "decimal":
		facets, err := NewDecimalDigitFacets(nil, nil, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		bounds, err := NewDecimalBoundFacets(nil, version)
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		result.atomicKind = schemaSimpleTypeAtomicDecimal
		result.facets = schemaDigitFacetVariant{value: facets, decimalBounds: bounds}
	case "precisionDecimal":
		if version == XSDVersion10 {
			return schemaSimpleTypeReferenceComponent{}, precisionDecimalSchemaVersionDiagnostic(input.loc, input.name)
		}
		facets, err := NewPrecisionDecimalFacetsFromDeclarations(PrecisionDecimalFacetDeclarations{})
		if err != nil {
			return schemaSimpleTypeReferenceComponent{}, err
		}
		result.atomicKind = schemaSimpleTypeAtomicPrecisionDecimal
		result.facets = schemaPrecisionDecimalFacetVariant{value: facets}
	case "boolean":
		result.facets = schemaBooleanFacetVariant{}
	case "language":
		result.atomicKind = schemaSimpleTypeAtomicLanguage
		result.facets = schemaAtomicFacetVariant{}
	case "anyURI":
		result.atomicKind = schemaSimpleTypeAtomicAnyURI
		result.facets = schemaAtomicFacetVariant{}
	case "ID":
		result.atomicKind = schemaSimpleTypeAtomicID
		result.facets = schemaAtomicFacetVariant{}
	case "QName":
		result.atomicKind = schemaSimpleTypeAtomicQName
		result.facets = schemaAtomicFacetVariant{}
	case "anySimpleType", "anyAtomicType", "error",
		"float", "double", "duration", "dateTime", "time", "date",
		"gYearMonth", "gYear", "gMonthDay", "gDay", "gMonth",
		"hexBinary", "base64Binary", "NOTATION",
		"NMTOKENS", "Name", "IDREF", "IDREFS", "ENTITY", "ENTITIES",
		"unsignedInt", "unsignedShort", "unsignedByte",
		"yearMonthDuration", "dayTimeDuration", "dateTimeStamp":
		return schemaSimpleTypeReferenceComponent{}, newSchemaSyntaxUnsupported(
			input.loc,
			fmt.Sprintf("simple type reference %q is not supported", input.name),
		)
	default:
		if known != nil {
			*known = false
		}
		return schemaSimpleTypeReferenceComponent{}, newSchemaSyntaxUnsupported(
			input.loc,
			fmt.Sprintf("simple type reference %q is not supported", input.name),
		)
	}
	return schemaSimpleTypeReferenceComponent{
		kind:       SimpleTypeReferenceBuiltin,
		name:       input.name,
		loc:        input.loc,
		variety:    result.variety,
		varietyLoc: result.varietyLoc,
		atomicKind: result.atomicKind,
		facets:     result.facets,
	}, nil
}

func resolveBuiltinStringSchemaSimpleTypeReference(input schemaSimpleTypeReferenceInput, version XSDVersion) (schemaSimpleTypeReferenceComponent, error) {
	return resolveBuiltinStringLikeSchemaSimpleTypeReference(input, version, schemaSimpleTypeAtomicString, defaultStringWhiteSpaceFacet())
}

func resolveBuiltinNormalizedStringSchemaSimpleTypeReference(input schemaSimpleTypeReferenceInput, version XSDVersion) (schemaSimpleTypeReferenceComponent, error) {
	return resolveBuiltinStringLikeSchemaSimpleTypeReference(input, version, schemaSimpleTypeAtomicNormalizedString, defaultNormalizedStringWhiteSpaceFacet())
}

func resolveBuiltinTokenSchemaSimpleTypeReference(input schemaSimpleTypeReferenceInput, version XSDVersion) (schemaSimpleTypeReferenceComponent, error) {
	return resolveBuiltinStringLikeSchemaSimpleTypeReference(input, version, schemaSimpleTypeAtomicToken, defaultTokenWhiteSpaceFacet())
}

func resolveBuiltinNMTOKENSchemaSimpleTypeReference(input schemaSimpleTypeReferenceInput, version XSDVersion) (schemaSimpleTypeReferenceComponent, error) {
	return resolveBuiltinStringLikeSchemaSimpleTypeReference(input, version, schemaSimpleTypeAtomicNMTOKEN, defaultTokenWhiteSpaceFacet())
}

func resolveBuiltinStringLikeSchemaSimpleTypeReference(input schemaSimpleTypeReferenceInput, version XSDVersion, atomicKind schemaSimpleTypeAtomicKind, whiteSpace *StringWhiteSpaceFacet) (schemaSimpleTypeReferenceComponent, error) {
	enumeration, err := NewStringEnumerationFacets(nil, version)
	if err != nil {
		return schemaSimpleTypeReferenceComponent{}, err
	}
	return schemaSimpleTypeReferenceComponent{
		kind:       SimpleTypeReferenceBuiltin,
		name:       input.name,
		loc:        input.loc,
		variety:    SimpleTypeVarietyAtomicRestriction,
		varietyLoc: input.loc,
		atomicKind: atomicKind,
		facets:     schemaStringFacetVariant{enumeration: enumeration, whiteSpace: whiteSpace},
	}, nil
}

func (resolver *schemaSimpleTypeResolver) resolveNamedSchemaSimpleTypeReference(input schemaSimpleTypeReferenceInput, source SourceID, version XSDVersion) (schemaSimpleTypeReferenceComponent, error) {
	candidates := resolver.byName[input.name]
	if len(candidates) == 0 {
		return schemaSimpleTypeReferenceComponent{}, newSchemaSimpleTypeDiagnostic(
			diagnosticSchemaSimpleTypeUnresolvedCode,
			input.loc,
			fmt.Sprintf("simple type reference %q cannot be resolved", input.name),
			nil,
			version,
			errSchemaSimpleTypeBaseUnresolved,
		)
	}
	visibleCandidates, err := schemaVisibleCandidates(candidates, source, resolver.records, resolver.visibleSources, input.loc)
	if err != nil {
		return schemaSimpleTypeReferenceComponent{}, err
	}
	if len(visibleCandidates) == 0 {
		return schemaSimpleTypeReferenceComponent{}, newSchemaSimpleTypeDiagnostic(
			diagnosticSchemaSimpleTypeUnresolvedCode,
			input.loc,
			fmt.Sprintf("simple type reference %q cannot be resolved", input.name),
			nil,
			version,
			errSchemaSimpleTypeBaseUnresolved,
		)
	}
	simpleCandidates := make([]int, 0, len(visibleCandidates))
	for _, candidate := range visibleCandidates {
		if resolver.records[candidate].kind != ComponentKindSimpleTypeDefinition {
			continue
		}
		simpleCandidates = append(simpleCandidates, candidate)
	}
	if len(simpleCandidates) == 0 {
		return schemaSimpleTypeReferenceComponent{}, newSchemaSimpleTypeDiagnostic(
			diagnosticSchemaSimpleTypeWrongKindCode,
			input.loc,
			fmt.Sprintf("simple type reference %q does not name a simple type", input.name),
			schemaComponentLocations(resolver.records, visibleCandidates),
			version,
			fmt.Errorf("%w: %q", errSchemaSimpleTypeBaseWrongKind, input.name),
		)
	}
	if len(simpleCandidates) > 1 {
		return schemaSimpleTypeReferenceComponent{}, newSchemaSimpleTypeDiagnostic(
			diagnosticSchemaSimpleTypeAmbiguousCode,
			input.loc,
			fmt.Sprintf("simple type reference %q is ambiguous", input.name),
			schemaComponentLocations(resolver.records, simpleCandidates),
			version,
			fmt.Errorf("%w: %q", errSchemaSimpleTypeBaseAmbiguous, input.name),
		)
	}
	index := simpleCandidates[0]
	result, err := resolver.resolve(index, version)
	if err != nil {
		return schemaSimpleTypeReferenceComponent{}, err
	}
	return schemaSimpleTypeReferenceComponent{
		kind:       SimpleTypeReferenceNamed,
		name:       input.name,
		loc:        input.loc,
		id:         resolver.records[index].id,
		hasID:      true,
		variety:    result.variety,
		varietyLoc: result.varietyLoc,
		atomicKind: result.atomicKind,
		facets:     result.facets,
	}, nil
}

func (resolver *schemaSimpleTypeResolver) rejectSchemaSimpleTypeFinal(
	reference schemaSimpleTypeReferenceComponent,
	derivation schemaSimpleTypeFinalSet,
	useDescription string,
	useLoc Loc,
	version XSDVersion,
) error {
	if reference.kind == SimpleTypeReferenceAnonymous {
		return rejectAnonymousSchemaSimpleTypeFinal(reference, derivation, useDescription, useLoc, version)
	}
	if reference.kind != SimpleTypeReferenceNamed {
		return nil
	}
	if !reference.hasID || reference.id.IsZero() {
		return newSchemaBridgeInvariant(useLoc, "named simple type final check has no component identity")
	}
	value, ok := schemaSimpleTypeFinalValue(derivation)
	if !ok {
		return newSchemaBridgeInvariant(useLoc, "named simple type final check has an invalid derivation")
	}
	for index, record := range resolver.records {
		if record.id != reference.id {
			continue
		}
		result := resolver.results[index]
		if !result.present {
			return newSchemaBridgeInvariant(useLoc, "named simple type final check has no completed result")
		}
		if result.final.set&derivation == 0 {
			return nil
		}
		if result.final.loc.IsZero() {
			return newSchemaBridgeInvariant(useLoc, "named simple type final check has no final declaration location")
		}
		return newSchemaSimpleTypeFinalDiagnostic(
			useLoc,
			fmt.Sprintf("simple type %s %q prohibits %s derivation", useDescription, reference.name, value),
			result.final.loc,
			value,
			version,
		)
	}
	return newSchemaBridgeInvariant(useLoc, "named simple type final check has an unresolved component identity")
}

func rejectAnonymousSchemaSimpleTypeFinal(reference schemaSimpleTypeReferenceComponent, derivation schemaSimpleTypeFinalSet, useDescription string, useLoc Loc, version XSDVersion) error {
	if reference.anonymous == nil {
		return newSchemaBridgeInvariant(useLoc, "anonymous simple type final check has no model")
	}
	final := reference.anonymous.final
	if final.set&derivation == 0 {
		return nil
	}
	value, ok := schemaSimpleTypeFinalValue(derivation)
	if !ok || final.loc.IsZero() {
		return newSchemaBridgeInvariant(useLoc, "anonymous simple type final check has invalid policy")
	}
	return newSchemaSimpleTypeFinalDiagnostic(useLoc, fmt.Sprintf("anonymous simple type %s prohibits %s derivation", useDescription, value), final.loc, value, version)
}

func schemaSimpleTypeFinalValue(derivation schemaSimpleTypeFinalSet) (string, bool) {
	for _, item := range schemaSimpleTypeFinalValueOrder {
		if item.bit == derivation {
			return item.value, true
		}
	}
	return "", false
}

func schemaSimpleTypeComponentFromResult(result schemaSimpleTypeResult, anonymous bool) *schemaSimpleTypeComponent {
	return &schemaSimpleTypeComponent{
		loc:              result.loc,
		nodeID:           result.nodeID,
		hasNodeID:        result.hasNodeID,
		anonymous:        anonymous,
		variety:          result.variety,
		varietyLoc:       result.varietyLoc,
		atomicKind:       result.atomicKind,
		base:             result.base,
		baseLoc:          result.baseLoc,
		baseID:           result.baseID,
		hasBaseID:        result.hasBaseID,
		baseReference:    result.baseReference,
		hasBaseReference: result.hasBaseReference,
		itemType:         result.itemType,
		hasItemType:      result.hasItemType,
		memberTypes:      cloneSchemaSimpleTypeReferenceComponents(result.memberTypes),
		facets:           result.facets,
		final:            result.final,
	}
}

func invalidSimpleTypeDerivation(loc Loc, message string, related []Loc, version XSDVersion) Diagnostic {
	filteredRelated := make([]Loc, 0, len(related))
	for _, relatedLoc := range related {
		if relatedLoc.IsZero() || relatedLoc == loc {
			continue
		}
		filteredRelated = append(filteredRelated, relatedLoc)
	}
	return newSchemaSimpleTypeDiagnostic(
		diagnosticSchemaSimpleTypeBaseCode,
		loc,
		message,
		filteredRelated,
		version,
		fmt.Errorf("%w: %s", errSchemaSimpleTypeInvalidDerivation, message),
	)
}

func newSchemaSimpleTypeFinalDiagnostic(loc Loc, message string, finalLoc Loc, value string, version XSDVersion) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    diagnosticSchemaSimpleTypeBaseCode,
		loc:     loc,
		message: message,
		related: []Loc{finalLoc},
		specRef: schemaSimpleTypeRestrictionSpecRef(version),
		cause:   fmt.Errorf("%w: %s derivation is prohibited by final", errSchemaSimpleTypeInvalidDerivation, value),
	}
}

//nolint:gocognit // Keep numeric and precision facet construction in one phase.
func restrictSchemaSimpleTypeFacets(
	base schemaSimpleTypeFacetVariant,
	atomicKind schemaSimpleTypeAtomicKind,
	inputs []schemaFacetInput,
	version XSDVersion,
) (schemaSimpleTypeFacetVariant, error) {
	switch typed := base.(type) {
	case schemaDigitFacetVariant:
		switch typed.value.Kind() {
		case DigitDatatypeInteger:
			baseEnumeration, err := NewIntegerEnumerationFacets(nil, version)
			if err != nil {
				return nil, err
			}
			baseBounds, err := NewIntegerBoundFacets(nil, version)
			if err != nil {
				return nil, err
			}
			if typed.integerBounds.Version() == version {
				baseBounds = typed.integerBounds
			}
			return restrictSchemaIntegerFacets(typed.value, baseBounds, baseEnumeration, atomicKind, inputs, version)
		case DigitDatatypeDecimal:
			baseEnumeration, err := NewDecimalEnumerationFacets(nil, version)
			if err != nil {
				return nil, err
			}
			baseBounds, err := NewDecimalBoundFacets(nil, version)
			if err != nil {
				return nil, err
			}
			if typed.decimalBounds.Version() == version {
				baseBounds = typed.decimalBounds
			}
			return restrictSchemaDecimalFacets(typed.value, baseBounds, baseEnumeration, inputs, version)
		default:
			return nil, newSchemaBridgeInvariant(Loc{}, "simple type facet resolution has an unknown digit datatype")
		}
	case schemaIntegerFacetVariant:
		return restrictSchemaIntegerFacets(typed.digits, typed.bounds, typed.enumeration, atomicKind, inputs, version)
	case schemaDecimalFacetVariant:
		return restrictSchemaDecimalFacets(typed.digits, typed.bounds, typed.enumeration, inputs, version)
	case schemaPrecisionDecimalFacetVariant:
		local, err := schemaPrecisionDecimalFacetDeclarations(inputs)
		if err != nil {
			return nil, err
		}
		facets, err := RestrictPrecisionDecimalFacets(typed.value, local)
		if err != nil {
			return nil, err
		}
		return schemaPrecisionDecimalFacetVariant{value: facets}, nil
	case schemaStringFacetVariant:
		return restrictSchemaStringFacets(typed, atomicKind, inputs, version)
	case schemaBooleanFacetVariant:
		return restrictSchemaBooleanFacets(typed, inputs, version)
	case schemaAtomicFacetVariant:
		return restrictSchemaAtomicFacets(typed, atomicKind, inputs, version)
	default:
		return nil, newSchemaBridgeInvariant(Loc{}, "simple type facet resolution has an unknown datatype variant")
	}
}

func restrictSchemaAtomicFacets(base schemaAtomicFacetVariant, atomicKind schemaSimpleTypeAtomicKind, inputs []schemaFacetInput, version XSDVersion) (schemaSimpleTypeFacetVariant, error) {
	if len(inputs) == 0 {
		return base, nil
	}
	if err := validateStringWhiteSpaceFacetInputs(inputs, version); err != nil {
		return nil, err
	}
	if atomicKind == schemaSimpleTypeAtomicQName {
		return nil, unsupportedQNameSchemaDatatypeFacet(inputs[0], version)
	}
	return nil, unsupportedSchemaDatatypeFacet(inputs[0], version)
}

func restrictSchemaStringFacets(base schemaStringFacetVariant, atomicKind schemaSimpleTypeAtomicKind, inputs []schemaFacetInput, version XSDVersion) (schemaSimpleTypeFacetVariant, error) {
	local, err := schemaStringFacetDeclarations(inputs, version)
	if err != nil {
		return nil, err
	}
	if atomicKind == schemaSimpleTypeAtomicNMTOKEN || atomicKind == schemaSimpleTypeAtomicNCName {
		validationErr := validateSchemaNameEnumerationBaseValueSpace(local.enumeration, atomicKind, version)
		if validationErr != nil {
			return nil, validationErr
		}
	}
	enumeration, err := restrictSchemaStringEnumeration(base, local.enumeration)
	if err != nil {
		return nil, err
	}
	if atomicKind == schemaSimpleTypeAtomicNCName {
		if whiteSpaceErr := rejectNCNameWhiteSpaceFacets(inputs, version); whiteSpaceErr != nil {
			return nil, whiteSpaceErr
		}
	}
	whiteSpace, err := restrictStringWhiteSpaceFacet(base.whiteSpace, local.whiteSpace, version)
	if err != nil {
		return nil, err
	}
	if local.deferredUnsupported != nil {
		return nil, local.deferredUnsupported
	}
	return schemaStringFacetVariant{enumeration: enumeration, whiteSpace: &whiteSpace}, nil
}

func rejectNCNameWhiteSpaceFacets(inputs []schemaFacetInput, version XSDVersion) error {
	for _, input := range inputs {
		if input.kind == schemaFacetWhiteSpace {
			return unsupportedSchemaDatatypeFacet(input, version)
		}
	}
	return nil
}

func restrictSchemaStringEnumeration(base schemaStringFacetVariant, local StringEnumerationFacetDeclarations) (StringEnumerationFacets, error) {
	if base.whiteSpace == nil {
		return StringEnumerationFacets{}, newSchemaBridgeInvariant(Loc{}, "string enumeration base has no whiteSpace facet")
	}
	switch base.whiteSpace.Value() {
	case "preserve":
		return RestrictStringEnumerationFacets(base.enumeration, local)
	case "replace":
		return restrictStringEnumerationFacetsInValueSpace(base.enumeration, local, replaceXMLWhitespace)
	case "collapse":
		return restrictStringEnumerationFacetsInValueSpace(base.enumeration, local, collapseXMLWhitespace)
	default:
		return StringEnumerationFacets{}, newSchemaBridgeInvariant(base.whiteSpace.Loc(), "string enumeration base has invalid whiteSpace facet")
	}
}

func restrictSchemaIntegerFacets(
	base DigitFacets,
	baseBounds IntegerBoundFacets,
	baseEnumeration IntegerEnumerationFacets,
	atomicKind schemaSimpleTypeAtomicKind,
	inputs []schemaFacetInput,
	version XSDVersion,
) (schemaSimpleTypeFacetVariant, error) {
	local, err := schemaNumericFacetDeclarations(inputs, DigitDatatypeInteger, atomicKind, version)
	if err != nil {
		return nil, err
	}
	digits, err := RestrictDigitFacets(base, local.digits)
	if err != nil {
		return nil, err
	}
	bounds, err := RestrictIntegerBoundFacets(baseBounds, local.integerBounds)
	if err != nil {
		return nil, err
	}
	err = validateSchemaIntegerEnumerationBaseValueSpace(base, baseBounds, local.integerEnumeration, version)
	if err != nil {
		return nil, err
	}
	enumeration, err := RestrictIntegerEnumerationFacets(baseEnumeration, local.integerEnumeration)
	if err != nil {
		return nil, err
	}
	if local.deferredUnsupported != nil {
		return nil, local.deferredUnsupported
	}
	return schemaIntegerFacetVariant{digits: digits, enumeration: enumeration, bounds: bounds}, nil
}

func validateSchemaUnsignedLong10FacetLexical(atomicKind schemaSimpleTypeAtomicKind, input schemaFacetInput, version XSDVersion) error {
	if atomicKind != schemaSimpleTypeAtomicUnsignedLong || version != XSDVersion10 {
		return nil
	}
	lexical := collapseXMLWhitespace(input.lexical)
	if len(lexical) < 2 || lexical[0] != '+' && lexical[0] != '-' || !schemaUnsignedLong10Lexical(lexical[1:]) {
		return nil
	}
	loc := schemaFacetValueLocation(input)
	cause := Diagnostic{
		class: FailureInvalid, code: InvalidIntegerLexicalCode, loc: loc,
		message: "invalid XSD 1.0 xs:unsignedLong lexical representation",
		specRef: "xsd10-datatypes#unsignedLong-lexical-representation",
		cause:   errSchemaUnsignedLong10FacetLexical,
	}
	if input.kind == schemaFacetEnumeration {
		return invalidEnumerationLexicalDiagnostic("unsignedLong", version, input.loc, cause)
	}
	boundKind, ok := schemaBoundKindFromFacet(input.kind)
	if ok {
		return invalidBoundLexicalDiagnostic(boundKind, loc, version, cause)
	}
	return nil
}

func restrictSchemaDecimalFacets(
	base DigitFacets,
	baseBounds DecimalBoundFacets,
	baseEnumeration DecimalEnumerationFacets,
	inputs []schemaFacetInput,
	version XSDVersion,
) (schemaSimpleTypeFacetVariant, error) {
	local, err := schemaNumericFacetDeclarations(inputs, DigitDatatypeDecimal, schemaSimpleTypeAtomicDecimal, version)
	if err != nil {
		return nil, err
	}
	digits, err := RestrictDigitFacets(base, local.digits)
	if err != nil {
		return nil, err
	}
	bounds, err := RestrictDecimalBoundFacets(baseBounds, local.decimalBounds)
	if err != nil {
		return nil, err
	}
	err = validateSchemaDecimalEnumerationBaseValueSpace(base, baseBounds, local.decimalEnumeration, version)
	if err != nil {
		return nil, err
	}
	enumeration, err := RestrictDecimalEnumerationFacets(baseEnumeration, local.decimalEnumeration)
	if err != nil {
		return nil, err
	}
	if local.deferredUnsupported != nil {
		return nil, local.deferredUnsupported
	}
	return schemaDecimalFacetVariant{digits: digits, enumeration: enumeration, bounds: bounds}, nil
}

func validateSchemaIntegerEnumerationBaseValueSpace(
	base DigitFacets,
	bounds IntegerBoundFacets,
	local IntegerEnumerationFacetDeclarations,
	version XSDVersion,
) error {
	if local.Values == nil {
		return nil
	}
	for index := range local.Values {
		declaration := local.Values[index]
		err := base.ValidateInteger(declaration.Value(), declaration.Loc())
		if err != nil {
			if !errors.Is(err, errDigitFacetValueViolation) {
				return err
			}
			return schemaEnumerationBaseValueSpaceDiagnostic(
				declaration.Loc(),
				schemaDigitFacetViolationLocations(base, err),
				version,
				"integer",
				err,
			)
		}
		err = bounds.ValidateInteger(declaration.Value(), declaration.Loc())
		if err != nil {
			if !errors.Is(err, errBoundValueViolation) {
				return err
			}
			return schemaEnumerationBaseValueSpaceDiagnostic(
				declaration.Loc(),
				schemaFacetViolationLocations(err),
				version,
				"integer",
				err,
			)
		}
	}
	return nil
}

func validateSchemaDecimalEnumerationBaseValueSpace(
	base DigitFacets,
	bounds DecimalBoundFacets,
	local DecimalEnumerationFacetDeclarations,
	version XSDVersion,
) error {
	if local.Values == nil {
		return nil
	}
	for index := range local.Values {
		declaration := local.Values[index]
		err := base.ValidateDecimal(declaration.Value(), declaration.Loc())
		if err != nil {
			if !errors.Is(err, errDigitFacetValueViolation) {
				return err
			}
			return schemaEnumerationBaseValueSpaceDiagnostic(
				declaration.Loc(),
				schemaDigitFacetViolationLocations(base, err),
				version,
				"decimal",
				err,
			)
		}
		err = bounds.ValidateDecimal(declaration.Value(), declaration.Loc())
		if err != nil {
			if !errors.Is(err, errBoundValueViolation) {
				return err
			}
			return schemaEnumerationBaseValueSpaceDiagnostic(
				declaration.Loc(),
				schemaFacetViolationLocations(err),
				version,
				"decimal",
				err,
			)
		}
	}
	return nil
}

func schemaFacetViolationLocations(violation error) []Loc {
	var diagnostic Diagnostic
	if errors.As(violation, &diagnostic) {
		return diagnostic.Related()
	}
	return nil
}

func schemaDigitFacetViolationLocations(base DigitFacets, violation error) []Loc {
	var diagnostic Diagnostic
	if errors.As(violation, &diagnostic) {
		if related := diagnostic.Related(); len(related) != 0 {
			return related
		}
	}
	related := make([]Loc, 0, 2)
	if loc, ok := base.TotalDigitsLoc(); ok && !loc.IsZero() {
		related = append(related, loc)
	}
	if loc, ok := base.FractionDigitsLoc(); ok && !loc.IsZero() {
		related = append(related, loc)
	}
	return related
}

func schemaEnumerationBaseValueSpaceDiagnostic(
	loc Loc,
	related []Loc,
	version XSDVersion,
	datatype string,
	cause error,
) error {
	return newEnumerationDiagnostic(
		FailureInvalid,
		InvalidEnumerationRestrictionCode,
		loc,
		enumerationSpecRef(version, enumerationRestrictionRule),
		"local "+datatype+" enumeration value is not in the base value space",
		related,
		fmt.Errorf("%w: %w", errInvalidEnumerationRestriction, cause),
	)
}

func validateSchemaNameEnumerationBaseValueSpace(local StringEnumerationFacetDeclarations, kind schemaSimpleTypeAtomicKind, version XSDVersion) error {
	if local.Values == nil {
		return nil
	}
	for index := range local.Values {
		declaration := local.Values[index]
		value := collapseXMLWhitespace(declaration.Value())
		if kind == schemaSimpleTypeAtomicNMTOKEN && validXMLNmtoken(value) || kind == schemaSimpleTypeAtomicNCName && validNCName(value) {
			continue
		}
		datatype := "NMTOKEN"
		cause := fmt.Errorf("%w: %q", errSchemaNMTOKENValueViolation, value)
		if kind == schemaSimpleTypeAtomicNCName {
			datatype = "NCName"
			cause = fmt.Errorf("%w: %q", errSchemaNCNameValueViolation, value)
		}
		return schemaEnumerationBaseValueSpaceDiagnostic(
			declaration.Loc(),
			nil,
			version,
			datatype,
			cause,
		)
	}
	return nil
}

type schemaStringFacetDeclarationSet struct {
	enumeration         StringEnumerationFacetDeclarations
	whiteSpace          *StringWhiteSpaceFacet
	deferredUnsupported error
}

func schemaStringFacetDeclarations(inputs []schemaFacetInput, version XSDVersion) (schemaStringFacetDeclarationSet, error) {
	var enumeration []StringEnumerationFacet
	var whiteSpace *StringWhiteSpaceFacet
	var deferredUnsupported error
	for _, input := range inputs {
		declaration, err := schemaStringFacetDeclaration(input, whiteSpace != nil, version)
		if err != nil {
			return schemaStringFacetDeclarationSet{}, err
		}
		if declaration.enumeration != nil {
			enumeration = append(enumeration, *declaration.enumeration)
			continue
		}
		if declaration.whiteSpace != nil {
			whiteSpace = declaration.whiteSpace
			continue
		}
		if declaration.deferredUnsupported == nil {
			continue
		}
		if deferredUnsupported == nil {
			deferredUnsupported = declaration.deferredUnsupported
		}
	}
	return schemaStringFacetDeclarationSet{
		enumeration:         NewStringEnumerationFacetDeclarations(enumeration),
		whiteSpace:          whiteSpace,
		deferredUnsupported: deferredUnsupported,
	}, nil
}

type schemaStringFacetDeclarationResult struct {
	enumeration         *StringEnumerationFacet
	whiteSpace          *StringWhiteSpaceFacet
	deferredUnsupported error
}

func schemaStringFacetDeclaration(input schemaFacetInput, duplicateWhiteSpace bool, version XSDVersion) (schemaStringFacetDeclarationResult, error) {
	if input.kind == schemaFacetEnumeration {
		facet, err := ParseStringEnumerationFacetFor(version, input.lexical, schemaFacetValueLocation(input))
		if err != nil {
			return schemaStringFacetDeclarationResult{}, err
		}
		return schemaStringFacetDeclarationResult{enumeration: &facet}, nil
	}
	if input.kind == schemaFacetWhiteSpace {
		facet, err := schemaStringWhiteSpaceDeclaration(input, duplicateWhiteSpace, version)
		if err != nil {
			return schemaStringFacetDeclarationResult{}, err
		}
		return schemaStringFacetDeclarationResult{whiteSpace: facet}, nil
	}
	deferred, err := schemaStringUnsupportedFacet(input, version)
	if err != nil {
		return schemaStringFacetDeclarationResult{}, err
	}
	return schemaStringFacetDeclarationResult{deferredUnsupported: deferred}, nil
}

func schemaStringUnsupportedFacet(input schemaFacetInput, version XSDVersion) (error, error) {
	err := unsupportedSchemaDatatypeFacet(input, version)
	if err == nil {
		return nil, nil
	}
	if isUnsupportedSchemaDatatypeFacetError(err) {
		return err, nil
	}
	return nil, err
}

func schemaStringWhiteSpaceDeclaration(input schemaFacetInput, duplicate bool, version XSDVersion) (*StringWhiteSpaceFacet, error) {
	if duplicate {
		return nil, duplicateStringWhiteSpaceFacetDiagnostic(schemaFacetValueLocation(input), version)
	}
	facet, err := ParseStringWhiteSpaceFacetForWithFixed(version, input.lexical, schemaFacetValueLocation(input), input.fixed)
	if err != nil {
		return nil, err
	}
	return &facet, nil
}

func isUnsupportedSchemaDatatypeFacetError(err error) bool {
	var diagnostic Diagnostic
	return errors.As(err, &diagnostic) && diagnostic.Class() == FailureUnsupported
}

type schemaNumericFacetDeclarationSet struct {
	digits              DigitFacetDeclarations
	integerEnumeration  IntegerEnumerationFacetDeclarations
	decimalEnumeration  DecimalEnumerationFacetDeclarations
	integerBounds       IntegerBoundFacetDeclarations
	decimalBounds       DecimalBoundFacetDeclarations
	deferredUnsupported error
}

func restrictSchemaBooleanFacets(base schemaBooleanFacetVariant, inputs []schemaFacetInput, version XSDVersion) (schemaSimpleTypeFacetVariant, error) {
	if len(inputs) == 0 {
		return base, nil
	}

	var unsupported error
	for _, input := range inputs {
		err := unsupportedSchemaBooleanFacet(input, version)
		if err == nil {
			return nil, newSchemaBridgeInvariant(input.loc, "boolean facet restriction produced no result")
		}
		var diagnostic Diagnostic
		if !errors.As(err, &diagnostic) {
			return nil, err
		}
		if diagnostic.Class() != FailureUnsupported {
			return nil, err
		}
		if unsupported == nil {
			unsupported = err
		}
	}
	return nil, unsupported
}

func unsupportedSchemaBooleanFacet(input schemaFacetInput, version XSDVersion) error {
	if err := validateSchemaBooleanFacetInput(input, version); err != nil {
		return err
	}
	err := unsupportedSchemaDatatypeFacet(input, version)
	var diagnostic Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Class() != FailureUnsupported {
		return err
	}
	diagnostic.specRef = schemaBooleanDatatypeSpecRef(version)
	return diagnostic
}

func validateSchemaBooleanFacetInput(input schemaFacetInput, version XSDVersion) error {
	if err := validateOrdinarySchemaFacetInput(input); err != nil {
		return err
	}
	valueLoc := schemaFacetValueLocation(input)
	switch input.kind {
	case schemaFacetEnumeration, schemaFacetMinInclusive, schemaFacetMinExclusive, schemaFacetMaxInclusive, schemaFacetMaxExclusive:
		_, err := ParseStrictBooleanFor(version, input.lexical, valueLoc)
		return err
	case schemaFacetTotalDigits:
		_, err := ParseTotalDigitsFor(version, input.lexical, valueLoc)
		return err
	case schemaFacetFractionDigits:
		_, err := ParseFractionDigitsFor(version, input.lexical, valueLoc)
		return err
	case schemaFacetLength, schemaFacetMinLength, schemaFacetMaxLength:
		value, err := ParseStrictInteger(input.lexical, valueLoc)
		if err != nil {
			return err
		}
		if value.Sign() < 0 {
			return newSchemaCompositionDiagnostic(valueLoc, schemaFacetName(input.kind)+" facet value must be non-negative")
		}
		return nil
	case schemaFacetWhiteSpace:
		if _, err := ParseStringWhiteSpaceFacetFor(version, input.lexical, valueLoc); err != nil {
			return err
		}
		return validateSchemaBooleanFacetEnum(input, "collapse")
	case schemaFacetExplicitTimezone:
		return validateSchemaBooleanFacetEnum(input, "prohibited", "optional", "required")
	case schemaFacetPattern:
		return nil
	case schemaFacetMinScale, schemaFacetMaxScale, schemaFacetPrecision:
		return nil
	default:
		return newSchemaBridgeInvariant(input.loc, "boolean facet has an unknown kind")
	}
}

func validateSchemaBooleanFacetEnum(input schemaFacetInput, values ...string) error {
	value := collapseXMLWhitespace(input.lexical)
	for _, allowed := range values {
		if value == allowed {
			return nil
		}
	}
	return newSchemaCompositionDiagnostic(
		schemaFacetValueLocation(input),
		schemaFacetName(input.kind)+" facet value is invalid",
	)
}

func schemaBooleanDatatypeSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaBooleanDatatypeXSD10SpecRef
	}
	return schemaBooleanDatatypeXSD11SpecRef
}

//nolint:gocognit,funlen // Keep the supported numeric facet mapping and unsupported facet boundary in one lexical pass.
func schemaNumericFacetDeclarations(
	inputs []schemaFacetInput,
	kind DigitDatatype,
	atomicKind schemaSimpleTypeAtomicKind,
	version XSDVersion,
) (schemaNumericFacetDeclarationSet, error) {
	var totalDigits *TotalDigitsFacet
	var fractionDigits *FractionDigitsFacet
	var integerEnumeration []IntegerEnumerationFacet
	var decimalEnumeration []DecimalEnumerationFacet
	var integerBounds []IntegerBoundFacet
	var decimalBounds []DecimalBoundFacet
	var deferredUnsupported error
	if kind != DigitDatatypeInteger && kind != DigitDatatypeDecimal {
		return schemaNumericFacetDeclarationSet{}, newSchemaBridgeInvariant(Loc{}, "simple type facet collection has an unknown digit datatype")
	}
	for _, input := range inputs {
		if err := validateSchemaUnsignedLong10FacetLexical(atomicKind, input, version); err != nil {
			return schemaNumericFacetDeclarationSet{}, err
		}
		loc := schemaFacetValueLocation(input)
		switch input.kind {
		case schemaFacetTotalDigits:
			facet, err := ParseTotalDigitsFacetWithFixed(input.lexical, loc, input.fixed, version)
			if err != nil {
				return schemaNumericFacetDeclarationSet{}, err
			}
			totalDigits = &facet
		case schemaFacetFractionDigits:
			facet, err := ParseFractionDigitsFacetWithFixed(input.lexical, loc, input.fixed, version)
			if err != nil {
				return schemaNumericFacetDeclarationSet{}, err
			}
			fractionDigits = &facet
		case schemaFacetEnumeration:
			enumerationLoc := input.loc
			switch kind {
			case DigitDatatypeInteger:
				facet, err := ParseIntegerEnumerationFacetFor(version, input.lexical, enumerationLoc)
				if err != nil {
					return schemaNumericFacetDeclarationSet{}, err
				}
				integerEnumeration = append(integerEnumeration, facet)
			case DigitDatatypeDecimal:
				facet, err := ParseDecimalEnumerationFacetFor(version, input.lexical, enumerationLoc)
				if err != nil {
					return schemaNumericFacetDeclarationSet{}, err
				}
				decimalEnumeration = append(decimalEnumeration, facet)
			default:
				return schemaNumericFacetDeclarationSet{}, newSchemaBridgeInvariant(input.loc, "numeric facet declarations have an unknown datatype")
			}
		case schemaFacetMinInclusive, schemaFacetMinExclusive, schemaFacetMaxInclusive, schemaFacetMaxExclusive:
			boundKind, ok := schemaBoundKindFromFacet(input.kind)
			if !ok {
				return schemaNumericFacetDeclarationSet{}, newSchemaBridgeInvariant(input.loc, "simple type bound facet has an unknown kind")
			}
			if kind == DigitDatatypeInteger {
				facet, err := ParseIntegerBoundFacetWithFixed(boundKind, input.lexical, loc, input.fixed, version)
				if err != nil {
					return schemaNumericFacetDeclarationSet{}, err
				}
				integerBounds = append(integerBounds, facet)
				continue
			}
			facet, err := ParseDecimalBoundFacetWithFixed(boundKind, input.lexical, loc, input.fixed, version)
			if err != nil {
				return schemaNumericFacetDeclarationSet{}, err
			}
			decimalBounds = append(decimalBounds, facet)
		case schemaFacetWhiteSpace:
			if _, err := ParseStringWhiteSpaceFacetFor(version, input.lexical, loc); err != nil {
				return schemaNumericFacetDeclarationSet{}, err
			}
			err := unsupportedSchemaDatatypeFacet(input, version)
			if err == nil {
				continue
			}
			var diagnostic Diagnostic
			if !errors.As(err, &diagnostic) || diagnostic.Class() != FailureUnsupported {
				return schemaNumericFacetDeclarationSet{}, err
			}
			if deferredUnsupported == nil {
				deferredUnsupported = err
			}
		case schemaFacetMinScale, schemaFacetMaxScale, schemaFacetPattern,
			schemaFacetLength, schemaFacetMinLength, schemaFacetMaxLength,
			schemaFacetPrecision, schemaFacetExplicitTimezone:
			err := unsupportedSchemaDatatypeFacet(input, version)
			if err == nil {
				continue
			}
			var diagnostic Diagnostic
			if !errors.As(err, &diagnostic) || diagnostic.Class() != FailureUnsupported {
				return schemaNumericFacetDeclarationSet{}, err
			}
			if deferredUnsupported == nil {
				deferredUnsupported = err
			}
		default:
			return schemaNumericFacetDeclarationSet{}, newSchemaBridgeInvariant(input.loc, "simple type facet has an unknown kind")
		}
	}
	return schemaNumericFacetDeclarationSet{
		digits:              NewDigitFacetDeclarations(totalDigits, fractionDigits),
		integerEnumeration:  NewIntegerEnumerationFacetDeclarations(integerEnumeration),
		decimalEnumeration:  NewDecimalEnumerationFacetDeclarations(decimalEnumeration),
		integerBounds:       NewIntegerBoundFacetDeclarations(integerBounds),
		decimalBounds:       NewDecimalBoundFacetDeclarations(decimalBounds),
		deferredUnsupported: deferredUnsupported,
	}, nil
}

func schemaBoundKindFromFacet(kind schemaFacetKind) (BoundKind, bool) {
	switch kind {
	case schemaFacetMinInclusive:
		return BoundMinInclusive, true
	case schemaFacetMinExclusive:
		return BoundMinExclusive, true
	case schemaFacetMaxInclusive:
		return BoundMaxInclusive, true
	case schemaFacetMaxExclusive:
		return BoundMaxExclusive, true
	case schemaFacetTotalDigits, schemaFacetFractionDigits, schemaFacetMinScale, schemaFacetMaxScale,
		schemaFacetPattern, schemaFacetEnumeration, schemaFacetWhiteSpace, schemaFacetLength,
		schemaFacetMinLength, schemaFacetMaxLength, schemaFacetPrecision, schemaFacetExplicitTimezone:
		return 0, false
	default:
		return 0, false
	}
}

//nolint:funlen // Keep the facet-kind to parser mapping explicit and located.
func schemaPrecisionDecimalFacetDeclarations(inputs []schemaFacetInput) (PrecisionDecimalFacetDeclarations, error) {
	var totalDigits *PrecisionDecimalTotalDigitsFacet
	var minScale *PrecisionDecimalMinScaleFacet
	var maxScale *PrecisionDecimalMaxScaleFacet
	var whiteSpace *PrecisionDecimalWhiteSpaceFacet
	var patterns []PrecisionDecimalPatternFacet
	var enumeration []PrecisionDecimalEnumerationFacet
	var minInclusive *PrecisionDecimalMinInclusiveFacet
	var minExclusive *PrecisionDecimalMinExclusiveFacet
	var maxInclusive *PrecisionDecimalMaxInclusiveFacet
	var maxExclusive *PrecisionDecimalMaxExclusiveFacet
	for _, input := range inputs {
		loc := schemaFacetValueLocation(input)
		var err error
		switch input.kind {
		case schemaFacetTotalDigits:
			facet, parseErr := ParsePrecisionDecimalTotalDigitsFacetWithFixed(input.lexical, loc, input.fixed)
			err = parseErr
			totalDigits = &facet
		case schemaFacetMinScale:
			facet, parseErr := ParsePrecisionDecimalMinScaleFacetWithFixed(input.lexical, loc, input.fixed)
			err = parseErr
			minScale = &facet
		case schemaFacetMaxScale:
			facet, parseErr := ParsePrecisionDecimalMaxScaleFacetWithFixed(input.lexical, loc, input.fixed)
			err = parseErr
			maxScale = &facet
		case schemaFacetPattern:
			facet, parseErr := ParsePrecisionDecimalPatternFacet(input.lexical, loc)
			err = parseErr
			patterns = append(patterns, facet)
		case schemaFacetEnumeration:
			facet, parseErr := ParsePrecisionDecimalEnumerationFacet(input.lexical, loc)
			err = parseErr
			enumeration = append(enumeration, facet)
		case schemaFacetMinInclusive:
			facet, parseErr := ParsePrecisionDecimalMinInclusiveFacetWithFixed(input.lexical, loc, input.fixed)
			err = parseErr
			minInclusive = &facet
		case schemaFacetMinExclusive:
			facet, parseErr := ParsePrecisionDecimalMinExclusiveFacetWithFixed(input.lexical, loc, input.fixed)
			err = parseErr
			minExclusive = &facet
		case schemaFacetMaxInclusive:
			facet, parseErr := ParsePrecisionDecimalMaxInclusiveFacetWithFixed(input.lexical, loc, input.fixed)
			err = parseErr
			maxInclusive = &facet
		case schemaFacetMaxExclusive:
			facet, parseErr := ParsePrecisionDecimalMaxExclusiveFacetWithFixed(input.lexical, loc, input.fixed)
			err = parseErr
			maxExclusive = &facet
		case schemaFacetWhiteSpace:
			facet, parseErr := ParsePrecisionDecimalWhiteSpaceFacet(input.lexical, loc)
			facet.fixed = input.fixed
			err = parseErr
			whiteSpace = &facet
		case schemaFacetFractionDigits, schemaFacetLength, schemaFacetMinLength, schemaFacetMaxLength, schemaFacetPrecision, schemaFacetExplicitTimezone:
			return PrecisionDecimalFacetDeclarations{}, ValidatePrecisionDecimalFacetName(schemaFacetName(input.kind), loc)
		default:
			return PrecisionDecimalFacetDeclarations{}, ValidatePrecisionDecimalFacetName(schemaFacetName(input.kind), loc)
		}
		if err != nil {
			return PrecisionDecimalFacetDeclarations{}, err
		}
	}
	return NewPrecisionDecimalFacetDeclarationsAll(
		totalDigits,
		minScale,
		maxScale,
		patterns,
		enumeration,
		minInclusive,
		minExclusive,
		maxInclusive,
		maxExclusive,
		whiteSpace,
	), nil
}

func schemaFacetValueLocation(input schemaFacetInput) Loc {
	if !input.valueLoc.IsZero() {
		return input.valueLoc
	}
	return input.loc
}

func unsupportedSchemaDatatypeFacet(input schemaFacetInput, version XSDVersion) error {
	if err := validateOrdinarySchemaFacetInput(input); err != nil {
		return err
	}
	if version == XSDVersion10 && isXSD11SimpleTypeFacet(schemaFacetName(input.kind)) {
		return newXSD11FeatureMismatch(
			FeatureDatatypeFacets,
			UnsupportedDatatypeFacetCode,
			input.loc,
			fmt.Sprintf("simple type restriction facet <%s> is an XSD 1.1-only construct", schemaFacetName(input.kind)),
		)
	}
	feature, ok := LookupUnsupportedFeature(FeatureDatatypeFacets)
	if !ok {
		return newDiagnostic(
			FailureInternal,
			diagnosticUnregisteredFeatureCode,
			schemaFacetValueLocation(input),
			"datatype facet feature is not registered",
			nil,
		)
	}
	return newUnsupportedForVersion(
		feature,
		UnsupportedDatatypeFacetCode,
		input.loc,
		fmt.Sprintf("simple type restriction facet <%s> is not implemented for this datatype", schemaFacetName(input.kind)),
		version,
	)
}

func unsupportedQNameSchemaDatatypeFacet(input schemaFacetInput, version XSDVersion) error {
	err := unsupportedSchemaDatatypeFacet(input, version)
	var diagnostic Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Class() != FailureUnsupported {
		return err
	}
	if errors.Is(err, errLanguagePolicyMismatch) {
		version = XSDVersion11
	}
	diagnostic.specRef = qnameFacetSpecRef(version)
	return diagnostic
}

func qnameFacetSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return "xsd10-datatypes#QName-facets"
	}
	return "xsd11-datatypes#QName-facets"
}

func validateOrdinarySchemaFacetInput(input schemaFacetInput) error {
	valueLoc := schemaFacetValueLocation(input)
	switch input.kind {
	case schemaFacetMinScale, schemaFacetMaxScale:
		value, err := ParseStrictInteger(collapseXMLWhitespace(input.lexical), valueLoc)
		if err != nil {
			return err
		}
		if value.Sign() < 0 {
			return newSchemaCompositionDiagnostic(valueLoc, schemaFacetName(input.kind)+" facet value must be non-negative")
		}
	case schemaFacetPrecision:
		value, err := ParseStrictInteger(collapseXMLWhitespace(input.lexical), valueLoc)
		if err != nil {
			return err
		}
		if value.Sign() <= 0 {
			return newSchemaCompositionDiagnostic(valueLoc, "precision facet value must be positive")
		}
	case schemaFacetTotalDigits, schemaFacetFractionDigits, schemaFacetPattern, schemaFacetEnumeration,
		schemaFacetMinInclusive, schemaFacetMinExclusive, schemaFacetMaxInclusive, schemaFacetMaxExclusive,
		schemaFacetWhiteSpace, schemaFacetLength, schemaFacetMinLength, schemaFacetMaxLength,
		schemaFacetExplicitTimezone:
		return nil
	default:
		return newSchemaBridgeInvariant(input.loc, "simple type facet has an unknown kind")
	}
	return nil
}

func (resolver *schemaSimpleTypeResolver) cycleDiagnostic(input *schemaSimpleTypeInput, version XSDVersion) error {
	loc := simpleTypeInputReferenceLoc(input)
	start := 0
	found := false
	for position, current := range resolver.stack {
		if current == input {
			start = position
			found = true
			break
		}
	}
	if !found {
		return newSchemaBridgeInvariant(loc, "simple type cycle state is missing its stack entry")
	}
	if loc.IsZero() {
		loc = resolver.stackFallbackLoc[start]
	}
	related := make([]Loc, 0, len(resolver.stack)-start)
	for position, current := range resolver.stack[start:] {
		currentLoc := simpleTypeInputReferenceLoc(current)
		if currentLoc.IsZero() {
			fallbackIndex := start + position
			if fallbackIndex < len(resolver.stackFallbackLoc) {
				currentLoc = resolver.stackFallbackLoc[fallbackIndex]
			}
		}
		if currentLoc.IsZero() || currentLoc == loc {
			continue
		}
		related = append(related, currentLoc)
	}
	return newSchemaSimpleTypeDiagnostic(
		diagnosticSchemaSimpleTypeCycleCode,
		loc,
		"simple type definitions form a cycle",
		related,
		version,
		fmt.Errorf("%w: source %s", errSchemaSimpleTypeBaseCycle, loc.Source()),
	)
}

func simpleTypeInputReferenceLoc(input *schemaSimpleTypeInput) Loc {
	if input == nil {
		return Loc{}
	}
	model := input.model
	if model == nil {
		if !input.baseLoc.IsZero() {
			return input.baseLoc
		}
		return input.loc
	}
	switch typed := model.(type) {
	case *schemaSimpleTypeRestrictionModelInput:
		if typed != nil && !typed.base.loc.IsZero() {
			return typed.base.loc
		}
	case *schemaSimpleTypeListModelInput:
		if typed != nil && !typed.itemType.loc.IsZero() {
			return typed.itemType.loc
		}
	case *schemaSimpleTypeUnionModelInput:
		if typed != nil && len(typed.members) > 0 && !typed.members[0].loc.IsZero() {
			return typed.members[0].loc
		}
	}
	return input.loc
}

func schemaComponentLocations(records []schemaComponentRecord, indices []int) []Loc {
	locations := make([]Loc, 0, len(indices))
	for _, index := range indices {
		if records[index].loc.IsZero() {
			continue
		}
		locations = append(locations, records[index].loc)
	}
	return locations
}

func newSchemaSimpleTypeDiagnostic(code string, loc Loc, message string, related []Loc, version XSDVersion, cause error) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    code,
		loc:     loc,
		message: message,
		related: append([]Loc(nil), related...),
		specRef: schemaSimpleTypeSpecRef(version),
		cause:   cause,
	}
}

func newSchemaSimpleTypeFinalEditionMismatch(attribute syntaxAttribute, value string) Diagnostic {
	return Diagnostic{
		class:   FailureInvalid,
		code:    invalidSchemaCompositionCode,
		loc:     attribute.loc,
		message: fmt.Sprintf("attribute %q has an invalid final value %q", attribute.name.local, value),
		specRef: schemaSimpleTypeXSD10SpecRef,
		cause:   fmt.Errorf("%w: simple type final value %q is not available in the selected XSD 1.0 policy", errLanguagePolicyMismatch, value),
	}
}

func schemaSimpleTypeSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaSimpleTypeXSD10SpecRef
	}
	return schemaSimpleTypeXSD11SpecRef
}

func schemaSimpleTypeRestrictionSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaSimpleTypeRestrictionXSD10SpecRef
	}
	return schemaSimpleTypeRestrictionXSD11SpecRef
}

func newSchemaCompositionDiagnostic(loc Loc, message string) Diagnostic {
	return newDiagnostic(FailureInvalid, invalidSchemaCompositionCode, loc, message, nil)
}

func schemaInvalidWithSpecRef(err error, specRef string) error {
	if err == nil || specRef == "" {
		return err
	}
	var diagnostic Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Class() != FailureInvalid || diagnostic.SpecRef() != "" {
		return err
	}
	if diagnostic.Code() != invalidSchemaCompositionCode && diagnostic.Code() != invalidSchemaConditionalCode {
		return err
	}
	diagnostic.specRef = specRef
	return diagnostic
}

func newSchemaBridgeInvariant(loc Loc, message string) Diagnostic {
	return newDiagnostic(FailureInternal, diagnosticSchemaBridgeInvariantCode, loc, message, nil)
}

func newSchemaSyntaxUnsupported(loc Loc, message string) Diagnostic {
	feature, ok := LookupUnsupportedFeature(FeatureSchemaSyntax)
	if !ok {
		return newDiagnostic(
			FailureInternal,
			diagnosticSyntaxFeatureCode,
			loc,
			"schema syntax feature is not registered",
			nil,
		)
	}
	return newUnsupported(feature, UnsupportedSchemaSyntaxCode, loc, message)
}

func newSchemaSyntaxUnsupportedForVersion(loc Loc, message string, version XSDVersion) Diagnostic {
	feature, ok := LookupUnsupportedFeature(FeatureSchemaSyntax)
	if !ok {
		return newDiagnostic(
			FailureInternal,
			diagnosticSyntaxFeatureCode,
			loc,
			"schema syntax feature is not registered",
			nil,
		)
	}
	return newUnsupportedForVersion(feature, UnsupportedSchemaSyntaxCode, loc, message, version)
}

func newSchemaAnyAttributeUnsupported(loc Loc, version XSDVersion) Diagnostic {
	feature, ok := LookupUnsupportedFeature(FeatureSchemaSyntax)
	if !ok {
		return newDiagnostic(
			FailureInternal,
			diagnosticSyntaxFeatureCode,
			loc,
			"schema syntax feature is not registered",
			errSchemaAnyAttributeUnsupported,
		)
	}
	diagnostic := newUnsupportedForVersionWithCause(
		feature,
		UnsupportedSchemaSyntaxCode,
		loc,
		"anyAttribute wildcards are not implemented",
		version,
		errSchemaAnyAttributeUnsupported,
	)
	if diagnostic.Class() == FailureUnsupported {
		diagnostic.specRef = schemaAnyAttributeSpecRef(version)
	}
	return diagnostic
}

func newSchemaDeferredNegativeExtensionWildcardUnsupported(loc Loc, version XSDVersion, modelPresent bool) Diagnostic {
	diagnostic := newSchemaAnyAttributeUnsupported(loc, version)
	if modelPresent {
		diagnostic.specRef = schemaComplexTypeExtensionSpecRef(version)
		return diagnostic
	}
	diagnostic.specRef = schemaComplexContentExtensionSpecRef(version)
	return diagnostic
}

func schemaDeferredNegativeExtensionWildcard(body schemaComplexTypeBodyInput) (Loc, bool) {
	switch extension := body.(type) {
	case *schemaComplexTypeExtensionBodyInput:
		if extension != nil {
			return extension.deferredNegativeWildcardLoc, extension.particle != nil
		}
	case *schemaComplexTypeGroupedExtensionBodyInput:
		if extension != nil {
			return extension.deferredNegativeWildcardLoc, true
		}
	}
	return Loc{}, false
}

func newSchemaAnyParticleUnsupported(loc Loc, message string, version XSDVersion) Diagnostic {
	feature, ok := LookupUnsupportedFeature(FeatureSchemaSyntax)
	if !ok {
		return newDiagnostic(
			FailureInternal,
			diagnosticSyntaxFeatureCode,
			loc,
			"schema syntax feature is not registered",
			errSchemaAnyParticleUnsupported,
		)
	}
	diagnostic := newUnsupportedForVersionWithCause(
		feature,
		UnsupportedSchemaSyntaxCode,
		loc,
		message,
		version,
		errSchemaAnyParticleUnsupported,
	)
	if diagnostic.Class() == FailureUnsupported {
		diagnostic.specRef = schemaAnyParticleSpecRef(version)
	}
	return diagnostic
}

func schemaAnyAttributeSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaAnyAttributeXSD10SpecRef
	}
	return schemaAnyAttributeXSD11SpecRef
}

func schemaAnyParticleSpecRef(version XSDVersion) string {
	if version == XSDVersion10 {
		return schemaAnyParticleXSD10SpecRef
	}
	return schemaAnyParticleXSD11SpecRef
}

func newXSD11FeatureMismatch(featureID FeatureID, code string, loc Loc, message string) Diagnostic {
	return newXSD11FeatureMismatchAtReference(featureID, code, loc, message, "", nil)
}

func newXSD11FeatureMismatchAtReference(featureID FeatureID, code string, loc Loc, message, specRef string, cause error) Diagnostic {
	feature, ok := LookupUnsupportedFeature(featureID)
	if !ok {
		return newDiagnostic(
			FailureInternal,
			diagnosticUnregisteredFeatureCode,
			loc,
			fmt.Sprintf("unsupported diagnostic references unregistered feature %q", featureID),
			cause,
		)
	}
	mismatchCause := fmt.Errorf("%w: feature %q is not available in the selected XSD 1.0 profile", errLanguagePolicyMismatch, featureID)
	if cause != nil {
		cause = errors.Join(cause, mismatchCause)
	}
	if cause == nil {
		cause = mismatchCause
	}
	diagnostic := newUnsupportedForVersionWithCause(feature, code, loc, message, XSDVersion11, cause)
	if diagnostic.Class() != FailureUnsupported || specRef == "" {
		return diagnostic
	}
	diagnostic.specRef = specRef
	return diagnostic
}
