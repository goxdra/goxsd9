package goxsd9

import (
	"errors"
	"fmt"
	"strconv"
)

// ComponentKind identifies the kind of schema component represented by a
// Component.
type ComponentKind string

const (
	// ComponentKindElementDeclaration identifies an element declaration.
	ComponentKindElementDeclaration ComponentKind = "element-declaration"
	// ComponentKindAttributeDeclaration identifies an attribute declaration.
	ComponentKindAttributeDeclaration ComponentKind = "attribute-declaration"
	// ComponentKindSimpleTypeDefinition identifies a simple type definition.
	ComponentKindSimpleTypeDefinition ComponentKind = "simple-type-definition"
	// ComponentKindComplexTypeDefinition identifies a complex type definition.
	ComponentKindComplexTypeDefinition ComponentKind = "complex-type-definition"
	// ComponentKindModelGroupDefinition identifies a model group definition.
	ComponentKindModelGroupDefinition ComponentKind = "model-group-definition"
	// ComponentKindAttributeGroupDefinition identifies an attribute group
	// definition.
	ComponentKindAttributeGroupDefinition ComponentKind = "attribute-group-definition"
	// ComponentKindNotationDeclaration identifies a notation declaration.
	ComponentKindNotationDeclaration ComponentKind = "notation-declaration"
)

// QName is an expanded XML qualified name. It contains a namespace URI and a
// local name, never a lexical prefix.
type QName struct {
	namespace string
	local     string
}

// NewQName constructs an expanded name. Prefix resolution belongs to the
// syntax and parsing phases, so this constructor accepts an already expanded
// namespace URI.
func NewQName(namespaceURI, local string) (QName, error) {
	if local == "" {
		return QName{}, errors.New("qualified name has an empty local name")
	}
	return QName{namespace: namespaceURI, local: local}, nil
}

// Namespace returns the namespace URI, or an empty string for no namespace.
func (name QName) Namespace() string {
	return name.namespace
}

// Local returns the local part of the name.
func (name QName) Local() string {
	return name.local
}

// IsZero reports whether the name has no local name.
func (name QName) IsZero() bool {
	return name == QName{}
}

// String formats the name as {namespace}local, or local when no namespace is
// present.
func (name QName) String() string {
	if name.namespace == "" {
		return name.local
	}
	return "{" + name.namespace + "}" + name.local
}

// ComponentID is the stable identity of a schema component within a schema
// graph. The ordinal is one-based in the lexical declaration order of its
// source document.
type ComponentID struct {
	source  SourceID
	ordinal uint64
}

// Source returns the identity of the document that declares the component.
func (id ComponentID) Source() SourceID {
	return id.source
}

// Ordinal returns the one-based declaration ordinal within the source
// document, or zero for the zero ID.
func (id ComponentID) Ordinal() uint64 {
	return id.ordinal
}

// IsZero reports whether the ID does not identify a component.
func (id ComponentID) IsZero() bool {
	return id == ComponentID{}
}

// SimpleTypeID is the stable identity of a simple-type model node. Named
// nodes also have a ComponentID; anonymous nodes use this identity because
// they are not schema components.
type SimpleTypeID struct {
	source  SourceID
	ordinal uint64
}

// ComplexTypeID identifies a complex-type model node. Anonymous nodes are
// distinct from global schema components.
type ComplexTypeID struct {
	source  SourceID
	ordinal uint64
}

// Source returns the source containing the model node.
func (id ComplexTypeID) Source() SourceID { return id.source }

// Ordinal returns the one-based model-node ordinal.
func (id ComplexTypeID) Ordinal() uint64 { return id.ordinal }

// IsZero reports whether the ID is empty.
func (id ComplexTypeID) IsZero() bool { return id == ComplexTypeID{} }

// Source returns the identity of the document containing the model node.
func (id SimpleTypeID) Source() SourceID {
	return id.source
}

// Ordinal returns the one-based model-node ordinal within the source
// document, or zero for the zero ID.
func (id SimpleTypeID) Ordinal() uint64 {
	return id.ordinal
}

// IsZero reports whether the ID does not identify a model node.
func (id SimpleTypeID) IsZero() bool {
	return id == SimpleTypeID{}
}

// SimpleTypeVariety identifies the model of a simple type.
type SimpleTypeVariety string

const (
	// SimpleTypeVarietyAtomicRestriction identifies an atomic restriction.
	SimpleTypeVarietyAtomicRestriction SimpleTypeVariety = "atomic-restriction"
	// SimpleTypeVarietyList identifies a list variety.
	SimpleTypeVarietyList SimpleTypeVariety = "list"
	// SimpleTypeVarietyUnion identifies a union variety.
	SimpleTypeVarietyUnion SimpleTypeVariety = "union"

	// SimpleTypeVarietyAtomic is a concise alias for an atomic restriction.
	SimpleTypeVarietyAtomic = SimpleTypeVarietyAtomicRestriction
	// SimpleTypeVarietyRestriction is a compatibility alias for an atomic
	// restriction.
	SimpleTypeVarietyRestriction = SimpleTypeVarietyAtomicRestriction
)

// SimpleTypeReferenceKind identifies how a simple-type reference is resolved.
type SimpleTypeReferenceKind string

const (
	// SimpleTypeReferenceBuiltin identifies an XSD built-in datatype.
	SimpleTypeReferenceBuiltin SimpleTypeReferenceKind = "builtin"
	// SimpleTypeReferenceNamed identifies a named schema simple type.
	SimpleTypeReferenceNamed SimpleTypeReferenceKind = "named"
	// SimpleTypeReferenceAnonymous identifies an inline simple type.
	SimpleTypeReferenceAnonymous SimpleTypeReferenceKind = "anonymous"
)

// SimpleTypeReference is an immutable resolved simple-type reference. Built-in
// and named references retain their QName, identity facts, and resolved
// variety; anonymous references expose their owned model node through
// AnonymousType.
type SimpleTypeReference struct {
	facts *schemaSimpleTypeReferenceComponent
}

// Kind returns the resolved reference kind.
func (reference SimpleTypeReference) Kind() SimpleTypeReferenceKind {
	if reference.facts == nil {
		return ""
	}
	return reference.facts.kind
}

// Name returns the expanded QName of a built-in or named reference. Anonymous
// references have no QName and return the zero QName.
func (reference SimpleTypeReference) Name() QName {
	if reference.facts == nil {
		return QName{}
	}
	return reference.facts.name
}

// QName returns the expanded QName of a built-in or named reference.
func (reference SimpleTypeReference) QName() QName {
	return reference.Name()
}

// Loc returns the source location of the reference expression.
func (reference SimpleTypeReference) Loc() Loc {
	if reference.facts == nil {
		return Loc{}
	}
	return reference.facts.loc
}

// Variety returns the resolved variety of the referenced simple type.
func (reference SimpleTypeReference) Variety() SimpleTypeVariety {
	if reference.facts == nil {
		return ""
	}
	return reference.facts.variety
}

// VarietyLoc returns the location of the referenced type's model child.
func (reference SimpleTypeReference) VarietyLoc() Loc {
	if reference.facts == nil {
		return Loc{}
	}
	return reference.facts.varietyLoc
}

// IntegerBounds returns copied effective ordered integer bounds for an atomic
// integer reference, including a built-in reference with no component identity.
func (reference SimpleTypeReference) IntegerBounds() (IntegerBoundFacets, bool) {
	if reference.facts == nil || reference.facts.variety != SimpleTypeVarietyAtomicRestriction {
		return IntegerBoundFacets{}, false
	}
	var bounds IntegerBoundFacets
	switch facets := reference.facts.facets.(type) {
	case schemaDigitFacetVariant:
		if facets.value.Kind() != DigitDatatypeInteger {
			return IntegerBoundFacets{}, false
		}
		bounds = facets.integerBounds
	case schemaIntegerFacetVariant:
		bounds = facets.bounds
	default:
		return IntegerBoundFacets{}, false
	}
	return copyIntegerBoundFacets(bounds), true
}

func copyIntegerBoundFacets(bounds IntegerBoundFacets) IntegerBoundFacets {
	return IntegerBoundFacets{
		version: bounds.version,
		lower:   cloneIntegerBoundEndpoint(bounds.lower),
		upper:   cloneIntegerBoundEndpoint(bounds.upper),
	}
}

// ComponentID returns the schema component identity of a named reference.
// Built-ins and anonymous references do not have component identities.
func (reference SimpleTypeReference) ComponentID() (ComponentID, bool) {
	if reference.facts == nil || !reference.facts.hasID {
		return ComponentID{}, false
	}
	return reference.facts.id, true
}

// ID is an alias for ComponentID.
func (reference SimpleTypeReference) ID() (ComponentID, bool) {
	return reference.ComponentID()
}

// AnonymousID returns the model-node identity of an anonymous reference.
func (reference SimpleTypeReference) AnonymousID() (SimpleTypeID, bool) {
	if reference.facts == nil || !reference.facts.hasAnonymousID {
		return SimpleTypeID{}, false
	}
	return reference.facts.anonymousID, true
}

// AnonymousType returns the immutable inline model node referenced by an
// anonymous reference.
func (reference SimpleTypeReference) AnonymousType() (SimpleTypeDefinition, bool) {
	if reference.facts == nil || reference.facts.kind != SimpleTypeReferenceAnonymous || reference.facts.anonymous == nil {
		return SimpleTypeDefinition{}, false
	}
	return SimpleTypeDefinition{facts: reference.facts.anonymous}, true
}

// StringEnumerationFacets returns effective lexical enumeration facts for a
// referenced string-facet type, including NCName. It returns zero when the
// reference has no string-facet facts.
func (reference SimpleTypeReference) StringEnumerationFacets() StringEnumerationFacets {
	if reference.facts == nil {
		return StringEnumerationFacets{}
	}
	facets, ok := reference.facts.facets.(schemaStringFacetVariant)
	if !ok {
		return StringEnumerationFacets{}
	}
	return facets.enumeration
}

// StringWhiteSpaceFacet returns the effective whiteSpace facet of a referenced
// string-facet type, including NCName. It returns false when those facts or
// the whiteSpace value are absent.
func (reference SimpleTypeReference) StringWhiteSpaceFacet() (StringWhiteSpaceFacet, bool) {
	if reference.facts == nil {
		return StringWhiteSpaceFacet{}, false
	}
	facets, ok := reference.facts.facets.(schemaStringFacetVariant)
	if !ok || facets.whiteSpace == nil {
		return StringWhiteSpaceFacet{}, false
	}
	return *cloneStringWhiteSpaceFacet(facets.whiteSpace), true
}

// IsBuiltin reports whether the reference names an XSD built-in datatype.
func (reference SimpleTypeReference) IsBuiltin() bool {
	return reference.Kind() == SimpleTypeReferenceBuiltin
}

// IsNamed reports whether the reference names a schema component.
func (reference SimpleTypeReference) IsNamed() bool {
	return reference.Kind() == SimpleTypeReferenceNamed
}

// IsAnonymous reports whether the reference points to an inline model node.
func (reference SimpleTypeReference) IsAnonymous() bool {
	return reference.Kind() == SimpleTypeReferenceAnonymous
}

// ComplexTypeReferenceKind identifies how a complex-type reference is
// resolved.
type ComplexTypeReferenceKind string

const (
	// ComplexTypeReferenceBuiltin identifies an XSD built-in complex type.
	ComplexTypeReferenceBuiltin ComplexTypeReferenceKind = "builtin"
	// ComplexTypeReferenceNamed identifies a named schema complex type.
	ComplexTypeReferenceNamed ComplexTypeReferenceKind = "named"
)

// ComplexTypeReference is an immutable resolved complex-type reference.
// Built-in references do not have schema component identities.
type ComplexTypeReference struct {
	facts *schemaComplexTypeReferenceComponent
}

// Kind returns the resolved reference kind.
func (reference ComplexTypeReference) Kind() ComplexTypeReferenceKind {
	if reference.facts == nil {
		return ""
	}
	return reference.facts.kind
}

// Name returns the expanded QName of the referenced type.
func (reference ComplexTypeReference) Name() QName {
	if reference.facts == nil {
		return QName{}
	}
	return reference.facts.name
}

// QName returns the expanded QName of the referenced type.
func (reference ComplexTypeReference) QName() QName {
	return reference.Name()
}

// Loc returns the source location of the reference expression.
func (reference ComplexTypeReference) Loc() Loc {
	if reference.facts == nil {
		return Loc{}
	}
	return reference.facts.loc
}

// ComponentID returns the schema component identity of a named reference.
// Built-in references do not have component identities.
func (reference ComplexTypeReference) ComponentID() (ComponentID, bool) {
	if reference.facts == nil || !reference.facts.hasID {
		return ComponentID{}, false
	}
	return reference.facts.id, true
}

// ID is an alias for ComponentID.
func (reference ComplexTypeReference) ID() (ComponentID, bool) {
	return reference.ComponentID()
}

// IsBuiltin reports whether the reference names an XSD built-in complex type.
func (reference ComplexTypeReference) IsBuiltin() bool {
	return reference.Kind() == ComplexTypeReferenceBuiltin
}

// IsNamed reports whether the reference names a schema component.
func (reference ComplexTypeReference) IsNamed() bool {
	return reference.Kind() == ComplexTypeReferenceNamed
}

// Component is an immutable schema component identity and its fundamental
// source facts. Derived validator and code-generator state is not stored here.
type Component struct {
	id          ComponentID
	kind        ComponentKind
	name        QName
	loc         Loc
	element     *schemaElementComponent
	attribute   *schemaAttributeComponent
	notation    *schemaNotationComponent
	simpleType  *schemaSimpleTypeComponent
	complexType *schemaComplexTypeComponent
	modelGroup  *schemaModelGroupComponent
}

// ID returns the stable identity of the component.
func (component Component) ID() ComponentID {
	return component.id
}

// Kind returns the component kind.
func (component Component) Kind() ComponentKind {
	return component.kind
}

// Name returns the expanded name of the component.
func (component Component) Name() QName {
	return component.name
}

// Loc returns the declaration location of the component.
func (component Component) Loc() Loc {
	return component.loc
}

// Document returns the source identity of the declaring document.
func (component Component) Document() SourceID {
	return component.id.Source()
}

// Element returns the immutable element-declaration view for a supported
// global element, including one without an authored type.
func (component Component) Element() (ElementDeclaration, bool) {
	if component.element == nil {
		return ElementDeclaration{}, false
	}
	return ElementDeclaration{
		component: component,
		facts:     component.element,
	}, true
}

// ElementDeclaration returns the immutable element-declaration view for a
// supported global element, including one without an authored type.
func (component Component) ElementDeclaration() (ElementDeclaration, bool) {
	return component.Element()
}

// Attribute returns the immutable attribute-declaration view for a supported
// global attribute with a resolved simple-type reference.
func (component Component) Attribute() (AttributeDeclaration, bool) {
	if component.attribute == nil {
		return AttributeDeclaration{}, false
	}
	return AttributeDeclaration{
		component: component,
		facts:     component.attribute,
	}, true
}

// AttributeDeclaration returns the immutable attribute-declaration view for a
// supported global attribute with a resolved simple-type reference.
func (component Component) AttributeDeclaration() (AttributeDeclaration, bool) {
	return component.Attribute()
}

// AttributeDeclaration is the immutable type-specific view of a supported
// global attribute declaration with a resolved simple-type reference and an
// optional value constraint.
type AttributeDeclaration struct {
	component Component
	facts     *schemaAttributeComponent
}

// Component returns the generic component represented by the view.
func (declaration AttributeDeclaration) Component() Component {
	return declaration.component
}

// ID returns the stable identity of the attribute declaration.
func (declaration AttributeDeclaration) ID() ComponentID {
	return declaration.component.ID()
}

// Name returns the expanded name of the attribute declaration.
func (declaration AttributeDeclaration) Name() QName {
	return declaration.component.Name()
}

// Loc returns the declaration location of the attribute declaration.
func (declaration AttributeDeclaration) Loc() Loc {
	return declaration.component.Loc()
}

// DeclaredType returns the expanded QName written in the attribute's type
// attribute.
func (declaration AttributeDeclaration) DeclaredType() QName {
	if declaration.facts == nil || !declaration.facts.hasTypeReference {
		return QName{}
	}
	return declaration.facts.typeReference.name
}

// IsInheritable reports the effective inheritable fact of the attribute
// declaration.
func (declaration AttributeDeclaration) IsInheritable() bool {
	if declaration.facts == nil {
		return false
	}
	return declaration.facts.inheritable
}

// TypeReference returns the resolved simple-type reference used by the
// declaration, when it has one.
func (declaration AttributeDeclaration) TypeReference() (SimpleTypeReference, bool) {
	if declaration.facts == nil || !declaration.facts.hasTypeReference {
		return SimpleTypeReference{}, false
	}
	return SimpleTypeReference{facts: &declaration.facts.typeReference}, true
}

// InlineSimpleType returns the anonymous simple type owned by the attribute.
func (declaration AttributeDeclaration) InlineSimpleType() (SimpleTypeDefinition, bool) {
	reference, ok := declaration.TypeReference()
	if !ok {
		return SimpleTypeDefinition{}, false
	}
	return reference.AnonymousType()
}

// TypeID returns the identity of a named declared type. Built-in datatypes do
// not have synthetic component identities and return the zero ID.
func (declaration AttributeDeclaration) TypeID() (ComponentID, bool) {
	if declaration.facts == nil || !declaration.facts.hasTypeReference || !declaration.facts.typeReference.hasID {
		return ComponentID{}, false
	}
	return declaration.facts.typeReference.id, true
}

// ValueConstraint returns the declaration's default or fixed value
// constraint, when present.
func (declaration AttributeDeclaration) ValueConstraint() (AttributeValueConstraint, bool) {
	if declaration.facts == nil || declaration.facts.valueConstraint == nil {
		return AttributeValueConstraint{}, false
	}
	return *cloneAttributeValueConstraint(declaration.facts.valueConstraint), true
}

// ElementDeclaration is the immutable view of a supported global element.
type ElementDeclaration struct {
	component Component
	facts     *schemaElementComponent
}

// Component returns the generic component represented by the view.
func (declaration ElementDeclaration) Component() Component {
	return declaration.component
}

// ID returns the stable identity of the element declaration.
func (declaration ElementDeclaration) ID() ComponentID {
	return declaration.component.ID()
}

// Name returns the expanded name of the element declaration.
func (declaration ElementDeclaration) Name() QName {
	return declaration.component.Name()
}

// Loc returns the declaration location of the element declaration.
func (declaration ElementDeclaration) Loc() Loc {
	return declaration.component.Loc()
}

// IsUntyped reports that the global element has neither a type attribute nor
// an inline type declaration.
func (declaration ElementDeclaration) IsUntyped() bool {
	return declaration.facts != nil && declaration.facts.untyped
}

// DeclaredType returns the expanded QName written in the element's type
// attribute.
func (declaration ElementDeclaration) DeclaredType() QName {
	if declaration.facts == nil {
		return QName{}
	}
	return declaration.facts.declaredType
}

// IsAbstract reports the effective abstract fact of the element declaration.
func (declaration ElementDeclaration) IsAbstract() bool {
	if declaration.facts == nil {
		return false
	}
	return declaration.facts.abstract
}

// AbstractLoc returns the location of the authored abstract attribute, if any.
func (declaration ElementDeclaration) AbstractLoc() Loc {
	if declaration.facts == nil {
		return Loc{}
	}
	return declaration.facts.abstractLoc
}

// IsNillable reports the effective nillable fact of the element declaration.
func (declaration ElementDeclaration) IsNillable() bool {
	if declaration.facts == nil {
		return false
	}
	return declaration.facts.nillable
}

// NillableLoc returns the location of the authored nillable attribute, if any.
func (declaration ElementDeclaration) NillableLoc() Loc {
	if declaration.facts == nil {
		return Loc{}
	}
	return declaration.facts.nillableLoc
}

// DisallowedSubstitutions returns the effective substitution methods disallowed
// for this element in specification order. The returned slice is independent
// of the schema.
func (declaration ElementDeclaration) DisallowedSubstitutions() []string {
	if declaration.facts == nil {
		return nil
	}
	return declaration.facts.disallowedSubstitutions.set.values()
}

// DisallowedSubstitutionsLoc returns the source location of the explicit block
// or blockDefault attribute that supplied the effective fact.
func (declaration ElementDeclaration) DisallowedSubstitutionsLoc() Loc {
	if declaration.facts == nil {
		return Loc{}
	}
	return declaration.facts.disallowedSubstitutions.loc
}

// TypeID returns the identity of a named declared type. Built-in datatypes do
// not have synthetic component identities and return the zero ID.
func (declaration ElementDeclaration) TypeID() (ComponentID, bool) {
	if declaration.facts == nil || !declaration.facts.hasTypeID {
		return ComponentID{}, false
	}
	return declaration.facts.typeID, true
}

// SubstitutionGroupAffiliations returns direct substitution-group head IDs in
// lexical affiliation order. The returned slice is independent of the schema.
func (declaration ElementDeclaration) SubstitutionGroupAffiliations() []ComponentID {
	if declaration.facts == nil || len(declaration.facts.substitutionGroup) == 0 {
		return nil
	}
	ids := make([]ComponentID, len(declaration.facts.substitutionGroup))
	for index, affiliation := range declaration.facts.substitutionGroup {
		ids[index] = affiliation.targetID
	}
	return ids
}

// SubstitutionGroupAffiliationLocations returns direct affiliation attribute
// locations in lexical affiliation order. The returned slice is independent
// of the schema.
func (declaration ElementDeclaration) SubstitutionGroupAffiliationLocations() []Loc {
	if declaration.facts == nil || len(declaration.facts.substitutionGroup) == 0 {
		return nil
	}
	locations := make([]Loc, len(declaration.facts.substitutionGroup))
	for index, affiliation := range declaration.facts.substitutionGroup {
		locations[index] = affiliation.loc
	}
	return locations
}

// TypeReference returns the resolved simple-type reference used by the
// declaration, when it has one.
func (declaration ElementDeclaration) TypeReference() (SimpleTypeReference, bool) {
	if declaration.facts == nil || !declaration.facts.hasTypeReference {
		return SimpleTypeReference{}, false
	}
	return SimpleTypeReference{facts: &declaration.facts.typeReference}, true
}

// InlineSimpleType returns the anonymous simple type declared inside the
// element, when it has one.
func (declaration ElementDeclaration) InlineSimpleType() (SimpleTypeDefinition, bool) {
	reference, ok := declaration.TypeReference()
	if !ok {
		return SimpleTypeDefinition{}, false
	}
	return reference.AnonymousType()
}

// InlineComplexType returns the anonymous complex type declared by the element.
func (declaration ElementDeclaration) InlineComplexType() (ComplexTypeDefinition, bool) {
	if declaration.facts == nil || declaration.facts.inlineComplexType == nil {
		return ComplexTypeDefinition{}, false
	}
	facts := declaration.facts.inlineComplexType
	return ComplexTypeDefinition{facts: facts}, true
}

// Notation returns the immutable notation-declaration view for a global
// notation declaration.
func (component Component) Notation() (NotationDeclaration, bool) {
	if component.notation == nil {
		return NotationDeclaration{}, false
	}
	return NotationDeclaration{
		component: component,
		facts:     component.notation,
	}, true
}

// NotationDeclaration returns the immutable notation-declaration view for a
// global notation declaration.
func (component Component) NotationDeclaration() (NotationDeclaration, bool) {
	return component.Notation()
}

// NotationDeclaration is the immutable type-specific view of a global
// notation declaration.
type NotationDeclaration struct {
	component Component
	facts     *schemaNotationComponent
}

// Component returns the generic component represented by the view.
func (declaration NotationDeclaration) Component() Component {
	return declaration.component
}

// ID returns the stable identity of the notation declaration.
func (declaration NotationDeclaration) ID() ComponentID {
	return declaration.component.ID()
}

// Name returns the expanded QName of the notation declaration.
func (declaration NotationDeclaration) Name() QName {
	return declaration.component.Name()
}

// Loc returns the declaration location of the notation declaration.
func (declaration NotationDeclaration) Loc() Loc {
	return declaration.component.Loc()
}

// Public returns the collapsed public identifier value, or empty when absent.
// Use PublicLoc to distinguish an absent value from a written empty value.
func (declaration NotationDeclaration) Public() string {
	if declaration.facts == nil {
		return ""
	}
	return declaration.facts.public
}

// PublicLoc returns the source location of the public identifier, or a zero
// location when the attribute was absent.
func (declaration NotationDeclaration) PublicLoc() Loc {
	if declaration.facts == nil {
		return Loc{}
	}
	return declaration.facts.publicLoc
}

// System returns the collapsed optional system identifier and whether it was
// present in the source declaration.
func (declaration NotationDeclaration) System() (string, bool) {
	if declaration.facts == nil || declaration.facts.systemLoc.IsZero() {
		return "", false
	}
	return declaration.facts.system, true
}

// SystemLoc returns the source location of the optional system identifier and
// whether it was present in the source declaration.
func (declaration NotationDeclaration) SystemLoc() (Loc, bool) {
	if declaration.facts == nil || declaration.facts.systemLoc.IsZero() {
		return Loc{}, false
	}
	return declaration.facts.systemLoc, true
}

// SimpleType returns the immutable simple-type view for a supported simple
// type definition.
func (component Component) SimpleType() (SimpleTypeDefinition, bool) {
	if component.simpleType == nil {
		return SimpleTypeDefinition{}, false
	}
	return SimpleTypeDefinition{
		component: component,
		facts:     component.simpleType,
	}, true
}

// SimpleTypeDefinition returns the immutable simple-type view for a supported
// simple type definition.
func (component Component) SimpleTypeDefinition() (SimpleTypeDefinition, bool) {
	return component.SimpleType()
}

// SimpleTypeDefinition is the immutable type-specific view of a supported
// simple type model node.
type SimpleTypeDefinition struct {
	component Component
	facts     *schemaSimpleTypeComponent
}

// Component returns the generic component represented by the view.
func (definition SimpleTypeDefinition) Component() Component {
	return definition.component
}

// ID returns the stable identity of the simple type definition.
func (definition SimpleTypeDefinition) ID() ComponentID {
	return definition.component.ID()
}

// NodeID returns the stable identity of the simple-type model node.
func (definition SimpleTypeDefinition) NodeID() (SimpleTypeID, bool) {
	if definition.facts == nil || !definition.facts.hasNodeID {
		return SimpleTypeID{}, false
	}
	return definition.facts.nodeID, true
}

// Name returns the expanded name of the simple type definition.
func (definition SimpleTypeDefinition) Name() QName {
	if definition.facts != nil && definition.facts.anonymous {
		return QName{}
	}
	return definition.component.Name()
}

// Loc returns the declaration location of the simple type definition.
func (definition SimpleTypeDefinition) Loc() Loc {
	if definition.facts != nil && definition.facts.anonymous {
		return definition.facts.loc
	}
	return definition.component.Loc()
}

// IsAnonymous reports whether this definition is an inline simple type.
func (definition SimpleTypeDefinition) IsAnonymous() bool {
	return definition.facts != nil && definition.facts.anonymous
}

// Variety returns the one resolved simple-type variety.
func (definition SimpleTypeDefinition) Variety() SimpleTypeVariety {
	if definition.facts == nil {
		return ""
	}
	return definition.facts.variety
}

// VarietyLoc returns the source location of the restriction, list, or union
// model child.
func (definition SimpleTypeDefinition) VarietyLoc() Loc {
	if definition.facts == nil {
		return Loc{}
	}
	return definition.facts.varietyLoc
}

// Final returns the effective non-empty final derivation controls in
// specification order. The returned slice is independent of the schema.
func (definition SimpleTypeDefinition) Final() []string {
	if definition.facts == nil {
		return nil
	}
	return definition.facts.final.set.values()
}

// FinalLoc returns the location of the effective final declaration or
// document default.
func (definition SimpleTypeDefinition) FinalLoc() Loc {
	if definition.facts == nil {
		return Loc{}
	}
	return definition.facts.final.loc
}

// Base returns the expanded name written in the restriction's base attribute.
// It returns the zero QName when the restriction derives from an inline type.
func (definition SimpleTypeDefinition) Base() QName {
	if definition.facts == nil {
		return QName{}
	}
	return definition.facts.base
}

// BaseLoc returns the location of the restriction's base expression.
func (definition SimpleTypeDefinition) BaseLoc() Loc {
	if definition.facts == nil {
		return Loc{}
	}
	return definition.facts.baseLoc
}

// BaseID returns the identity of a named base type, when the base is not a
// built-in datatype descriptor.
func (definition SimpleTypeDefinition) BaseID() (ComponentID, bool) {
	if definition.facts == nil || !definition.facts.hasBaseID {
		return ComponentID{}, false
	}
	return definition.facts.baseID, true
}

// BaseReference returns the resolved restriction base reference.
func (definition SimpleTypeDefinition) BaseReference() (SimpleTypeReference, bool) {
	if definition.facts == nil || !definition.facts.hasBaseReference {
		return SimpleTypeReference{}, false
	}
	return SimpleTypeReference{facts: &definition.facts.baseReference}, true
}

// ItemType returns the resolved list item type.
func (definition SimpleTypeDefinition) ItemType() (SimpleTypeReference, bool) {
	if definition.facts == nil || !definition.facts.hasItemType {
		return SimpleTypeReference{}, false
	}
	return SimpleTypeReference{facts: &definition.facts.itemType}, true
}

// ListItemType is an alias for ItemType.
func (definition SimpleTypeDefinition) ListItemType() (SimpleTypeReference, bool) {
	return definition.ItemType()
}

// MemberTypes returns union members in schema lexical order. The returned
// slice is independent of the completed schema.
func (definition SimpleTypeDefinition) MemberTypes() []SimpleTypeReference {
	if definition.facts == nil || len(definition.facts.memberTypes) == 0 {
		return nil
	}
	members := make([]SimpleTypeReference, len(definition.facts.memberTypes))
	for index := range definition.facts.memberTypes {
		members[index] = SimpleTypeReference{facts: &definition.facts.memberTypes[index]}
	}
	return members
}

// UnionMemberTypes is an alias for MemberTypes.
func (definition SimpleTypeDefinition) UnionMemberTypes() []SimpleTypeReference {
	return definition.MemberTypes()
}

// IsBoolean reports whether the simple type is derived from the XSD boolean
// datatype.
func (definition SimpleTypeDefinition) IsBoolean() bool {
	if definition.facts == nil {
		return false
	}
	_, ok := definition.facts.facets.(schemaBooleanFacetVariant)
	return ok
}

// IsString reports whether the simple type is modeled as string,
// normalizedString, token, or NMTOKEN. NCName returns false even though its
// string enumeration and whiteSpace facts can be queried separately.
func (definition SimpleTypeDefinition) IsString() bool {
	if definition.facts == nil {
		return false
	}
	return definition.facts.atomicKind == schemaSimpleTypeAtomicString ||
		definition.facts.atomicKind == schemaSimpleTypeAtomicNormalizedString ||
		definition.facts.atomicKind == schemaSimpleTypeAtomicToken ||
		definition.facts.atomicKind == schemaSimpleTypeAtomicNMTOKEN
}

// DigitFacets returns the effective totalDigits and fractionDigits facets.
func (definition SimpleTypeDefinition) DigitFacets() DigitFacets {
	if definition.facts == nil {
		return DigitFacets{}
	}
	switch facets := definition.facts.facets.(type) {
	case schemaDigitFacetVariant:
		return facets.value
	case schemaIntegerFacetVariant:
		return facets.digits
	case schemaDecimalFacetVariant:
		return facets.digits
	default:
		return DigitFacets{}
	}
}

// IntegerEnumerationFacets returns the effective integer enumeration facets.
// It returns the zero value for a decimal or precisionDecimal simple type.
func (definition SimpleTypeDefinition) IntegerEnumerationFacets() IntegerEnumerationFacets {
	if definition.facts == nil {
		return IntegerEnumerationFacets{}
	}
	facets, ok := definition.facts.facets.(schemaIntegerFacetVariant)
	if !ok {
		return IntegerEnumerationFacets{}
	}
	return facets.enumeration
}

// DecimalEnumerationFacets returns the effective decimal enumeration facets.
// It returns the zero value for an integer or precisionDecimal simple type.
func (definition SimpleTypeDefinition) DecimalEnumerationFacets() DecimalEnumerationFacets {
	if definition.facts == nil {
		return DecimalEnumerationFacets{}
	}
	facets, ok := definition.facts.facets.(schemaDecimalFacetVariant)
	if !ok {
		return DecimalEnumerationFacets{}
	}
	return facets.enumeration
}

// StringEnumerationFacets returns effective lexical enumeration facts for a
// string-facet type, including NCName. It returns zero when the type has no
// string-facet facts.
func (definition SimpleTypeDefinition) StringEnumerationFacets() StringEnumerationFacets {
	if definition.facts == nil {
		return StringEnumerationFacets{}
	}
	facets, ok := definition.facts.facets.(schemaStringFacetVariant)
	if !ok {
		return StringEnumerationFacets{}
	}
	return facets.enumeration
}

// StringWhiteSpaceFacet returns the effective whiteSpace facet of a string-facet
// type, including NCName. It returns false when those facts or the whiteSpace
// value are absent.
func (definition SimpleTypeDefinition) StringWhiteSpaceFacet() (StringWhiteSpaceFacet, bool) {
	if definition.facts == nil {
		return StringWhiteSpaceFacet{}, false
	}
	facets, ok := definition.facts.facets.(schemaStringFacetVariant)
	if !ok || facets.whiteSpace == nil {
		return StringWhiteSpaceFacet{}, false
	}
	return *cloneStringWhiteSpaceFacet(facets.whiteSpace), true
}

// IntegerBounds returns copied effective ordered integer bounds and their
// presence for an integer restriction.
func (definition SimpleTypeDefinition) IntegerBounds() (IntegerBoundFacets, bool) {
	if definition.facts == nil {
		return IntegerBoundFacets{}, false
	}
	switch facets := definition.facts.facets.(type) {
	case schemaDigitFacetVariant:
		if facets.value.Kind() != DigitDatatypeInteger {
			return IntegerBoundFacets{}, false
		}
		return copyIntegerBoundFacets(facets.integerBounds), true
	case schemaIntegerFacetVariant:
		return copyIntegerBoundFacets(facets.bounds), true
	default:
		return IntegerBoundFacets{}, false
	}
}

// DecimalBounds returns the effective ordered decimal bounds and their
// presence for a decimal restriction.
func (definition SimpleTypeDefinition) DecimalBounds() (DecimalBoundFacets, bool) {
	if definition.facts == nil {
		return DecimalBoundFacets{}, false
	}
	switch facets := definition.facts.facets.(type) {
	case schemaDigitFacetVariant:
		if facets.value.Kind() != DigitDatatypeDecimal {
			return DecimalBoundFacets{}, false
		}
		return facets.decimalBounds, true
	case schemaDecimalFacetVariant:
		return facets.bounds, true
	default:
		return DecimalBoundFacets{}, false
	}
}

// PrecisionDecimalFacets returns the effective precisionDecimal facets. It
// returns the zero value for an integer or decimal simple type.
func (definition SimpleTypeDefinition) PrecisionDecimalFacets() PrecisionDecimalFacets {
	if definition.facts == nil {
		return PrecisionDecimalFacets{}
	}
	facets, ok := definition.facts.facets.(schemaPrecisionDecimalFacetVariant)
	if !ok {
		return PrecisionDecimalFacets{}
	}
	return facets.value
}

// HasPrecisionDecimalFacets reports whether the simple type is backed by the
// optional precisionDecimal datatype.
func (definition SimpleTypeDefinition) HasPrecisionDecimalFacets() bool {
	if definition.facts == nil {
		return false
	}
	_, ok := definition.facts.facets.(schemaPrecisionDecimalFacetVariant)
	return ok
}

// ComplexType returns the immutable complex-type view for a supported named
// complex type definition.
func (component Component) ComplexType() (ComplexTypeDefinition, bool) {
	if component.complexType == nil {
		return ComplexTypeDefinition{}, false
	}
	return ComplexTypeDefinition{
		component: component,
		facts:     component.complexType,
	}, true
}

// ComplexTypeDefinition returns the immutable complex-type view for a
// supported named complex type definition.
func (component Component) ComplexTypeDefinition() (ComplexTypeDefinition, bool) {
	return component.ComplexType()
}

// ModelGroup returns the immutable model-group definition view for a
// supported global named model group.
func (component Component) ModelGroup() (ModelGroupDefinition, bool) {
	if component.modelGroup == nil {
		return ModelGroupDefinition{}, false
	}
	return ModelGroupDefinition{
		component: component,
		facts:     component.modelGroup,
	}, true
}

// ModelGroupDefinition returns the immutable model-group definition view for
// a supported global named model group.
func (component Component) ModelGroupDefinition() (ModelGroupDefinition, bool) {
	return component.ModelGroup()
}

// ModelGroupDefinition is the immutable type-specific view of a supported
// global named model group.
type ModelGroupDefinition struct {
	component Component
	facts     *schemaModelGroupComponent
}

// Component returns the generic component represented by the view.
func (definition ModelGroupDefinition) Component() Component {
	return definition.component
}

// ID returns the stable identity of the model-group definition.
func (definition ModelGroupDefinition) ID() ComponentID {
	return definition.component.ID()
}

// Name returns the expanded name of the model-group definition.
func (definition ModelGroupDefinition) Name() QName {
	return definition.component.Name()
}

// Loc returns the declaration location of the model-group definition.
func (definition ModelGroupDefinition) Loc() Loc {
	return definition.component.Loc()
}

// Particle returns the immutable direct all, choice, or sequence particle of the
// model group. It is nil when the group's particle has exact 0/0 occurrences.
func (definition ModelGroupDefinition) Particle() Particle {
	if definition.facts == nil {
		return nil
	}
	return definition.facts.particle
}

// ComplexTypeDerivation identifies the supported complex-type derivation
// method.
type ComplexTypeDerivation string

const (
	// ComplexTypeDerivationRestriction identifies restriction derivation.
	ComplexTypeDerivationRestriction ComplexTypeDerivation = "restriction"
	// ComplexTypeDerivationExtension identifies extension derivation.
	ComplexTypeDerivationExtension ComplexTypeDerivation = "extension"
)

// ComplexTypeDefinition is the immutable view of a supported complex type.
type ComplexTypeDefinition struct {
	component Component
	facts     *schemaComplexTypeComponent
}

// Component returns the global component, or zero for an anonymous type.
func (definition ComplexTypeDefinition) Component() Component {
	return definition.component
}

// ID returns the global component identity, or zero for an anonymous type.
func (definition ComplexTypeDefinition) ID() ComponentID {
	return definition.component.ID()
}

// NodeID returns the stable model-node identity of the complex type.
func (definition ComplexTypeDefinition) NodeID() (ComplexTypeID, bool) {
	if definition.facts == nil || !definition.facts.hasNodeID {
		return ComplexTypeID{}, false
	}
	return definition.facts.nodeID, true
}

// Name returns the expanded name of the complex type definition.
func (definition ComplexTypeDefinition) Name() QName {
	return definition.component.Name()
}

// Loc returns the declaration location of the complex type definition.
func (definition ComplexTypeDefinition) Loc() Loc {
	if definition.facts != nil && definition.facts.anonymous {
		return definition.facts.loc
	}
	return definition.component.Loc()
}

// IsAbstract reports the effective abstract fact of the complex-type
// definition.
func (definition ComplexTypeDefinition) IsAbstract() bool {
	if definition.facts == nil {
		return false
	}
	return definition.facts.abstract
}

// Final returns the effective non-empty final derivation controls in
// specification order. The returned slice is independent of the schema.
func (definition ComplexTypeDefinition) Final() []string {
	if definition.facts == nil {
		return nil
	}
	return definition.facts.final.set.values()
}

// FinalLoc returns the location of the effective final declaration or document
// default.
func (definition ComplexTypeDefinition) FinalLoc() Loc {
	if definition.facts == nil {
		return Loc{}
	}
	return definition.facts.final.loc
}

// AnyAttribute returns the immutable attribute wildcard fact when the
// complex type has a supported wildcard.
func (definition ComplexTypeDefinition) AnyAttribute() (AnyAttribute, bool) {
	attribute := definition.anyAttributeFacts()
	if attribute == nil {
		return AnyAttribute{}, false
	}
	return AnyAttribute{facts: attribute}, true
}

// Particle returns the immutable particle authored on this complex type.
// For an extension, inherited base content is reached through BaseReference;
// this view does not synthesize an effective sequence with a source location.
func (definition ComplexTypeDefinition) Particle() Particle {
	if definition.facts == nil {
		return nil
	}
	switch body := definition.facts.body.(type) {
	case *schemaComplexTypeDirectBodyComponent:
		if body == nil {
			return nil
		}
		return body.particle
	case *schemaComplexTypeExtensionBodyComponent:
		if body == nil {
			return nil
		}
		return body.particle
	case *schemaComplexTypeGroupedExtensionBodyComponent:
		if body == nil {
			return nil
		}
		if direct, ok := body.content.(*schemaComplexTypeDirectBodyComponent); ok {
			return direct.particle
		}
		return nil
	default:
		return nil
	}
}

// AttributeUseKind identifies the effective use of a direct attribute use.
type AttributeUseKind string

const (
	// AttributeUseOptional identifies an optional use, including the default.
	AttributeUseOptional AttributeUseKind = "optional"
	// AttributeUseRequired identifies a required use.
	AttributeUseRequired AttributeUseKind = "required"
	// AttributeUseProhibited identifies a prohibited source declaration. It is
	// not materialized in the completed effective-use slice.
	AttributeUseProhibited AttributeUseKind = "prohibited"
)

// AttributeUse is a sealed immutable direct attribute-use fact. The concrete
// values are LocalAttributeUse and AttributeReferenceUse.
type AttributeUse interface {
	Loc() Loc
	Name() QName
	Use() AttributeUseKind
	attributeUse()
}

// LocalAttributeUse is a scoped local attribute declaration and its effective
// use. It does not have a schema component identity.
type LocalAttributeUse struct {
	facts *schemaLocalAttributeUse
}

func (LocalAttributeUse) attributeUse() {}

// Loc returns the location of the local attribute declaration.
func (use LocalAttributeUse) Loc() Loc {
	if use.facts == nil {
		return Loc{}
	}
	return use.facts.loc
}

// Name returns the expanded local attribute name.
func (use LocalAttributeUse) Name() QName {
	if use.facts == nil {
		return QName{}
	}
	return use.facts.name
}

// NameLoc returns the location of the local name attribute.
func (use LocalAttributeUse) NameLoc() Loc {
	if use.facts == nil {
		return Loc{}
	}
	return use.facts.nameLoc
}

// FormLoc returns the location of an explicit local form attribute, or zero
// when the schema default supplies the form.
func (use LocalAttributeUse) FormLoc() Loc {
	if use.facts == nil {
		return Loc{}
	}
	return use.facts.formLoc
}

// Use returns the effective local attribute use.
func (use LocalAttributeUse) Use() AttributeUseKind {
	if use.facts == nil {
		return ""
	}
	return use.facts.use
}

// UseLoc returns the location of the explicit use attribute, or zero when the
// optional default was used.
func (use LocalAttributeUse) UseLoc() Loc {
	if use.facts == nil {
		return Loc{}
	}
	return use.facts.useLoc
}

// DeclaredType returns the expanded QName written in the local type
// attribute. Inline anonymous types have the zero QName.
func (use LocalAttributeUse) DeclaredType() QName {
	if use.facts == nil {
		return QName{}
	}
	return use.facts.declaredType
}

// TypeLoc returns the location of the local type attribute or inline type.
func (use LocalAttributeUse) TypeLoc() Loc {
	if use.facts == nil {
		return Loc{}
	}
	return use.facts.typeLoc
}

// TypeID returns the identity of a named local declared type. Built-in and
// anonymous types do not have component identities.
func (use LocalAttributeUse) TypeID() (ComponentID, bool) {
	if use.facts == nil || !use.facts.hasTypeID {
		return ComponentID{}, false
	}
	return use.facts.typeID, true
}

// TypeReference returns the resolved built-in, named, or anonymous type
// reference used by the local declaration.
func (use LocalAttributeUse) TypeReference() (SimpleTypeReference, bool) {
	if use.facts == nil || !use.facts.hasTypeReference {
		return SimpleTypeReference{}, false
	}
	return SimpleTypeReference{facts: &use.facts.typeReference}, true
}

// AttributeReferenceUse is a direct use of an existing global attribute
// declaration. It retains only reference identity and use facts.
type AttributeReferenceUse struct {
	facts *schemaAttributeReferenceUse
}

func (AttributeReferenceUse) attributeUse() {}

// Loc returns the location of the local attribute reference.
func (use AttributeReferenceUse) Loc() Loc {
	if use.facts == nil {
		return Loc{}
	}
	return use.facts.loc
}

// Name returns the expanded QName in the ref attribute.
func (use AttributeReferenceUse) Name() QName {
	if use.facts == nil {
		return QName{}
	}
	return use.facts.name
}

// Ref returns the expanded QName in the ref attribute.
func (use AttributeReferenceUse) Ref() QName {
	return use.Name()
}

// RefLoc returns the location of the ref attribute.
func (use AttributeReferenceUse) RefLoc() Loc {
	if use.facts == nil {
		return Loc{}
	}
	return use.facts.refLoc
}

// Use returns the effective referenced attribute use.
func (use AttributeReferenceUse) Use() AttributeUseKind {
	if use.facts == nil {
		return ""
	}
	return use.facts.use
}

// UseLoc returns the location of the explicit use attribute, or zero when the
// optional default was used.
func (use AttributeReferenceUse) UseLoc() Loc {
	if use.facts == nil {
		return Loc{}
	}
	return use.facts.useLoc
}

// TargetID returns the identity of the referenced global attribute
// declaration.
func (use AttributeReferenceUse) TargetID() ComponentID {
	if use.facts == nil {
		return ComponentID{}
	}
	return use.facts.targetID
}

// SimpleContentExtension contains immutable scalar-base facts for a supported
// simpleContent extension. Direct attribute uses are exposed by
// ComplexTypeDefinition.AttributeUses().
type SimpleContentExtension struct {
	facts *schemaSimpleContentExtension
}

// Base returns the expanded QName written in the extension's base attribute.
func (extension SimpleContentExtension) Base() QName {
	if extension.facts == nil {
		return QName{}
	}
	return extension.facts.base
}

// BaseLoc returns the location of the extension's base attribute.
func (extension SimpleContentExtension) BaseLoc() Loc {
	if extension.facts == nil {
		return Loc{}
	}
	return extension.facts.baseLoc
}

// TypeReference returns the resolved scalar type used by the extension.
func (extension SimpleContentExtension) TypeReference() (SimpleTypeReference, bool) {
	if extension.facts == nil || !extension.facts.hasTypeReference {
		return SimpleTypeReference{}, false
	}
	return SimpleTypeReference{facts: &extension.facts.typeReference}, true
}

// TypeID returns the identity of a named scalar base type. Built-in bases do
// not have component identities.
func (extension SimpleContentExtension) TypeID() (ComponentID, bool) {
	if extension.facts == nil || !extension.facts.hasTypeID {
		return ComponentID{}, false
	}
	return extension.facts.typeID, true
}

// AttributeUses returns this complex type's authored attribute uses in lexical
// declaration order. Follow BaseReference for inherited uses; prohibited
// source declarations are omitted. The returned slice is independent.
func (definition ComplexTypeDefinition) AttributeUses() []AttributeUse {
	if definition.facts == nil {
		return nil
	}
	switch body := definition.facts.body.(type) {
	case *schemaComplexTypeDirectBodyComponent:
		if body == nil {
			return nil
		}
		return append([]AttributeUse(nil), body.attributeUses...)
	case *schemaComplexTypeEmptyBodyComponent:
		return nil
	case *schemaComplexTypeAttributeOnlyBodyComponent:
		if body == nil {
			return nil
		}
		return append([]AttributeUse(nil), body.attributeUses...)
	case *schemaComplexTypeSimpleContentBodyComponent:
		if body == nil {
			return nil
		}
		return append([]AttributeUse(nil), body.attributeUses...)
	case *schemaComplexTypeExtensionBodyComponent:
		if body == nil {
			return nil
		}
		return append([]AttributeUse(nil), body.attributeUses...)
	case *schemaComplexTypeGroupedExtensionBodyComponent:
		if body == nil {
			return nil
		}
		switch content := body.content.(type) {
		case *schemaComplexTypeDirectBodyComponent:
			return append([]AttributeUse(nil), content.attributeUses...)
		case *schemaComplexTypeAttributeOnlyBodyComponent:
			return append([]AttributeUse(nil), content.attributeUses...)
		}
		return nil
	case *schemaComplexTypeRestrictionBodyComponent:
		return nil
	default:
		return nil
	}
}

// SimpleContentExtension returns the supported simpleContent extension, when
// the complex type uses one.
func (definition ComplexTypeDefinition) SimpleContentExtension() (SimpleContentExtension, bool) {
	if definition.facts == nil || definition.facts.body == nil {
		return SimpleContentExtension{}, false
	}
	body, ok := definition.facts.body.(*schemaComplexTypeSimpleContentBodyComponent)
	if !ok || body == nil {
		return SimpleContentExtension{}, false
	}
	return SimpleContentExtension{facts: &body.extension}, true
}

// Base returns the expanded QName written in the derivation's base attribute.
// It returns the zero QName for a direct-content type.
func (definition ComplexTypeDefinition) Base() QName {
	reference, ok := definition.baseReferenceFacts()
	if !ok {
		return QName{}
	}
	return reference.name
}

// BaseLoc returns the location of the derivation's base expression.
func (definition ComplexTypeDefinition) BaseLoc() Loc {
	reference, ok := definition.baseReferenceFacts()
	if !ok {
		return Loc{}
	}
	return reference.loc
}

// BaseReference returns the resolved derivation base reference.
func (definition ComplexTypeDefinition) BaseReference() (ComplexTypeReference, bool) {
	reference, ok := definition.baseReferenceFacts()
	if !ok {
		return ComplexTypeReference{}, false
	}
	return ComplexTypeReference{facts: reference}, true
}

// Derivation returns the complex-type derivation method.
func (definition ComplexTypeDefinition) Derivation() ComplexTypeDerivation {
	if definition.restrictionBody() == nil {
		if definition.extensionBody() == nil {
			return ""
		}
		return ComplexTypeDerivationExtension
	}
	return ComplexTypeDerivationRestriction
}

// DerivationLoc returns the location of the derivation element.
func (definition ComplexTypeDefinition) DerivationLoc() Loc {
	body := definition.restrictionBody()
	if body != nil {
		return body.restrictionLoc
	}
	extension := definition.extensionBody()
	if extension == nil {
		return Loc{}
	}
	return extension.extensionLoc
}

func (definition ComplexTypeDefinition) anyAttributeFacts() *schemaAnyAttributeComponent {
	if definition.facts == nil || definition.facts.body == nil {
		return nil
	}
	switch body := definition.facts.body.(type) {
	case *schemaComplexTypeDirectBodyComponent:
		if body == nil {
			return nil
		}
		return body.anyAttribute
	case *schemaComplexTypeEmptyBodyComponent:
		if body == nil {
			return nil
		}
		return body.anyAttribute
	case *schemaComplexTypeAttributeOnlyBodyComponent:
		if body == nil {
			return nil
		}
		return body.anyAttribute
	case *schemaComplexTypeRestrictionBodyComponent:
		if body == nil {
			return nil
		}
		return body.anyAttribute
	case *schemaComplexTypeExtensionBodyComponent:
		if body == nil {
			return nil
		}
		return body.anyAttribute
	case *schemaComplexTypeGroupedExtensionBodyComponent:
		if body == nil {
			return nil
		}
		return body.anyAttribute
	default:
		return nil
	}
}

func (definition ComplexTypeDefinition) restrictionBody() *schemaComplexTypeRestrictionBodyComponent {
	if definition.facts == nil || definition.facts.body == nil {
		return nil
	}
	body, ok := definition.facts.body.(*schemaComplexTypeRestrictionBodyComponent)
	if !ok || body == nil {
		return nil
	}
	return body
}

func (definition ComplexTypeDefinition) extensionBody() *schemaComplexTypeExtensionBodyComponent {
	if definition.facts == nil || definition.facts.body == nil {
		return nil
	}
	body, ok := definition.facts.body.(*schemaComplexTypeExtensionBodyComponent)
	if ok && body != nil {
		return body
	}
	grouped, ok := definition.facts.body.(*schemaComplexTypeGroupedExtensionBodyComponent)
	if !ok || grouped == nil {
		return nil
	}
	var particle Particle
	if direct, ok := grouped.content.(*schemaComplexTypeDirectBodyComponent); ok {
		particle = direct.particle
	}
	return &schemaComplexTypeExtensionBodyComponent{
		complexContentLoc: grouped.complexContentLoc,
		extensionLoc:      grouped.extensionLoc,
		base:              grouped.base,
		particle:          particle,
		anyAttribute:      grouped.anyAttribute,
	}
}

func (definition ComplexTypeDefinition) baseReferenceFacts() (*schemaComplexTypeReferenceComponent, bool) {
	if body := definition.restrictionBody(); body != nil {
		return &body.base, true
	}
	if body := definition.extensionBody(); body != nil {
		return &body.base, true
	}
	return nil, false
}

// ProhibitedSubstitutions returns the effective derivation methods prohibited
// for this complex type in specification order. The returned slice is
// independent of the schema.
func (definition ComplexTypeDefinition) ProhibitedSubstitutions() []string {
	if definition.facts == nil {
		return nil
	}
	return definition.facts.prohibitedSubstitutions.set.values()
}

// ProhibitedSubstitutionsLoc returns the source location of the explicit block
// or blockDefault attribute that supplied the effective fact.
func (definition ComplexTypeDefinition) ProhibitedSubstitutionsLoc() Loc {
	if definition.facts == nil {
		return Loc{}
	}
	return definition.facts.prohibitedSubstitutions.loc
}

// AnyAttribute is an immutable direct attribute wildcard fact.
type AnyAttribute struct {
	facts *schemaAnyAttributeComponent
}

// Loc returns the location of the anyAttribute element.
func (attribute AnyAttribute) Loc() Loc {
	if attribute.facts == nil {
		return Loc{}
	}
	return attribute.facts.loc
}

// Namespace returns the normalized namespace or notNamespace lexical form.
func (attribute AnyAttribute) Namespace() string {
	if attribute.facts == nil {
		return ""
	}
	return attribute.facts.namespaceConstraint.lexical
}

// NamespaceConstraint returns the immutable effective namespace constraint.
func (attribute AnyAttribute) NamespaceConstraint() WildcardNamespaceConstraint {
	if attribute.facts == nil {
		return WildcardNamespaceConstraint{}
	}
	return WildcardNamespaceConstraint{
		variety:    attribute.facts.namespaceConstraint.variety,
		namespaces: append([]string(nil), attribute.facts.namespaceConstraint.namespaces...),
		lexical:    attribute.facts.namespaceConstraint.lexical,
		loc:        attribute.facts.namespaceConstraint.loc,
	}
}

// QNameConstraint returns the immutable XSD 1.1 notQName exclusion fact.
func (attribute AnyAttribute) QNameConstraint() WildcardQNameConstraint {
	if attribute.facts == nil {
		return WildcardQNameConstraint{}
	}
	return clonePublicWildcardQNameConstraint(attribute.facts.qnameConstraint)
}

// NamespaceLoc returns the location of the explicit namespace or notNamespace
// attribute. It is zero when the namespace defaults to ##any.
func (attribute AnyAttribute) NamespaceLoc() Loc {
	if attribute.facts == nil {
		return Loc{}
	}
	return attribute.facts.namespaceConstraint.loc
}

// ProcessContents returns the normalized processContents mode.
func (attribute AnyAttribute) ProcessContents() string {
	if attribute.facts == nil {
		return ""
	}
	return attribute.facts.processContents
}

// ProcessContentsLoc returns the location of the explicit processContents
// attribute. It is zero when processContents defaults to strict.
func (attribute AnyAttribute) ProcessContentsLoc() Loc {
	if attribute.facts == nil {
		return Loc{}
	}
	return attribute.facts.processContentsLoc
}

// ParticleOccurrenceMaximumKind identifies the complete maximum occurrence
// variant exposed by a particle occurrence range.
type ParticleOccurrenceMaximumKind uint8

const (
	// ParticleOccurrenceMaximumFinite identifies an exact finite maximum.
	ParticleOccurrenceMaximumFinite ParticleOccurrenceMaximumKind = iota + 1
	// ParticleOccurrenceMaximumUnbounded identifies an unbounded maximum.
	ParticleOccurrenceMaximumUnbounded
)

// ParticleOccurrenceMaximum is the exact maximum occurrence value. A finite
// value is arbitrary precision; the unbounded variant has no numeric value.
type ParticleOccurrenceMaximum struct {
	value particleOccurrence
}

// Kind reports whether the maximum is finite or unbounded.
func (maximum ParticleOccurrenceMaximum) Kind() ParticleOccurrenceMaximumKind {
	if maximum.value.isUnbounded() {
		return ParticleOccurrenceMaximumUnbounded
	}
	return ParticleOccurrenceMaximumFinite
}

// IsUnbounded reports whether the maximum has the distinct unbounded value.
func (maximum ParticleOccurrenceMaximum) IsUnbounded() bool {
	return maximum.value.isUnbounded()
}

// Finite returns an owned exact maximum when the value is finite.
func (maximum ParticleOccurrenceMaximum) Finite() (StrictInteger, bool) {
	return maximum.value.finiteValue()
}

// String returns the canonical finite value or the unbounded keyword.
func (maximum ParticleOccurrenceMaximum) String() string {
	return maximum.value.String()
}

// ParticleOccurrenceRange is an immutable exact particle occurrence range.
// Its minimum is always finite and its maximum is finite or unbounded.
type ParticleOccurrenceRange struct {
	value particleOccurrenceRange
}

// Minimum returns an owned exact finite minimum occurrence value.
func (occurrences ParticleOccurrenceRange) Minimum() StrictInteger {
	minimum, ok := occurrences.value.minimumOccurrence().finiteValue()
	if !ok {
		return StrictInteger{}
	}
	return minimum
}

// Maximum returns the complete finite or unbounded maximum occurrence value.
func (occurrences ParticleOccurrenceRange) Maximum() ParticleOccurrenceMaximum {
	return ParticleOccurrenceMaximum{
		value: occurrences.value.maximumOccurrence(),
	}
}

// IsDefault reports whether the effective range is the default 1/1 range.
func (occurrences ParticleOccurrenceRange) IsDefault() bool {
	return occurrences.value.isDefault()
}

// String returns the canonical minimum/maximum range.
func (occurrences ParticleOccurrenceRange) String() string {
	return occurrences.value.String()
}

// Particle is a concrete immutable content-model particle.
type Particle interface {
	Loc() Loc
	MinOccurs() uint64
	MaxOccurs() uint64
	Occurrences() ParticleOccurrenceRange
	particle()
}

// ChoiceParticle is a particle whose alternatives are tried in lexical
// declaration order.
type ChoiceParticle struct {
	facts *schemaChoiceParticle
}

func (ChoiceParticle) particle() {}

// Loc returns the location of the choice particle.
func (particle ChoiceParticle) Loc() Loc {
	if particle.facts == nil {
		return Loc{}
	}
	return particle.facts.loc
}

// Occurrences returns the exact immutable occurrence range.
func (particle ChoiceParticle) Occurrences() ParticleOccurrenceRange {
	if particle.facts == nil {
		return ParticleOccurrenceRange{}
	}
	return newPublicParticleOccurrenceRange(particle.facts.occurrences)
}

// MinOccurs returns the default minimum occurrence bound.
//
// Deprecated: use Occurrences().Minimum(). This compatibility accessor is
// defined only for default-only choice particles and returns zero otherwise.
func (particle ChoiceParticle) MinOccurs() uint64 {
	if particle.facts == nil || !particle.facts.occurrences.isDefault() {
		return 0
	}
	return 1
}

// MaxOccurs returns the default maximum occurrence bound.
//
// Deprecated: use Occurrences().Maximum(). This compatibility accessor is
// defined only for default-only choice particles and returns zero otherwise.
func (particle ChoiceParticle) MaxOccurs() uint64 {
	if particle.facts == nil || !particle.facts.occurrences.isDefault() {
		return 0
	}
	return 1
}

// Alternatives returns the choice alternatives in lexical declaration order.
// The returned slice is independent of the completed schema.
func (particle ChoiceParticle) Alternatives() []Particle {
	if particle.facts == nil || len(particle.facts.alternatives) == 0 {
		return nil
	}
	return append([]Particle(nil), particle.facts.alternatives...)
}

// ElementParticle is a local element declaration particle.
type ElementParticle struct {
	facts *schemaElementParticle
}

func (ElementParticle) particle() {}

// Loc returns the location of the local element particle.
func (particle ElementParticle) Loc() Loc {
	if particle.facts == nil {
		return Loc{}
	}
	return particle.facts.loc
}

// Occurrences returns the exact immutable occurrence range.
func (particle ElementParticle) Occurrences() ParticleOccurrenceRange {
	if particle.facts == nil {
		return ParticleOccurrenceRange{}
	}
	return newPublicParticleOccurrenceRange(particle.facts.occurrences)
}

// MinOccurs returns the default minimum occurrence bound.
//
// Deprecated: use Occurrences().Minimum(). This compatibility accessor is
// defined only for default-only element particles and returns zero otherwise.
func (particle ElementParticle) MinOccurs() uint64 {
	if particle.facts == nil || !particle.facts.occurrences.isDefault() {
		return 0
	}
	return 1
}

// MaxOccurs returns the default maximum occurrence bound.
//
// Deprecated: use Occurrences().Maximum(). This compatibility accessor is
// defined only for default-only element particles and returns zero otherwise.
func (particle ElementParticle) MaxOccurs() uint64 {
	if particle.facts == nil || !particle.facts.occurrences.isDefault() {
		return 0
	}
	return 1
}

// Name returns the expanded name of the local element declaration.
func (particle ElementParticle) Name() QName {
	if particle.facts == nil {
		return QName{}
	}
	return particle.facts.name
}

// DeclaredType returns the expanded QName written in the element's type
// attribute.
func (particle ElementParticle) DeclaredType() QName {
	if particle.facts == nil {
		return QName{}
	}
	return particle.facts.declaredType
}

// TypeReference returns the resolved simple-type reference used by the local
// element declaration, when it has one.
func (particle ElementParticle) TypeReference() (SimpleTypeReference, bool) {
	if particle.facts == nil || !particle.facts.hasTypeReference {
		return SimpleTypeReference{}, false
	}
	return SimpleTypeReference{facts: &particle.facts.typeReference}, true
}

// IsNillable reports the effective nillable fact of the local element
// declaration.
func (particle ElementParticle) IsNillable() bool {
	if particle.facts == nil {
		return false
	}
	return particle.facts.nillable
}

// DisallowedSubstitutions returns the effective substitution methods disallowed
// for this local element in specification order. The returned slice is
// independent of the schema.
func (particle ElementParticle) DisallowedSubstitutions() []string {
	if particle.facts == nil {
		return nil
	}
	return particle.facts.disallowedSubstitutions.set.values()
}

// DisallowedSubstitutionsLoc returns the source location of the explicit block
// or blockDefault attribute that supplied the effective fact.
func (particle ElementParticle) DisallowedSubstitutionsLoc() Loc {
	if particle.facts == nil {
		return Loc{}
	}
	return particle.facts.disallowedSubstitutions.loc
}

// TypeID returns the identity of the named declared type. Built-in datatypes
// do not have synthetic component identities and return the zero ID.
func (particle ElementParticle) TypeID() (ComponentID, bool) {
	if particle.facts == nil || !particle.facts.hasTypeID {
		return ComponentID{}, false
	}
	return particle.facts.typeID, true
}

// ElementReferenceParticle is a local element reference particle. It retains
// the expanded QName and source location of ref, plus the identity of the
// referenced global element. It does not copy declaration facts from that
// global element.
type ElementReferenceParticle struct {
	facts *schemaElementReferenceParticle
}

func (ElementReferenceParticle) particle() {}

// Loc returns the location of the local element reference particle.
func (particle ElementReferenceParticle) Loc() Loc {
	if particle.facts == nil {
		return Loc{}
	}
	return particle.facts.loc
}

// Occurrences returns the exact immutable occurrence range.
func (particle ElementReferenceParticle) Occurrences() ParticleOccurrenceRange {
	if particle.facts == nil {
		return ParticleOccurrenceRange{}
	}
	return newPublicParticleOccurrenceRange(particle.facts.occurrences)
}

// MinOccurs returns the default minimum occurrence bound.
//
// Deprecated: use Occurrences().Minimum(). This compatibility accessor is
// defined only for default-only reference particles and returns zero
// otherwise.
func (particle ElementReferenceParticle) MinOccurs() uint64 {
	if particle.facts == nil || !particle.facts.occurrences.isDefault() {
		return 0
	}
	return 1
}

// MaxOccurs returns the default maximum occurrence bound.
//
// Deprecated: use Occurrences().Maximum(). This compatibility accessor is
// defined only for default-only reference particles and returns zero
// otherwise.
func (particle ElementReferenceParticle) MaxOccurs() uint64 {
	if particle.facts == nil || !particle.facts.occurrences.isDefault() {
		return 0
	}
	return 1
}

// Name returns the expanded QName in the ref attribute.
func (particle ElementReferenceParticle) Name() QName {
	if particle.facts == nil {
		return QName{}
	}
	return particle.facts.name
}

// Ref returns the expanded QName in the ref attribute.
func (particle ElementReferenceParticle) Ref() QName {
	return particle.Name()
}

// RefLoc returns the location of the ref attribute.
func (particle ElementReferenceParticle) RefLoc() Loc {
	if particle.facts == nil {
		return Loc{}
	}
	return particle.facts.refLoc
}

// TargetID returns the identity of the referenced global element declaration.
func (particle ElementReferenceParticle) TargetID() ComponentID {
	if particle.facts == nil {
		return ComponentID{}
	}
	return particle.facts.targetID
}

// ModelGroupReferenceParticle is a model-group reference particle. It
// retains the expanded QName and source location of ref, plus the identity of
// the referenced global model-group definition. It does not copy members from
// that definition.
type ModelGroupReferenceParticle struct {
	facts *schemaModelGroupReferenceParticle
}

func (ModelGroupReferenceParticle) particle() {}

// Loc returns the location of the model-group reference particle.
func (particle ModelGroupReferenceParticle) Loc() Loc {
	if particle.facts == nil {
		return Loc{}
	}
	return particle.facts.loc
}

// Occurrences returns the exact immutable occurrence range.
func (particle ModelGroupReferenceParticle) Occurrences() ParticleOccurrenceRange {
	if particle.facts == nil {
		return ParticleOccurrenceRange{}
	}
	return newPublicParticleOccurrenceRange(particle.facts.occurrences)
}

// MinOccurs returns the default minimum occurrence bound.
//
// Deprecated: use Occurrences().Minimum(). This compatibility accessor is
// defined only for default-only model-group reference particles and returns
// zero otherwise.
func (particle ModelGroupReferenceParticle) MinOccurs() uint64 {
	if particle.facts == nil || !particle.facts.occurrences.isDefault() {
		return 0
	}
	return 1
}

// MaxOccurs returns the default maximum occurrence bound.
//
// Deprecated: use Occurrences().Maximum(). This compatibility accessor is
// defined only for default-only model-group reference particles and returns
// zero otherwise.
func (particle ModelGroupReferenceParticle) MaxOccurs() uint64 {
	if particle.facts == nil || !particle.facts.occurrences.isDefault() {
		return 0
	}
	return 1
}

// Name returns the expanded QName in the ref attribute.
func (particle ModelGroupReferenceParticle) Name() QName {
	if particle.facts == nil {
		return QName{}
	}
	return particle.facts.name
}

// Ref returns the expanded QName in the ref attribute.
func (particle ModelGroupReferenceParticle) Ref() QName {
	return particle.Name()
}

// RefLoc returns the location of the ref attribute.
func (particle ModelGroupReferenceParticle) RefLoc() Loc {
	if particle.facts == nil {
		return Loc{}
	}
	return particle.facts.refLoc
}

// TargetID returns the identity of the referenced global model-group
// definition.
func (particle ModelGroupReferenceParticle) TargetID() ComponentID {
	if particle.facts == nil {
		return ComponentID{}
	}
	return particle.facts.targetID
}

// WildcardNamespaceConstraintVariety identifies the supported namespace
// constraint varieties.
type WildcardNamespaceConstraintVariety string

const (
	// WildcardNamespaceConstraintAny identifies the any namespace constraint.
	WildcardNamespaceConstraintAny WildcardNamespaceConstraintVariety = "any"
	// WildcardNamespaceConstraintEnumeration identifies a namespace set, possibly empty.
	WildcardNamespaceConstraintEnumeration WildcardNamespaceConstraintVariety = "enumeration"
	// WildcardNamespaceConstraintNot identifies a negative namespace set.
	WildcardNamespaceConstraintNot WildcardNamespaceConstraintVariety = "not"
)

// WildcardNamespaceConstraint is an immutable effective namespace constraint.
// Namespaces contains the included names for enumeration or the excluded names
// for not. A zero-length enumeration allows no namespace; within a nonempty
// enumeration, the empty string names the absent namespace.
type WildcardNamespaceConstraint struct {
	variety    WildcardNamespaceConstraintVariety
	namespaces []string
	lexical    string
	loc        Loc
}

// Variety returns the namespace constraint variety.
func (constraint WildcardNamespaceConstraint) Variety() WildcardNamespaceConstraintVariety {
	return constraint.variety
}

// Namespaces returns sorted, unique effective namespace names. The names are
// exclusions for the not variety. The empty string names the absent namespace;
// an empty slice in an enumeration permits none.
func (constraint WildcardNamespaceConstraint) Namespaces() []string {
	return append([]string(nil), constraint.namespaces...)
}

// LexicalForm returns the normalized namespace or notNamespace attribute value.
func (constraint WildcardNamespaceConstraint) LexicalForm() string { return constraint.lexical }

// Loc returns the namespace or notNamespace attribute location.
func (constraint WildcardNamespaceConstraint) Loc() Loc { return constraint.loc }

// WildcardQNameConstraint is an immutable XSD 1.1 notQName exclusion fact.
// Tokens retain normalized lexical order, including symbolic ##defined and
// ##definedSibling. Names contains only sorted, duplicate-free expanded QName
// exclusions. An absent constraint has Present()==false;
// an explicitly empty qnameList has Present()==true and no tokens or names.
type WildcardQNameConstraint struct {
	present  bool
	tokens   []string
	names    []QName
	lexical  string
	loc      Loc
	bindings []IdentityNamespaceBinding
}

// Present reports whether notQName was present on the wildcard.
func (constraint WildcardQNameConstraint) Present() bool { return constraint.present }

// Tokens returns normalized lexical tokens in source order, including
// duplicates and symbolic ##defined and ##definedSibling.
func (constraint WildcardQNameConstraint) Tokens() []string {
	return append([]string(nil), constraint.tokens...)
}

// Names returns sorted, duplicate-free expanded QName exclusions.
func (constraint WildcardQNameConstraint) Names() []QName {
	return append([]QName(nil), constraint.names...)
}

// LexicalForm returns the normalized notQName attribute value.
func (constraint WildcardQNameConstraint) LexicalForm() string { return constraint.lexical }

// Loc returns the notQName attribute location.
func (constraint WildcardQNameConstraint) Loc() Loc { return constraint.loc }

// NamespaceBindings returns independent in-scope namespace bindings captured
// with the lexical QName values.
func (constraint WildcardQNameConstraint) NamespaceBindings() []IdentityNamespaceBinding {
	return append([]IdentityNamespaceBinding(nil), constraint.bindings...)
}

// WildcardParticle is a direct element wildcard particle. Its supported
// effective facts include ##any, ##other, positive namespace enumerations,
// and strict, lax, or skip negative namespace sets.
type WildcardParticle struct {
	facts *schemaWildcardParticle
}

func (WildcardParticle) particle() {}

// Loc returns the location of the xs:any particle.
func (particle WildcardParticle) Loc() Loc {
	if particle.facts == nil {
		return Loc{}
	}
	return particle.facts.loc
}

// Occurrences returns the exact immutable occurrence range.
func (particle WildcardParticle) Occurrences() ParticleOccurrenceRange {
	if particle.facts == nil {
		return ParticleOccurrenceRange{}
	}
	return newPublicParticleOccurrenceRange(particle.facts.occurrences)
}

// MinOccurs returns the default minimum occurrence bound.
//
// Deprecated: use Occurrences().Minimum(). This compatibility accessor is
// defined only for default-only wildcard particles and returns zero otherwise.
func (particle WildcardParticle) MinOccurs() uint64 {
	if particle.facts == nil || !particle.facts.occurrences.isDefault() {
		return 0
	}
	return 1
}

// MaxOccurs returns the default maximum occurrence bound.
//
// Deprecated: use Occurrences().Maximum(). This compatibility accessor is
// defined only for default-only wildcard particles and returns zero otherwise.
func (particle WildcardParticle) MaxOccurs() uint64 {
	if particle.facts == nil || !particle.facts.occurrences.isDefault() {
		return 0
	}
	return 1
}

// Namespace returns the normalized namespace or notNamespace lexical form.
func (particle WildcardParticle) Namespace() string {
	if particle.facts == nil {
		return ""
	}
	return particle.facts.namespaceConstraint.lexical
}

// NamespaceConstraint returns the immutable effective namespace constraint.
func (particle WildcardParticle) NamespaceConstraint() WildcardNamespaceConstraint {
	if particle.facts == nil {
		return WildcardNamespaceConstraint{}
	}
	return WildcardNamespaceConstraint{
		variety:    particle.facts.namespaceConstraint.variety,
		namespaces: append([]string(nil), particle.facts.namespaceConstraint.namespaces...),
		lexical:    particle.facts.namespaceConstraint.lexical,
		loc:        particle.facts.namespaceConstraint.loc,
	}
}

// NamespaceLoc returns the location of an explicit namespace or notNamespace
// attribute. It is zero when both are omitted.
func (particle WildcardParticle) NamespaceLoc() Loc {
	if particle.facts == nil {
		return Loc{}
	}
	return particle.facts.namespaceConstraint.loc
}

// QNameConstraint returns the immutable XSD 1.1 notQName exclusion fact.
func (particle WildcardParticle) QNameConstraint() WildcardQNameConstraint {
	if particle.facts == nil {
		return WildcardQNameConstraint{}
	}
	return clonePublicWildcardQNameConstraint(particle.facts.qnameConstraint)
}

// ProcessContents returns the effective wildcard processing mode.
func (particle WildcardParticle) ProcessContents() string {
	if particle.facts == nil {
		return ""
	}
	return particle.facts.processContents
}

// ProcessContentsLoc returns the location of an explicit processContents
// attribute. It is zero when the processContents attribute is omitted.
func (particle WildcardParticle) ProcessContentsLoc() Loc {
	if particle.facts == nil {
		return Loc{}
	}
	return particle.facts.processContentsLoc
}

// SequenceParticle is an ordered sequence of particles.
type SequenceParticle struct {
	facts *schemaSequenceParticle
}

// AllParticle is a direct all group with members in lexical declaration order.
type AllParticle struct {
	facts *schemaAllParticle
}

func (AllParticle) particle() {}

// Loc returns the location of the all group.
func (particle AllParticle) Loc() Loc {
	if particle.facts == nil {
		return Loc{}
	}
	return particle.facts.loc
}

// Occurrences returns the exact immutable occurrence range.
func (particle AllParticle) Occurrences() ParticleOccurrenceRange {
	if particle.facts == nil {
		return ParticleOccurrenceRange{}
	}
	return newPublicParticleOccurrenceRange(particle.facts.occurrences)
}

// MinOccurs returns 1 only for the default occurrence range.
//
// Deprecated: use Occurrences().Minimum().
func (particle AllParticle) MinOccurs() uint64 {
	if particle.facts == nil || !particle.facts.occurrences.isDefault() {
		return 0
	}
	return 1
}

// MaxOccurs returns 1 only for the default occurrence range.
//
// Deprecated: use Occurrences().Maximum().
func (particle AllParticle) MaxOccurs() uint64 {
	if particle.facts == nil || !particle.facts.occurrences.isDefault() {
		return 0
	}
	return 1
}

// Members returns an independent slice in lexical declaration order.
func (particle AllParticle) Members() []Particle {
	if particle.facts == nil || len(particle.facts.members) == 0 {
		return nil
	}
	return append([]Particle(nil), particle.facts.members...)
}

func (SequenceParticle) particle() {}

// Loc returns the location of the sequence particle.
func (particle SequenceParticle) Loc() Loc {
	if particle.facts == nil {
		return Loc{}
	}
	return particle.facts.loc
}

// Occurrences returns the exact immutable occurrence range.
func (particle SequenceParticle) Occurrences() ParticleOccurrenceRange {
	if particle.facts == nil {
		return ParticleOccurrenceRange{}
	}
	return newPublicParticleOccurrenceRange(particle.facts.occurrences)
}

// MinOccurs returns the default minimum occurrence bound.
//
// Deprecated: use Occurrences().Minimum(). This compatibility accessor is
// defined only for default-only sequence particles and returns zero otherwise.
func (particle SequenceParticle) MinOccurs() uint64 {
	if particle.facts == nil || !particle.facts.occurrences.isDefault() {
		return 0
	}
	return 1
}

// MaxOccurs returns the default maximum occurrence bound.
//
// Deprecated: use Occurrences().Maximum(). This compatibility accessor is
// defined only for default-only sequence particles and returns zero otherwise.
func (particle SequenceParticle) MaxOccurs() uint64 {
	if particle.facts == nil || !particle.facts.occurrences.isDefault() {
		return 0
	}
	return 1
}

// Elements returns direct local element particles in lexical declaration
// order. The returned slice is independent of the completed schema.
func (particle SequenceParticle) Elements() []ElementParticle {
	if particle.facts == nil || len(particle.facts.particles) == 0 {
		return nil
	}
	elements := make([]ElementParticle, 0, len(particle.facts.particles))
	for _, child := range particle.facts.particles {
		element, ok := elementParticleValue(child)
		if !ok {
			continue
		}
		elements = append(elements, element)
	}
	if len(elements) == 0 {
		return nil
	}
	return elements
}

// Particles returns sequence child particles in lexical declaration order.
// The returned slice is independent of the completed schema and may contain
// local elements, element or model-group references, wildcards, and nested compositors.
func (particle SequenceParticle) Particles() []Particle {
	if particle.facts == nil || len(particle.facts.particles) == 0 {
		return nil
	}
	return append([]Particle(nil), particle.facts.particles...)
}

// SchemaDocument is an immutable document in a Schema's discovery order.
type SchemaDocument struct {
	source          SourceID
	rootLoc         Loc
	targetNamespace string
	storage         *schemaStorage
	start           int
	count           int
}

// Source returns the resolver-provided identity of the document.
func (document SchemaDocument) Source() SourceID {
	return document.source
}

// RootLoc returns the lexical location of the document's root element.
func (document SchemaDocument) RootLoc() Loc {
	return document.rootLoc
}

// TargetNamespace returns the document's target namespace URI.
func (document SchemaDocument) TargetNamespace() string {
	return document.targetNamespace
}

// Components returns the document's components in lexical declaration order.
// The returned slice is independent of the completed schema.
func (document SchemaDocument) Components() []Component {
	if document.storage == nil || document.count == 0 {
		return nil
	}
	return append([]Component(nil), document.storage.components[document.start:document.start+document.count]...)
}

// Schema is an immutable schema component graph. Documents are stored in
// discovery order and components in each document are stored in lexical
// declaration order.
type Schema struct {
	documents []SchemaDocument
	storage   *schemaStorage
	policy    LanguagePolicy
}

type schemaStorage struct {
	components []Component
	byID       map[ComponentID]int
	byName     map[QName][]int
}

// LanguagePolicy returns the graph-wide language policy selected for the
// schema. A zero Schema returns the zero policy.
func (schema Schema) LanguagePolicy() LanguagePolicy {
	return schema.policy
}

// Documents returns the schema documents in discovery order. The returned
// slice and every document's component collection are independent copies.
func (schema Schema) Documents() []SchemaDocument {
	documents := make([]SchemaDocument, 0, len(schema.documents))
	for _, document := range schema.documents {
		documents = append(documents, SchemaDocument{
			source:          document.source,
			rootLoc:         document.rootLoc,
			targetNamespace: document.targetNamespace,
			storage:         document.storage,
			start:           document.start,
			count:           document.count,
		})
	}
	return documents
}

// Components returns all schema components in document-discovery order,
// followed by lexical declaration order within each document. The returned
// slice is independent of the completed schema.
func (schema Schema) Components() []Component {
	if schema.storage == nil {
		return nil
	}
	return append([]Component(nil), schema.storage.components...)
}

// Lookup returns the component with id, if it belongs to the schema.
func (schema Schema) Lookup(id ComponentID) (Component, bool) {
	if schema.storage == nil {
		return Component{}, false
	}
	index, ok := schema.storage.byID[id]
	if !ok {
		return Component{}, false
	}
	return schema.storage.components[index], true
}

// Find returns named components with name in deterministic schema walk order.
// A copy of the result is returned, so changing the slice cannot change the
// completed schema.
func (schema Schema) Find(name QName) []Component {
	if schema.storage == nil {
		return nil
	}
	indices := schema.storage.byName[name]
	return schema.componentsAt(indices)
}

// FindKind returns components with both kind and name in deterministic schema
// walk order.
func (schema Schema) FindKind(kind ComponentKind, name QName) []Component {
	if schema.storage == nil {
		return nil
	}
	indices := schema.storage.byName[name]
	if len(indices) == 0 {
		return nil
	}
	components := make([]Component, 0, len(indices))
	for _, index := range indices {
		component := schema.storage.components[index]
		if component.kind != kind {
			continue
		}
		components = append(components, component)
	}
	return components
}

// Walk visits components in deterministic schema walk order. A nil visitor
// is rejected, and the first visitor error stops the walk and is preserved.
func (schema Schema) Walk(visitor func(Component) error) error {
	if visitor == nil {
		return errors.New("schema walk visitor is nil")
	}
	if schema.storage == nil {
		return nil
	}
	for _, component := range schema.storage.components {
		if err := visitor(component); err != nil {
			return fmt.Errorf("walk schema component %s: %w", component.ID().Source(), err)
		}
	}
	return nil
}

func (schema Schema) componentsAt(indices []int) []Component {
	if len(indices) == 0 {
		return nil
	}
	components := make([]Component, 0, len(indices))
	for _, index := range indices {
		components = append(components, schema.storage.components[index])
	}
	return components
}

type schemaDocumentInput struct {
	source          SourceID
	rootLoc         Loc
	targetNamespace string
	// finalDefault retains the canonical four-token root policy until complex
	// resolution projects its extension/restriction controls.
	finalDefault schemaSimpleTypeFinalPolicy
	// visibleSources is the ordered set of documents whose global
	// declarations may be referenced from this document.
	visibleSources []SourceID
	// declarations contains the named schema-level declarations in lexical
	// order. Local particle components will use a separate scoped model.
	declarations []schemaComponentInput
}

type schemaComponentInput struct {
	kind        ComponentKind
	name        QName
	loc         Loc
	element     *schemaElementInput
	attribute   *schemaAttributeInput
	notation    *schemaNotationInput
	simpleType  *schemaSimpleTypeInput
	complexType *schemaComplexTypeInput
	modelGroup  *schemaModelGroupInput
}

type schemaElementInput struct {
	untyped             bool
	declaredType        QName
	typeLoc             Loc
	inlineSimpleType    *schemaSimpleTypeInput
	inlineComplexType   *schemaComplexTypeInput
	abstract            bool
	abstractLoc         Loc
	nillable            bool
	nillableLoc         Loc
	block               schemaBlockPolicy
	substitutionGroup   []schemaElementSubstitutionGroupInput
	identityConstraints []schemaIdentityConstraintInput
}

type schemaElementSubstitutionGroupInput struct {
	name QName
	loc  Loc
}

type schemaAttributeInput struct {
	declaredType     QName
	typeLoc          Loc
	inlineSimpleType *schemaSimpleTypeInput
	inheritable      bool
	valueConstraint  *schemaAttributeValueConstraintInput
}

type schemaNotationInput struct {
	public    string
	publicLoc Loc
	system    string
	systemLoc Loc
}

type schemaSimpleTypeInput struct {
	loc       Loc
	nodeID    SimpleTypeID
	hasNodeID bool
	final     schemaSimpleTypeFinalPolicy
	model     schemaSimpleTypeModelInput

	// These fields keep the phase-local construction helpers used by existing
	// callers source-compatible. New syntax construction stores the tagged
	// model above; resolution normalizes this legacy restriction shape.
	base    QName
	baseLoc Loc
	facets  []schemaFacetInput
}

type schemaSimpleTypeReferenceInputKind uint8

const (
	schemaSimpleTypeQNameReferenceInput schemaSimpleTypeReferenceInputKind = iota + 1
	schemaSimpleTypeAnonymousReferenceInput
)

type schemaSimpleTypeReferenceInput struct {
	kind      schemaSimpleTypeReferenceInputKind
	name      QName
	loc       Loc
	anonymous *schemaSimpleTypeInput
}

type schemaSimpleTypeModelInput interface {
	schemaSimpleTypeModelInput()
}

type schemaSimpleTypeRestrictionModelInput struct {
	loc    Loc
	base   schemaSimpleTypeReferenceInput
	facets []schemaFacetInput
}

func (*schemaSimpleTypeRestrictionModelInput) schemaSimpleTypeModelInput() {}

type schemaSimpleTypeListModelInput struct {
	loc      Loc
	itemType schemaSimpleTypeReferenceInput
}

func (*schemaSimpleTypeListModelInput) schemaSimpleTypeModelInput() {}

type schemaSimpleTypeUnionModelInput struct {
	loc     Loc
	members []schemaSimpleTypeReferenceInput
}

func (*schemaSimpleTypeUnionModelInput) schemaSimpleTypeModelInput() {}

type schemaFacetKind uint8

const (
	schemaFacetTotalDigits schemaFacetKind = iota + 1
	schemaFacetFractionDigits
	schemaFacetMinScale
	schemaFacetMaxScale
	schemaFacetPattern
	schemaFacetEnumeration
	schemaFacetMinInclusive
	schemaFacetMinExclusive
	schemaFacetMaxInclusive
	schemaFacetMaxExclusive
	schemaFacetWhiteSpace
	schemaFacetLength
	schemaFacetMinLength
	schemaFacetMaxLength
	schemaFacetPrecision
	schemaFacetExplicitTimezone
)

type schemaFacetInput struct {
	lexical  string
	loc      Loc
	valueLoc Loc
	kind     schemaFacetKind
	fixed    bool
}

type schemaSimpleTypeReferenceComponent struct {
	kind           SimpleTypeReferenceKind
	name           QName
	loc            Loc
	id             ComponentID
	hasID          bool
	anonymousID    SimpleTypeID
	hasAnonymousID bool
	anonymous      *schemaSimpleTypeComponent
	variety        SimpleTypeVariety
	varietyLoc     Loc
	atomicKind     schemaSimpleTypeAtomicKind
	facets         schemaSimpleTypeFacetVariant
}

type schemaSimpleTypeComponent struct {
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

type schemaSimpleTypeFacetVariant interface {
	schemaSimpleTypeFacetVariant()
}

type schemaDigitFacetVariant struct {
	value         DigitFacets
	integerBounds IntegerBoundFacets
	decimalBounds DecimalBoundFacets
}

func (schemaDigitFacetVariant) schemaSimpleTypeFacetVariant() {}

type schemaIntegerFacetVariant struct {
	digits      DigitFacets
	enumeration IntegerEnumerationFacets
	bounds      IntegerBoundFacets
}

func (schemaIntegerFacetVariant) schemaSimpleTypeFacetVariant() {}

type schemaDecimalFacetVariant struct {
	digits      DigitFacets
	enumeration DecimalEnumerationFacets
	bounds      DecimalBoundFacets
}

func (schemaDecimalFacetVariant) schemaSimpleTypeFacetVariant() {}

type schemaPrecisionDecimalFacetVariant struct {
	value PrecisionDecimalFacets
}

func (schemaPrecisionDecimalFacetVariant) schemaSimpleTypeFacetVariant() {}

type schemaStringFacetVariant struct {
	enumeration StringEnumerationFacets
	whiteSpace  *StringWhiteSpaceFacet
}

func (schemaStringFacetVariant) schemaSimpleTypeFacetVariant() {}

type schemaBooleanFacetVariant struct{}

func (schemaBooleanFacetVariant) schemaSimpleTypeFacetVariant() {}

// schemaAtomicFacetVariant marks an atomic built-in whose lexical and facet
// semantics are not implemented by the schema model yet.
type schemaAtomicFacetVariant struct{}

func (schemaAtomicFacetVariant) schemaSimpleTypeFacetVariant() {}

type schemaComplexTypeInput struct {
	nodeID                  ComplexTypeID
	hasNodeID               bool
	abstract                bool
	hasExplicitFinal        bool
	final                   schemaComplexTypeFinalPolicy
	body                    schemaComplexTypeBodyInput
	prohibitedSubstitutions schemaBlockPolicy
}

type schemaComplexTypeBodyInput interface {
	schemaComplexTypeBodyInput()
}

// schemaComplexTypeDirectBodyInput is the particle-plus-uses phase variant.
type schemaComplexTypeDirectBodyInput struct {
	particle      schemaComplexTypeParticleInput
	attributeUses []schemaAttributeUseInput
	anyAttribute  *schemaAnyAttributeInput
}

func (*schemaComplexTypeDirectBodyInput) schemaComplexTypeBodyInput() {}

// schemaComplexTypeAttributeOnlyBodyInput represents uses without a particle.
type schemaComplexTypeAttributeOnlyBodyInput struct {
	attributeUses []schemaAttributeUseInput
	anyAttribute  *schemaAnyAttributeInput
}

func (*schemaComplexTypeAttributeOnlyBodyInput) schemaComplexTypeBodyInput() {}

// schemaComplexTypeSimpleContentBodyInput is the bounded simple-content
// extension phase variant.
type schemaComplexTypeSimpleContentBodyInput struct {
	simpleContentLoc Loc
	extensionLoc     Loc
	base             schemaSimpleTypeReferenceInput
	attributeUses    []schemaAttributeUseInput
}

func (*schemaComplexTypeSimpleContentBodyInput) schemaComplexTypeBodyInput() {}

type schemaComplexTypeEmptyBodyInput struct{}

func (*schemaComplexTypeEmptyBodyInput) schemaComplexTypeBodyInput() {}

type schemaComplexTypeRestrictionBodyInput struct {
	complexContentLoc Loc
	restrictionLoc    Loc
	base              schemaComplexTypeReferenceInput
	anyAttribute      *schemaAnyAttributeInput
}

func (*schemaComplexTypeRestrictionBodyInput) schemaComplexTypeBodyInput() {}

type schemaComplexTypeExtensionBodyInput struct {
	complexContentLoc           Loc
	extensionLoc                Loc
	deferredNegativeWildcardLoc Loc
	base                        schemaComplexTypeReferenceInput
	particle                    schemaComplexTypeParticleInput
	attributeUses               []schemaAttributeUseInput
}

func (*schemaComplexTypeExtensionBodyInput) schemaComplexTypeBodyInput() {}

type schemaComplexTypeGroupedExtensionBodyInput struct {
	complexContentLoc           Loc
	extensionLoc                Loc
	deferredNegativeWildcardLoc Loc
	base                        schemaComplexTypeReferenceInput
	group                       *schemaModelGroupReferenceParticleInput
	attributeUses               []schemaAttributeUseInput
}

func (*schemaComplexTypeGroupedExtensionBodyInput) schemaComplexTypeBodyInput() {}

type schemaComplexTypeReferenceInputKind uint8

const schemaComplexTypeQNameReferenceInput schemaComplexTypeReferenceInputKind = 1

type schemaComplexTypeReferenceInput struct {
	kind schemaComplexTypeReferenceInputKind
	name QName
	loc  Loc
}

type schemaAnyAttributeInput struct {
	loc                 Loc
	namespaceConstraint schemaWildcardNamespaceConstraint
	qnameConstraint     schemaWildcardQNameConstraint
	processContents     string
	processContentsLoc  Loc
}

type schemaModelGroupInput struct {
	particle schemaModelGroupParticleInput
}

type schemaModelGroupParticleInput interface {
	schemaModelGroupParticleInput()
}

type schemaComplexTypeParticleInput interface {
	schemaComplexTypeParticleInput()
}

type schemaParticleTermInput interface {
	schemaParticleTermInput()
}

// schemaExcludedGroupReferenceInput retains a syntax-valid direct owner ref
// only until the target-aware exclusion check runs.
type schemaExcludedGroupReferenceInput struct {
	reference *schemaModelGroupReferenceParticleInput
}

func (*schemaExcludedGroupReferenceInput) schemaParticleTermInput() {}

type schemaChoiceParticleInput struct {
	loc          Loc
	occurrences  particleOccurrenceRange
	alternatives []schemaParticleTermInput
}

type schemaAllParticleInput struct {
	loc         Loc
	occurrences particleOccurrenceRange
	members     []schemaParticleTermInput
}

func (*schemaAllParticleInput) schemaComplexTypeParticleInput() {}
func (*schemaAllParticleInput) schemaModelGroupParticleInput()  {}

func (*schemaChoiceParticleInput) schemaComplexTypeParticleInput() {}
func (*schemaChoiceParticleInput) schemaModelGroupParticleInput()  {}
func (*schemaChoiceParticleInput) schemaParticleTermInput()        {}

type schemaSequenceParticleInput struct {
	loc         Loc
	occurrences particleOccurrenceRange
	particles   []schemaParticleTermInput
}

func (*schemaSequenceParticleInput) schemaComplexTypeParticleInput() {}
func (*schemaSequenceParticleInput) schemaModelGroupParticleInput()  {}
func (*schemaSequenceParticleInput) schemaParticleTermInput()        {}

type schemaModelGroupReferenceParticleInput struct {
	loc         Loc
	reference   *schemaModelGroupReferenceInput
	occurrences particleOccurrenceRange
}

func (*schemaModelGroupReferenceParticleInput) schemaComplexTypeParticleInput() {}
func (*schemaModelGroupReferenceParticleInput) schemaParticleTermInput()        {}

type schemaElementParticleInput struct {
	loc         Loc
	name        QName
	reference   *schemaElementReferenceInput
	occurrences particleOccurrenceRange
	nillable    bool
	block       schemaBlockPolicy
	typeInput   *schemaElementInput
}

func (schemaElementParticleInput) schemaParticleTermInput() {}

type schemaWildcardParticleInput struct {
	loc                 Loc
	occurrences         particleOccurrenceRange
	namespaceConstraint schemaWildcardNamespaceConstraint
	qnameConstraint     schemaWildcardQNameConstraint
	processContents     string
	processContentsLoc  Loc
}

type schemaWildcardNamespaceConstraint struct {
	variety        WildcardNamespaceConstraintVariety
	terms          []string
	namespaces     []string
	lexical        string
	loc            Loc
	otherNamespace string // Declaring target namespace for ##other.
}

type schemaWildcardQNameConstraint struct {
	present  bool
	tokens   []string
	names    []QName
	lexical  string
	loc      Loc
	bindings []IdentityNamespaceBinding
}

func (schemaWildcardParticleInput) schemaParticleTermInput() {}

type schemaElementReferenceInput struct {
	name QName
	loc  Loc
}

type schemaModelGroupReferenceInput struct {
	name QName
	loc  Loc
}

type schemaElementComponent struct {
	untyped                 bool
	declaredType            QName
	typeID                  ComponentID
	hasTypeID               bool
	typeReference           schemaSimpleTypeReferenceComponent
	hasTypeReference        bool
	inlineComplexType       *schemaComplexTypeComponent
	abstract                bool
	abstractLoc             Loc
	nillable                bool
	nillableLoc             Loc
	disallowedSubstitutions schemaBlockPolicy
	substitutionGroup       []schemaElementSubstitutionGroup
	identityConstraints     []schemaIdentityConstraintComponent
}

type schemaElementSubstitutionGroup struct {
	targetID ComponentID
	loc      Loc
}

type schemaAttributeComponent struct {
	typeReference    schemaSimpleTypeReferenceComponent
	hasTypeReference bool
	inheritable      bool
	valueConstraint  *AttributeValueConstraint
}

type schemaAttributeUseInput struct {
	loc                         Loc
	name                        QName
	nameLoc                     Loc
	formLoc                     Loc
	reference                   *schemaAttributeReferenceInput
	declaredType                QName
	typeLoc                     Loc
	inlineSimple                *schemaSimpleTypeInput
	use                         AttributeUseKind
	useLoc                      Loc
	deferredFalseInheritableLoc Loc
}

type schemaAttributeReferenceInput struct {
	name QName
	loc  Loc
}

type schemaLocalAttributeUse struct {
	loc              Loc
	name             QName
	nameLoc          Loc
	formLoc          Loc
	declaredType     QName
	typeLoc          Loc
	typeID           ComponentID
	hasTypeID        bool
	typeReference    schemaSimpleTypeReferenceComponent
	hasTypeReference bool
	use              AttributeUseKind
	useLoc           Loc
}

type schemaAttributeReferenceUse struct {
	loc      Loc
	name     QName
	refLoc   Loc
	use      AttributeUseKind
	useLoc   Loc
	targetID ComponentID
}

type schemaSimpleContentExtension struct {
	base             QName
	baseLoc          Loc
	typeID           ComponentID
	hasTypeID        bool
	typeReference    schemaSimpleTypeReferenceComponent
	hasTypeReference bool
}

type schemaNotationComponent struct {
	public    string
	publicLoc Loc
	system    string
	systemLoc Loc
}

type schemaComplexTypeComponent struct {
	loc                     Loc
	nodeID                  ComplexTypeID
	hasNodeID               bool
	anonymous               bool
	abstract                bool
	final                   schemaComplexTypeFinalPolicy
	body                    schemaComplexTypeBodyComponent
	prohibitedSubstitutions schemaBlockPolicy
}

type schemaComplexTypeBodyComponent interface {
	schemaComplexTypeBodyComponent()
}

type schemaComplexTypeDirectBodyComponent struct {
	particle      Particle
	attributeUses []AttributeUse
	anyAttribute  *schemaAnyAttributeComponent
}

func (*schemaComplexTypeDirectBodyComponent) schemaComplexTypeBodyComponent() {}

type schemaComplexTypeEmptyBodyComponent struct {
	anyAttribute *schemaAnyAttributeComponent
}

func (*schemaComplexTypeEmptyBodyComponent) schemaComplexTypeBodyComponent() {}

type schemaComplexTypeAttributeOnlyBodyComponent struct {
	attributeUses []AttributeUse
	anyAttribute  *schemaAnyAttributeComponent
}

func (*schemaComplexTypeAttributeOnlyBodyComponent) schemaComplexTypeBodyComponent() {}

type schemaComplexTypeSimpleContentBodyComponent struct {
	extension     schemaSimpleContentExtension
	attributeUses []AttributeUse
}

func (*schemaComplexTypeSimpleContentBodyComponent) schemaComplexTypeBodyComponent() {}

type schemaComplexTypeRestrictionBodyComponent struct {
	complexContentLoc Loc
	restrictionLoc    Loc
	base              schemaComplexTypeReferenceComponent
	anyAttribute      *schemaAnyAttributeComponent
}

func (*schemaComplexTypeRestrictionBodyComponent) schemaComplexTypeBodyComponent() {}

type schemaComplexTypeExtensionBodyComponent struct {
	complexContentLoc Loc
	extensionLoc      Loc
	base              schemaComplexTypeReferenceComponent
	particle          Particle
	attributeUses     []AttributeUse
	anyAttribute      *schemaAnyAttributeComponent
}

func (*schemaComplexTypeExtensionBodyComponent) schemaComplexTypeBodyComponent() {}

// The content variant is direct when the group is present and attribute-only
// when the validated group has effective range 0/0.
type schemaComplexTypeGroupedExtensionBodyComponent struct {
	complexContentLoc Loc
	extensionLoc      Loc
	base              schemaComplexTypeReferenceComponent
	content           schemaComplexTypeBodyComponent
	anyAttribute      *schemaAnyAttributeComponent
}

func (*schemaComplexTypeGroupedExtensionBodyComponent) schemaComplexTypeBodyComponent() {}

type schemaComplexTypeReferenceComponent struct {
	kind  ComplexTypeReferenceKind
	name  QName
	loc   Loc
	id    ComponentID
	hasID bool
}

type schemaAnyAttributeComponent struct {
	loc                 Loc
	namespaceConstraint schemaWildcardNamespaceConstraint
	qnameConstraint     schemaWildcardQNameConstraint
	processContents     string
	processContentsLoc  Loc
}

type schemaModelGroupComponent struct {
	particle Particle
}

type schemaChoiceParticle struct {
	loc          Loc
	occurrences  particleOccurrenceRange
	alternatives []Particle
}

type schemaAllParticle struct {
	loc         Loc
	occurrences particleOccurrenceRange
	members     []Particle
}

type schemaElementParticle struct {
	loc                     Loc
	occurrences             particleOccurrenceRange
	name                    QName
	declaredType            QName
	typeReference           schemaSimpleTypeReferenceComponent
	hasTypeReference        bool
	nillable                bool
	disallowedSubstitutions schemaBlockPolicy
	typeID                  ComponentID
	hasTypeID               bool
}

type schemaElementReferenceParticle struct {
	loc         Loc
	occurrences particleOccurrenceRange
	name        QName
	refLoc      Loc
	targetID    ComponentID
}

type schemaModelGroupReferenceParticle struct {
	loc         Loc
	occurrences particleOccurrenceRange
	name        QName
	refLoc      Loc
	targetID    ComponentID
}

type schemaWildcardParticle struct {
	loc                 Loc
	occurrences         particleOccurrenceRange
	namespaceConstraint schemaWildcardNamespaceConstraint
	qnameConstraint     schemaWildcardQNameConstraint
	processContents     string
	processContentsLoc  Loc
}

type schemaSequenceParticle struct {
	loc         Loc
	occurrences particleOccurrenceRange
	particles   []Particle
}

type schemaComponentRecord struct {
	id          ComponentID
	kind        ComponentKind
	name        QName
	loc         Loc
	element     *schemaElementInput
	attribute   *schemaAttributeInput
	notation    *schemaNotationInput
	simpleType  *schemaSimpleTypeInput
	complexType *schemaComplexTypeInput
	modelGroup  *schemaModelGroupInput
}

type schemaSymbolSpace uint8

const (
	schemaSymbolSpaceElement schemaSymbolSpace = iota + 1
	schemaSymbolSpaceAttribute
	schemaSymbolSpaceType
	schemaSymbolSpaceModelGroup
	schemaSymbolSpaceAttributeGroup
	schemaSymbolSpaceNotation
)

type schemaSymbolKey struct {
	space schemaSymbolSpace
	name  QName
}

func schemaSymbolSpaceForComponentKind(kind ComponentKind) (schemaSymbolSpace, bool) {
	switch kind {
	case ComponentKindElementDeclaration:
		return schemaSymbolSpaceElement, true
	case ComponentKindAttributeDeclaration:
		return schemaSymbolSpaceAttribute, true
	case ComponentKindSimpleTypeDefinition, ComponentKindComplexTypeDefinition:
		return schemaSymbolSpaceType, true
	case ComponentKindModelGroupDefinition:
		return schemaSymbolSpaceModelGroup, true
	case ComponentKindAttributeGroupDefinition:
		return schemaSymbolSpaceAttributeGroup, true
	case ComponentKindNotationDeclaration:
		return schemaSymbolSpaceNotation, true
	default:
		return 0, false
	}
}

// newSchema completes the ordered component representation after discovery
// and declaration phases have supplied all document identities and facts.
// Input slices are consumed only for construction; the returned schema owns
// its ordered storage.
func newSchema(inputs []schemaDocumentInput) (Schema, error) {
	return newSchemaWithPolicy(inputs, Compatibility)
}

// newSchemaWithPolicy derives the construction version once from the validated
// graph policy and passes it through component resolution.
func newSchemaWithPolicy(inputs []schemaDocumentInput, policy LanguagePolicy) (Schema, error) {
	return newSchemaWithPolicyAndEdges(inputs, nil, policy)
}

func newSchemaWithPolicyAndEdges(inputs []schemaDocumentInput, edges []syntaxDocumentEdge, policy LanguagePolicy) (Schema, error) {
	version, err := xsdVersionForLanguagePolicy(policy)
	if err != nil {
		return Schema{}, invalidLanguagePolicyDiagnostic(policy, err)
	}
	documents, records, byName, visibleSources, err := allocateSchemaRecords(inputs)
	if err != nil {
		return Schema{}, err
	}
	finalDefaults := schemaDocumentFinalDefaults(inputs)
	if prepareErr := prepareSchemaRecordsForResolution(records, version); prepareErr != nil {
		return Schema{}, prepareErr
	}
	identityConstraints, err := resolveSchemaIdentityConstraints(records, visibleSources, version)
	if err != nil {
		return Schema{}, err
	}
	resolution, err := resolveSchemaBuildResults(inputs, edges, records, byName, visibleSources, finalDefaults, version)
	if err != nil {
		return Schema{}, err
	}
	components, byID, err := completeSchemaComponents(
		records,
		resolution.simpleTypes.results,
		resolution.attributes,
		resolution.elements,
		resolution.complexTypes,
		resolution.modelGroups,
		identityConstraints,
	)
	if err != nil {
		return Schema{}, err
	}
	storage := &schemaStorage{
		components: components,
		byID:       byID,
		byName:     byName,
	}
	for index := range documents {
		documents[index].storage = storage
	}

	return Schema{
		documents: documents,
		storage:   storage,
		policy:    policy,
	}, nil
}

func prepareSchemaRecordsForResolution(records []schemaComponentRecord, version XSDVersion) error {
	if err := allocateSchemaSimpleTypeNodeIDs(records); err != nil {
		return err
	}
	if err := allocateSchemaComplexTypeNodeIDs(records); err != nil {
		return err
	}
	return rejectDuplicateSchemaDeclarations(records, version)
}

func allocateSchemaComplexTypeNodeIDs(records []schemaComponentRecord) error {
	nextBySource := make(map[SourceID]uint64)
	for _, record := range records {
		input := record.complexType
		if record.element != nil && record.element.inlineComplexType != nil {
			input = record.element.inlineComplexType
		}
		if input == nil {
			continue
		}
		next := nextBySource[record.id.Source()] + 1
		if next == 0 {
			return newSchemaBridgeInvariant(record.loc, "complex type node ordinal overflows uint64")
		}
		input.nodeID = ComplexTypeID{source: record.id.Source(), ordinal: next}
		input.hasNodeID = true
		nextBySource[record.id.Source()] = next
	}
	return nil
}

type schemaBuildResolution struct {
	simpleTypes  schemaSimpleTypeResolution
	attributes   []schemaAttributeTypeResult
	complexTypes []schemaComplexTypeResult
	modelGroups  []schemaModelGroupResult
	elements     []schemaElementTypeResult
}

func resolveSchemaBuildResults(
	inputs []schemaDocumentInput,
	edges []syntaxDocumentEdge,
	records []schemaComponentRecord,
	byName map[QName][]int,
	visibleSources map[SourceID][]SourceID,
	finalDefaults map[SourceID]schemaSimpleTypeFinalPolicy,
	version XSDVersion,
) (schemaBuildResolution, error) {
	groupedExtensions, err := resolveSchemaGroupedExtensionReferences(records, byName, visibleSources, version)
	if err != nil {
		return schemaBuildResolution{}, err
	}
	simpleTypes, err := resolveSchemaSimpleTypesForBuild(records, byName, visibleSources, version)
	if err != nil {
		return schemaBuildResolution{}, err
	}
	modelGroups, err := resolveSchemaModelGroups(records, byName, visibleSources, simpleTypes, version)
	if err != nil {
		return schemaBuildResolution{}, err
	}
	if excludedErr := preflightSchemaExcludedGroupReferences(records, byName, visibleSources, version); excludedErr != nil {
		return schemaBuildResolution{}, excludedErr
	}
	attributes, err := resolveSchemaAttributeTypes(records, simpleTypes, version)
	if err != nil {
		return schemaBuildResolution{}, err
	}
	complexTypes, err := resolveSchemaComplexTypes(records, byName, visibleSources, simpleTypes, finalDefaults, attributes, groupedExtensions, version)
	if err != nil {
		return schemaBuildResolution{}, err
	}
	elements, err := resolveSchemaElementTypes(records, byName, visibleSources, simpleTypes, complexTypes, version)
	if err != nil {
		return schemaBuildResolution{}, err
	}
	elements, err = resolveSchemaElementSubstitutionGroups(
		records,
		byName,
		visibleSources,
		simpleTypes,
		elements,
		edges,
		schemaSourceNamespaces(inputs),
		version,
	)
	if err != nil {
		return schemaBuildResolution{}, err
	}
	if err := validateSchemaNamedAllMembers(records, byName, visibleSources, elements, version); err != nil {
		return schemaBuildResolution{}, err
	}
	if err := validateSchemaNamedAllPlacements(records, byName, visibleSources, version, true); err != nil {
		return schemaBuildResolution{}, err
	}
	if err := selectSchemaExcludedGroupReference(records, byName, visibleSources, complexTypes, version); err != nil {
		return schemaBuildResolution{}, err
	}
	if err := validateSchemaNamedAllPlacements(records, byName, visibleSources, version, false); err != nil {
		return schemaBuildResolution{}, err
	}
	if err := validateSchemaModelGroupLocalOverlaps(records, modelGroups, version); err != nil {
		return schemaBuildResolution{}, err
	}
	if err := validateSchemaModelGroupReferenceChoices(records, modelGroups, elements, version); err != nil {
		return schemaBuildResolution{}, err
	}
	return schemaBuildResolution{
		simpleTypes:  simpleTypes,
		attributes:   attributes,
		complexTypes: complexTypes,
		modelGroups:  modelGroups,
		elements:     elements,
	}, nil
}

func schemaSourceNamespaces(inputs []schemaDocumentInput) map[SourceID]string {
	sourceNamespaces := make(map[SourceID]string, len(inputs))
	for _, input := range inputs {
		sourceNamespaces[input.source] = input.targetNamespace
	}
	return sourceNamespaces
}

func rejectDuplicateSchemaDeclarations(records []schemaComponentRecord, version XSDVersion) error {
	earliest := make(map[schemaSymbolKey]int)
	for index, record := range records {
		space, ok := schemaSymbolSpaceForComponentKind(record.kind)
		if !ok {
			continue
		}
		key := schemaSymbolKey{space: space, name: record.name}
		first, ok := earliest[key]
		if ok {
			return newSchemaDuplicateDiagnostic(record, records[first], space, version)
		}
		earliest[key] = index
	}
	return nil
}

func allocateSchemaRecords(inputs []schemaDocumentInput) ([]SchemaDocument, []schemaComponentRecord, map[QName][]int, map[SourceID][]SourceID, error) {
	documents := make([]SchemaDocument, 0, len(inputs))
	records := make([]schemaComponentRecord, 0)
	byName := make(map[QName][]int)
	seenSources := make(map[SourceID]struct{}, len(inputs))
	sources := make([]SourceID, 0, len(inputs))

	for _, input := range inputs {
		if err := validateSchemaDocumentInput(input, seenSources); err != nil {
			return nil, nil, nil, nil, err
		}
		seenSources[input.source] = struct{}{}
		sources = append(sources, input.source)

		documentStart := len(records)
		for declarationIndex, declaration := range input.declarations {
			record, err := newSchemaComponentRecord(input.source, declarationIndex, declaration)
			if err != nil {
				return nil, nil, nil, nil, err
			}
			byName[record.name] = append(byName[record.name], len(records))
			records = append(records, record)
		}

		documents = append(documents, SchemaDocument{
			source:          input.source,
			rootLoc:         input.rootLoc,
			targetNamespace: input.targetNamespace,
			start:           documentStart,
			count:           len(records) - documentStart,
		})
	}
	visibleSources := make(map[SourceID][]SourceID, len(inputs))
	for _, input := range inputs {
		if input.visibleSources == nil {
			visibleSources[input.source] = append([]SourceID(nil), sources...)
			continue
		}
		visibleSources[input.source] = append([]SourceID(nil), input.visibleSources...)
		if !sourceIDInList(visibleSources[input.source], input.source) {
			return nil, nil, nil, nil, newSchemaBridgeInvariant(
				input.rootLoc,
				fmt.Sprintf("schema document %q visibility does not include itself", input.source),
			)
		}
	}
	return documents, records, byName, visibleSources, nil
}

func schemaDocumentFinalDefaults(inputs []schemaDocumentInput) map[SourceID]schemaSimpleTypeFinalPolicy {
	defaults := make(map[SourceID]schemaSimpleTypeFinalPolicy, len(inputs))
	for _, input := range inputs {
		defaults[input.source] = input.finalDefault
	}
	return defaults
}

func validateSchemaDocumentInput(input schemaDocumentInput, seenSources map[SourceID]struct{}) error {
	if input.source == "" {
		return newDiagnostic(
			FailureInternal,
			diagnosticSchemaEmptySourceCode,
			Loc{},
			"schema document has an empty source identity",
			nil,
		)
	}
	if _, exists := seenSources[input.source]; exists {
		return newDiagnostic(
			FailureInternal,
			diagnosticSchemaRepeatedSourceCode,
			Loc{},
			fmt.Sprintf("schema document source %q is repeated", input.source),
			nil,
		)
	}
	if input.rootLoc.IsZero() {
		return newSchemaBridgeInvariant(Loc{}, "schema document has no root location")
	}
	if input.rootLoc.Line() <= 0 || input.rootLoc.Column() <= 0 {
		return newSchemaBridgeInvariant(input.rootLoc, "schema document root location has non-positive coordinates")
	}
	if input.rootLoc.Source() != input.source {
		return newSchemaBridgeInvariant(
			input.rootLoc,
			fmt.Sprintf("schema document root location source %q does not match source %q", input.rootLoc.Source(), input.source),
		)
	}
	return nil
}

func newSchemaComponentRecord(source SourceID, declarationIndex int, declaration schemaComponentInput) (schemaComponentRecord, error) {
	if declaration.kind == "" {
		return schemaComponentRecord{}, newDiagnostic(
			FailureInternal,
			diagnosticSchemaEmptyKindCode,
			declaration.loc,
			"schema component has an empty kind",
			nil,
		)
	}
	if declaration.name.IsZero() {
		return schemaComponentRecord{}, newDiagnostic(
			FailureInternal,
			diagnosticSchemaEmptyNameCode,
			declaration.loc,
			"schema component has an empty name",
			nil,
		)
	}
	ordinal, err := schemaComponentOrdinal(declarationIndex, declaration.loc)
	if err != nil {
		return schemaComponentRecord{}, err
	}
	return schemaComponentRecord{
		id: ComponentID{
			source:  source,
			ordinal: ordinal,
		},
		kind:        declaration.kind,
		name:        declaration.name,
		loc:         declaration.loc,
		element:     cloneSchemaElementInput(declaration.element),
		attribute:   cloneSchemaAttributeInput(declaration.attribute),
		notation:    cloneSchemaNotationInput(declaration.notation),
		simpleType:  cloneSchemaSimpleTypeInput(declaration.simpleType),
		complexType: cloneSchemaComplexTypeInput(declaration.complexType),
		modelGroup:  cloneSchemaModelGroupInput(declaration.modelGroup),
	}, nil
}

func schemaComponentOrdinal(declarationIndex int, loc Loc) (uint64, error) {
	if declarationIndex < 0 {
		return 0, newSchemaBridgeInvariant(loc, "schema component ordinal index is negative")
	}
	ordinal, err := strconv.ParseUint(strconv.Itoa(declarationIndex), 10, 64)
	if err != nil {
		return 0, newSchemaBridgeInvariant(loc, "schema component ordinal index overflows uint64")
	}
	if ordinal == ^uint64(0) {
		return 0, newSchemaBridgeInvariant(loc, "schema component ordinal overflows uint64")
	}
	return ordinal + 1, nil
}

func completeSchemaComponents(
	records []schemaComponentRecord,
	simpleTypes []schemaSimpleTypeResult,
	attributes []schemaAttributeTypeResult,
	elements []schemaElementTypeResult,
	complexTypes []schemaComplexTypeResult,
	modelGroups []schemaModelGroupResult,
	identityConstraints [][]schemaIdentityConstraintComponent,
) ([]Component, map[ComponentID]int, error) {
	if len(identityConstraints) != len(records) {
		return nil, nil, newSchemaBridgeInvariant(Loc{}, "identity constraint results have the wrong length")
	}
	components := make([]Component, 0, len(records))
	byID := make(map[ComponentID]int, len(records))
	for index, record := range records {
		component, err := completeSchemaComponent(record, simpleTypes[index], attributes[index], elements[index], complexTypes[index], modelGroups[index], identityConstraints[index])
		if err != nil {
			return nil, nil, err
		}
		byID[record.id] = len(components)
		components = append(components, component)
	}
	return components, byID, nil
}

//nolint:gocognit,funlen // Keep completed component publication and type-shape invariants together.
func completeSchemaComponent(
	record schemaComponentRecord,
	simpleType schemaSimpleTypeResult,
	attribute schemaAttributeTypeResult,
	element schemaElementTypeResult,
	complexType schemaComplexTypeResult,
	modelGroup schemaModelGroupResult,
	identityConstraints []schemaIdentityConstraintComponent,
) (Component, error) {
	component := Component{
		id:   record.id,
		kind: record.kind,
		name: record.name,
		loc:  record.loc,
	}
	if element.present {
		if element.untyped && (!element.declaredType.IsZero() || element.hasTypeID || element.hasTypeReference || record.element == nil || record.element.inlineSimpleType != nil || record.element.inlineComplexType != nil) {
			return Component{}, newSchemaBridgeInvariant(record.loc, "untyped element result contains authored type facts")
		}
		if !element.untyped && element.declaredType.IsZero() && !element.hasTypeReference && (record.element == nil || record.element.inlineComplexType == nil) {
			return Component{}, newSchemaBridgeInvariant(record.loc, "typed element result has no type facts")
		}
		inlineComplexType, err := completeSchemaInlineComplexType(record.element, complexType)
		if err != nil {
			return Component{}, err
		}
		component.element = &schemaElementComponent{
			untyped:                 element.untyped,
			declaredType:            element.declaredType,
			typeID:                  element.typeID,
			hasTypeID:               element.hasTypeID,
			typeReference:           element.typeReference,
			hasTypeReference:        element.hasTypeReference,
			inlineComplexType:       inlineComplexType,
			abstract:                element.abstract,
			abstractLoc:             element.abstractLoc,
			nillable:                element.nillable,
			nillableLoc:             element.nillableLoc,
			disallowedSubstitutions: element.block,
			substitutionGroup:       cloneSchemaElementSubstitutionGroups(element.substitutionGroup),
			identityConstraints:     cloneSchemaIdentityConstraintComponents(identityConstraints),
		}
	}
	if attribute.present {
		component.attribute = &schemaAttributeComponent{
			typeReference:    attribute.typeReference,
			hasTypeReference: attribute.hasTypeReference,
			inheritable:      attribute.inheritable,
			valueConstraint:  cloneAttributeValueConstraint(attribute.valueConstraint),
		}
	}
	if record.notation != nil {
		component.notation = &schemaNotationComponent{
			public:    record.notation.public,
			publicLoc: record.notation.publicLoc,
			system:    record.notation.system,
			systemLoc: record.notation.systemLoc,
		}
	}
	if simpleType.present {
		component.simpleType = &schemaSimpleTypeComponent{
			loc:              simpleType.loc,
			nodeID:           simpleType.nodeID,
			hasNodeID:        simpleType.hasNodeID,
			anonymous:        simpleType.anonymous,
			variety:          simpleType.variety,
			varietyLoc:       simpleType.varietyLoc,
			atomicKind:       simpleType.atomicKind,
			base:             simpleType.base,
			baseLoc:          simpleType.baseLoc,
			baseID:           simpleType.baseID,
			hasBaseID:        simpleType.hasBaseID,
			baseReference:    simpleType.baseReference,
			hasBaseReference: simpleType.hasBaseReference,
			itemType:         simpleType.itemType,
			hasItemType:      simpleType.hasItemType,
			memberTypes:      cloneSchemaSimpleTypeReferenceComponents(simpleType.memberTypes),
			facets:           simpleType.facets,
			final:            simpleType.final,
		}
	}
	if complexType.present && record.complexType != nil {
		body, err := completeSchemaComplexTypeBody(complexType.body, record.loc)
		if err != nil {
			return Component{}, err
		}
		component.complexType = &schemaComplexTypeComponent{
			loc:                     record.loc,
			nodeID:                  record.complexType.nodeID,
			hasNodeID:               record.complexType.hasNodeID,
			abstract:                complexType.abstract,
			final:                   complexType.final,
			body:                    body,
			prohibitedSubstitutions: complexType.prohibitedSubstitutions,
		}
	}
	if modelGroup.present {
		component.modelGroup = &schemaModelGroupComponent{particle: modelGroup.particle}
	}
	return component, nil
}

func completeSchemaInlineComplexType(input *schemaElementInput, result schemaComplexTypeResult) (*schemaComplexTypeComponent, error) {
	if input == nil || input.inlineComplexType == nil {
		return nil, nil
	}
	if !result.present || !input.inlineComplexType.hasNodeID {
		return nil, newSchemaBridgeInvariant(input.typeLoc, "inline complex type has no resolved model identity")
	}
	body, err := completeSchemaComplexTypeBody(result.body, input.typeLoc)
	if err != nil {
		return nil, err
	}
	return &schemaComplexTypeComponent{
		loc:                     input.typeLoc,
		nodeID:                  input.inlineComplexType.nodeID,
		hasNodeID:               true,
		anonymous:               true,
		abstract:                result.abstract,
		final:                   result.final,
		body:                    body,
		prohibitedSubstitutions: result.prohibitedSubstitutions,
	}, nil
}

//nolint:gocognit // Keep phase-specific complex-type body completion together.
func completeSchemaComplexTypeBody(result schemaComplexTypeBodyResult, loc Loc) (schemaComplexTypeBodyComponent, error) {
	if result == nil {
		return nil, newSchemaBridgeInvariant(loc, "completed complex type has no body")
	}
	switch body := result.(type) {
	case *schemaComplexTypeExcludedGroupBodyResult:
		return nil, newSchemaBridgeInvariant(loc, "excluded group reference reached complex type completion")
	case *schemaComplexTypeDirectBodyResult:
		if body == nil || body.particle == nil {
			return nil, newSchemaBridgeInvariant(loc, "direct complex type body has no particle")
		}
		return &schemaComplexTypeDirectBodyComponent{
			particle:      body.particle,
			attributeUses: cloneSchemaAttributeUses(body.attributeUses),
			anyAttribute:  completeSchemaAnyAttribute(body.anyAttribute),
		}, nil
	case *schemaComplexTypeEmptyBodyResult:
		if body == nil {
			return nil, newSchemaBridgeInvariant(loc, "empty complex type body is nil")
		}
		return &schemaComplexTypeEmptyBodyComponent{
			anyAttribute: completeSchemaAnyAttribute(body.anyAttribute),
		}, nil
	case *schemaComplexTypeAttributeOnlyBodyResult:
		if body == nil {
			return nil, newSchemaBridgeInvariant(loc, "attribute-only complex type body is nil")
		}
		return &schemaComplexTypeAttributeOnlyBodyComponent{
			attributeUses: cloneSchemaAttributeUses(body.attributeUses),
			anyAttribute:  completeSchemaAnyAttribute(body.anyAttribute),
		}, nil
	case *schemaComplexTypeSimpleContentBodyResult:
		if body == nil || !body.extension.hasTypeReference || body.extension.base.IsZero() || body.extension.baseLoc.IsZero() {
			return nil, newSchemaBridgeInvariant(loc, "simple-content complex type body has incomplete extension")
		}
		return &schemaComplexTypeSimpleContentBodyComponent{
			extension:     body.extension,
			attributeUses: cloneSchemaAttributeUses(body.attributeUses),
		}, nil
	case *schemaComplexTypeRestrictionBodyResult:
		if body == nil || body.base.kind == "" || body.base.name.IsZero() || body.base.loc.IsZero() {
			return nil, newSchemaBridgeInvariant(loc, "restriction complex type body has incomplete base reference")
		}
		return &schemaComplexTypeRestrictionBodyComponent{
			complexContentLoc: body.complexContentLoc,
			restrictionLoc:    body.restrictionLoc,
			base:              body.base,
			anyAttribute:      completeSchemaAnyAttribute(body.anyAttribute),
		}, nil
	case *schemaComplexTypeExtensionBodyResult:
		if body == nil || body.base.kind == "" || body.base.name.IsZero() || body.base.loc.IsZero() {
			return nil, newSchemaBridgeInvariant(loc, "extension complex type body has incomplete base reference")
		}
		return &schemaComplexTypeExtensionBodyComponent{
			complexContentLoc: body.complexContentLoc,
			extensionLoc:      body.extensionLoc,
			base:              body.base,
			particle:          body.particle,
			attributeUses:     append([]AttributeUse(nil), body.attributeUses...),
			anyAttribute:      completeSchemaAnyAttribute(body.anyAttribute),
		}, nil
	case *schemaComplexTypeGroupedExtensionBodyResult:
		if body == nil || body.base.kind == "" || body.base.name.IsZero() || body.base.loc.IsZero() {
			return nil, newSchemaBridgeInvariant(loc, "grouped extension has incomplete base reference")
		}
		content, err := completeSchemaComplexTypeBody(body.content, loc)
		if err != nil {
			return nil, err
		}
		switch content.(type) {
		case *schemaComplexTypeDirectBodyComponent, *schemaComplexTypeAttributeOnlyBodyComponent:
		default:
			return nil, newSchemaBridgeInvariant(loc, "grouped extension has invalid content variant")
		}
		return &schemaComplexTypeGroupedExtensionBodyComponent{
			complexContentLoc: body.complexContentLoc,
			extensionLoc:      body.extensionLoc,
			base:              body.base,
			content:           content,
			anyAttribute:      completeSchemaAnyAttribute(body.anyAttribute),
		}, nil
	default:
		return nil, newSchemaBridgeInvariant(loc, "complex type body has an unknown completed variant")
	}
}

func completeSchemaAnyAttribute(result schemaAnyAttributeResult) *schemaAnyAttributeComponent {
	if !result.present {
		return nil
	}
	return &schemaAnyAttributeComponent{
		loc:                 result.loc,
		namespaceConstraint: cloneSchemaWildcardNamespaceConstraint(result.namespaceConstraint),
		qnameConstraint:     cloneSchemaWildcardQNameConstraint(result.qnameConstraint),
		processContents:     result.processContents,
		processContentsLoc:  result.processContentsLoc,
	}
}

func cloneSchemaNotationInput(input *schemaNotationInput) *schemaNotationInput {
	if input == nil {
		return nil
	}
	return &schemaNotationInput{
		public:    input.public,
		publicLoc: input.publicLoc,
		system:    input.system,
		systemLoc: input.systemLoc,
	}
}

func cloneSchemaComplexTypeInput(input *schemaComplexTypeInput) *schemaComplexTypeInput {
	if input == nil {
		return nil
	}
	clone := &schemaComplexTypeInput{
		nodeID:                  input.nodeID,
		hasNodeID:               input.hasNodeID,
		abstract:                input.abstract,
		hasExplicitFinal:        input.hasExplicitFinal,
		final:                   input.final,
		body:                    cloneSchemaComplexTypeBodyInput(input.body),
		prohibitedSubstitutions: input.prohibitedSubstitutions,
	}
	return clone
}

func cloneSchemaComplexTypeBodyInput(input schemaComplexTypeBodyInput) schemaComplexTypeBodyInput {
	switch body := input.(type) {
	case *schemaComplexTypeDirectBodyInput:
		if body == nil {
			return (*schemaComplexTypeDirectBodyInput)(nil)
		}
		return &schemaComplexTypeDirectBodyInput{
			particle:      cloneSchemaComplexTypeParticleInput(body.particle),
			attributeUses: cloneSchemaAttributeUseInputs(body.attributeUses),
			anyAttribute:  cloneSchemaAnyAttributeInput(body.anyAttribute),
		}
	case *schemaComplexTypeAttributeOnlyBodyInput:
		if body == nil {
			return (*schemaComplexTypeAttributeOnlyBodyInput)(nil)
		}
		return &schemaComplexTypeAttributeOnlyBodyInput{
			attributeUses: cloneSchemaAttributeUseInputs(body.attributeUses),
			anyAttribute:  cloneSchemaAnyAttributeInput(body.anyAttribute),
		}
	case *schemaComplexTypeSimpleContentBodyInput:
		if body == nil {
			return (*schemaComplexTypeSimpleContentBodyInput)(nil)
		}
		return &schemaComplexTypeSimpleContentBodyInput{
			simpleContentLoc: body.simpleContentLoc,
			extensionLoc:     body.extensionLoc,
			base:             body.base,
			attributeUses:    cloneSchemaAttributeUseInputs(body.attributeUses),
		}
	case *schemaComplexTypeEmptyBodyInput:
		if body == nil {
			return (*schemaComplexTypeEmptyBodyInput)(nil)
		}
		return &schemaComplexTypeEmptyBodyInput{}
	case *schemaComplexTypeRestrictionBodyInput:
		if body == nil {
			return (*schemaComplexTypeRestrictionBodyInput)(nil)
		}
		return &schemaComplexTypeRestrictionBodyInput{
			complexContentLoc: body.complexContentLoc,
			restrictionLoc:    body.restrictionLoc,
			base:              body.base,
			anyAttribute:      cloneSchemaAnyAttributeInput(body.anyAttribute),
		}
	case *schemaComplexTypeExtensionBodyInput:
		if body == nil {
			return (*schemaComplexTypeExtensionBodyInput)(nil)
		}
		return &schemaComplexTypeExtensionBodyInput{
			complexContentLoc:           body.complexContentLoc,
			extensionLoc:                body.extensionLoc,
			deferredNegativeWildcardLoc: body.deferredNegativeWildcardLoc,
			base:                        body.base,
			particle:                    cloneSchemaComplexTypeParticleInput(body.particle),
			attributeUses:               cloneSchemaAttributeUseInputs(body.attributeUses),
		}
	case *schemaComplexTypeGroupedExtensionBodyInput:
		if body == nil {
			return (*schemaComplexTypeGroupedExtensionBodyInput)(nil)
		}
		return &schemaComplexTypeGroupedExtensionBodyInput{
			complexContentLoc:           body.complexContentLoc,
			extensionLoc:                body.extensionLoc,
			deferredNegativeWildcardLoc: body.deferredNegativeWildcardLoc,
			base:                        body.base,
			group:                       cloneSchemaModelGroupReferenceParticleInput(body.group),
			attributeUses:               cloneSchemaAttributeUseInputs(body.attributeUses),
		}
	default:
		return nil
	}
}

func cloneSchemaAttributeUseInputs(inputs []schemaAttributeUseInput) []schemaAttributeUseInput {
	if len(inputs) == 0 {
		return nil
	}
	clones := make([]schemaAttributeUseInput, len(inputs))
	for index, input := range inputs {
		clone := input
		if input.reference != nil {
			reference := *input.reference
			clone.reference = &reference
		}
		clone.inlineSimple = cloneSchemaSimpleTypeInput(input.inlineSimple)
		clones[index] = clone
	}
	return clones
}

func cloneSchemaAttributeUses(uses []AttributeUse) []AttributeUse {
	if len(uses) == 0 {
		return nil
	}
	return append([]AttributeUse(nil), uses...)
}

func cloneSchemaComplexTypeParticleInput(input schemaComplexTypeParticleInput) schemaComplexTypeParticleInput {
	switch particle := input.(type) {
	case *schemaAllParticleInput:
		if particle == nil {
			return (*schemaAllParticleInput)(nil)
		}
		return &schemaAllParticleInput{
			loc:         particle.loc,
			occurrences: particle.occurrences.clone(),
			members:     cloneSchemaParticleTermInputs(particle.members),
		}
	case *schemaChoiceParticleInput:
		if particle == nil {
			return (*schemaChoiceParticleInput)(nil)
		}
		return &schemaChoiceParticleInput{
			loc:          particle.loc,
			occurrences:  particle.occurrences.clone(),
			alternatives: cloneSchemaParticleTermInputs(particle.alternatives),
		}
	case *schemaSequenceParticleInput:
		if particle == nil {
			return (*schemaSequenceParticleInput)(nil)
		}
		return &schemaSequenceParticleInput{
			loc:         particle.loc,
			occurrences: particle.occurrences.clone(),
			particles:   cloneSchemaParticleTermInputs(particle.particles),
		}
	case *schemaModelGroupReferenceParticleInput:
		return cloneSchemaModelGroupReferenceParticleInput(particle)
	default:
		return nil
	}
}

func cloneSchemaModelGroupReferenceParticleInput(input *schemaModelGroupReferenceParticleInput) *schemaModelGroupReferenceParticleInput {
	if input == nil {
		return nil
	}
	clone := &schemaModelGroupReferenceParticleInput{
		loc:         input.loc,
		occurrences: input.occurrences.clone(),
	}
	if input.reference != nil {
		reference := *input.reference
		clone.reference = &reference
	}
	return clone
}

func cloneSchemaAnyAttributeInput(input *schemaAnyAttributeInput) *schemaAnyAttributeInput {
	if input == nil {
		return nil
	}
	return &schemaAnyAttributeInput{
		loc:                 input.loc,
		namespaceConstraint: cloneSchemaWildcardNamespaceConstraint(input.namespaceConstraint),
		qnameConstraint:     cloneSchemaWildcardQNameConstraint(input.qnameConstraint),
		processContents:     input.processContents,
		processContentsLoc:  input.processContentsLoc,
	}
}

func cloneSchemaWildcardNamespaceConstraint(input schemaWildcardNamespaceConstraint) schemaWildcardNamespaceConstraint {
	input.terms = append([]string(nil), input.terms...)
	input.namespaces = append([]string(nil), input.namespaces...)
	return input
}

func cloneSchemaWildcardQNameConstraint(input schemaWildcardQNameConstraint) schemaWildcardQNameConstraint {
	input.tokens = append([]string(nil), input.tokens...)
	input.names = append([]QName(nil), input.names...)
	input.bindings = append([]IdentityNamespaceBinding(nil), input.bindings...)
	return input
}

func clonePublicWildcardQNameConstraint(input schemaWildcardQNameConstraint) WildcardQNameConstraint {
	return WildcardQNameConstraint{
		present:  input.present,
		tokens:   append([]string(nil), input.tokens...),
		names:    append([]QName(nil), input.names...),
		lexical:  input.lexical,
		loc:      input.loc,
		bindings: append([]IdentityNamespaceBinding(nil), input.bindings...),
	}
}

func cloneSchemaModelGroupInput(input *schemaModelGroupInput) *schemaModelGroupInput {
	if input == nil {
		return nil
	}
	clone := &schemaModelGroupInput{}
	switch particle := input.particle.(type) {
	case *schemaAllParticleInput:
		if particle == nil {
			return clone
		}
		clone.particle = &schemaAllParticleInput{
			loc: particle.loc, occurrences: particle.occurrences.clone(),
			members: cloneSchemaParticleTermInputs(particle.members),
		}
	case *schemaChoiceParticleInput:
		if particle == nil {
			return clone
		}
		clone.particle = &schemaChoiceParticleInput{
			loc:          particle.loc,
			occurrences:  particle.occurrences.clone(),
			alternatives: cloneSchemaParticleTermInputs(particle.alternatives),
		}
	case *schemaSequenceParticleInput:
		if particle == nil {
			return clone
		}
		clone.particle = &schemaSequenceParticleInput{
			loc:         particle.loc,
			occurrences: particle.occurrences.clone(),
			particles:   cloneSchemaParticleTermInputs(particle.particles),
		}
	}
	return clone
}

func cloneSchemaSimpleTypeInput(input *schemaSimpleTypeInput) *schemaSimpleTypeInput {
	if input == nil {
		return nil
	}
	clone := &schemaSimpleTypeInput{
		loc:       input.loc,
		nodeID:    input.nodeID,
		hasNodeID: input.hasNodeID,
		final:     input.final,
		base:      input.base,
		baseLoc:   input.baseLoc,
		facets:    cloneSchemaFacetInputs(input.facets),
	}
	clone.model = cloneSchemaSimpleTypeModelInput(input.model)
	return clone
}

func cloneSchemaElementInput(input *schemaElementInput) *schemaElementInput {
	if input == nil {
		return nil
	}
	return &schemaElementInput{
		untyped:             input.untyped,
		declaredType:        input.declaredType,
		typeLoc:             input.typeLoc,
		inlineSimpleType:    cloneSchemaSimpleTypeInput(input.inlineSimpleType),
		inlineComplexType:   cloneSchemaComplexTypeInput(input.inlineComplexType),
		abstract:            input.abstract,
		abstractLoc:         input.abstractLoc,
		nillable:            input.nillable,
		nillableLoc:         input.nillableLoc,
		block:               input.block,
		substitutionGroup:   cloneSchemaElementSubstitutionGroupInputs(input.substitutionGroup),
		identityConstraints: cloneSchemaIdentityConstraintInputs(input.identityConstraints),
	}
}

func cloneSchemaAttributeInput(input *schemaAttributeInput) *schemaAttributeInput {
	if input == nil {
		return nil
	}
	return &schemaAttributeInput{
		declaredType:     input.declaredType,
		typeLoc:          input.typeLoc,
		inlineSimpleType: cloneSchemaSimpleTypeInput(input.inlineSimpleType),
		inheritable:      input.inheritable,
		valueConstraint:  cloneSchemaAttributeValueConstraintInput(input.valueConstraint),
	}
}

func cloneSchemaElementSubstitutionGroups(input []schemaElementSubstitutionGroup) []schemaElementSubstitutionGroup {
	if len(input) == 0 {
		return nil
	}
	return append([]schemaElementSubstitutionGroup(nil), input...)
}

func cloneSchemaElementSubstitutionGroupInputs(input []schemaElementSubstitutionGroupInput) []schemaElementSubstitutionGroupInput {
	if len(input) == 0 {
		return nil
	}
	return append([]schemaElementSubstitutionGroupInput(nil), input...)
}

func cloneSchemaSimpleTypeModelInput(input schemaSimpleTypeModelInput) schemaSimpleTypeModelInput {
	switch model := input.(type) {
	case *schemaSimpleTypeRestrictionModelInput:
		if model == nil {
			return (*schemaSimpleTypeRestrictionModelInput)(nil)
		}
		return &schemaSimpleTypeRestrictionModelInput{
			loc:    model.loc,
			base:   cloneSchemaSimpleTypeReferenceInput(model.base),
			facets: cloneSchemaFacetInputs(model.facets),
		}
	case *schemaSimpleTypeListModelInput:
		if model == nil {
			return (*schemaSimpleTypeListModelInput)(nil)
		}
		return &schemaSimpleTypeListModelInput{
			loc:      model.loc,
			itemType: cloneSchemaSimpleTypeReferenceInput(model.itemType),
		}
	case *schemaSimpleTypeUnionModelInput:
		if model == nil {
			return (*schemaSimpleTypeUnionModelInput)(nil)
		}
		members := make([]schemaSimpleTypeReferenceInput, len(model.members))
		for index, member := range model.members {
			members[index] = cloneSchemaSimpleTypeReferenceInput(member)
		}
		return &schemaSimpleTypeUnionModelInput{
			loc:     model.loc,
			members: members,
		}
	default:
		return nil
	}
}

func cloneSchemaSimpleTypeReferenceInput(input schemaSimpleTypeReferenceInput) schemaSimpleTypeReferenceInput {
	clone := input
	clone.anonymous = cloneSchemaSimpleTypeInput(input.anonymous)
	return clone
}

func cloneSchemaFacetInputs(inputs []schemaFacetInput) []schemaFacetInput {
	if len(inputs) == 0 {
		return nil
	}
	return append([]schemaFacetInput(nil), inputs...)
}

func cloneSchemaSimpleTypeReferenceComponents(inputs []schemaSimpleTypeReferenceComponent) []schemaSimpleTypeReferenceComponent {
	if len(inputs) == 0 {
		return nil
	}
	clones := make([]schemaSimpleTypeReferenceComponent, len(inputs))
	copy(clones, inputs)
	return clones
}

func allocateSchemaSimpleTypeNodeIDs(records []schemaComponentRecord) error {
	nextBySource := make(map[SourceID]uint64)
	seen := make(map[*schemaSimpleTypeInput]SimpleTypeID)
	for _, record := range records {
		if err := allocateSchemaSimpleTypeNodeIDsForRecord(record, nextBySource, seen); err != nil {
			return err
		}
	}
	return nil
}

//nolint:gocognit // Keep lexical model-node allocation for each record together.
func allocateSchemaSimpleTypeNodeIDsForRecord(
	record schemaComponentRecord,
	nextBySource map[SourceID]uint64,
	seen map[*schemaSimpleTypeInput]SimpleTypeID,
) error {
	if record.simpleType != nil {
		if err := allocateSchemaSimpleTypeNodeID(record.simpleType, record.id.Source(), nextBySource, seen); err != nil {
			return err
		}
	}
	if record.element != nil && record.element.inlineSimpleType != nil {
		if err := allocateSchemaSimpleTypeNodeID(record.element.inlineSimpleType, record.id.Source(), nextBySource, seen); err != nil {
			return err
		}
	}
	if record.attribute != nil && record.attribute.inlineSimpleType != nil {
		if err := allocateSchemaSimpleTypeNodeID(record.attribute.inlineSimpleType, record.id.Source(), nextBySource, seen); err != nil {
			return err
		}
	}
	if record.element != nil && record.element.inlineComplexType != nil {
		if err := allocateSchemaSimpleTypeNodeIDsInComplexType(record.element.inlineComplexType, record.id.Source(), nextBySource, seen); err != nil {
			return err
		}
	}
	if record.complexType != nil {
		if err := allocateSchemaSimpleTypeNodeIDsInComplexType(record.complexType, record.id.Source(), nextBySource, seen); err != nil {
			return err
		}
	}
	for _, attributeUse := range schemaComplexTypeAttributeUseInputs(record.complexTypeBody()) {
		if attributeUse.inlineSimple == nil {
			continue
		}
		if err := allocateSchemaSimpleTypeNodeID(attributeUse.inlineSimple, record.id.Source(), nextBySource, seen); err != nil {
			return err
		}
	}
	return nil
}

func allocateSchemaSimpleTypeNodeIDsInComplexType(
	input *schemaComplexTypeInput,
	source SourceID,
	nextBySource map[SourceID]uint64,
	seen map[*schemaSimpleTypeInput]SimpleTypeID,
) error {
	if input == nil || input.body == nil {
		return newSchemaBridgeInvariant(Loc{}, "complex type simple type allocation has incomplete body input")
	}
	switch body := input.body.(type) {
	case *schemaComplexTypeDirectBodyInput:
		if body == nil || body.particle == nil {
			return newSchemaBridgeInvariant(Loc{}, "direct complex type simple type allocation has no particle input")
		}
		return allocateSchemaSimpleTypeNodeIDsInComplexParticle(body.particle, source, nextBySource, seen)
	case *schemaComplexTypeExtensionBodyInput:
		if body == nil || body.particle == nil {
			return nil
		}
		return allocateSchemaSimpleTypeNodeIDsInComplexParticle(body.particle, source, nextBySource, seen)
	case *schemaComplexTypeGroupedExtensionBodyInput:
		if body == nil || body.group == nil {
			return newSchemaBridgeInvariant(Loc{}, "grouped extension simple type allocation has no group input")
		}
		return nil
	case *schemaComplexTypeEmptyBodyInput, *schemaComplexTypeAttributeOnlyBodyInput,
		*schemaComplexTypeSimpleContentBodyInput, *schemaComplexTypeRestrictionBodyInput:
		return nil
	default:
		return newSchemaBridgeInvariant(Loc{}, "complex type simple type allocation has an unknown body input")
	}
}

func allocateSchemaSimpleTypeNodeIDsInComplexParticle(
	input schemaComplexTypeParticleInput,
	source SourceID,
	nextBySource map[SourceID]uint64,
	seen map[*schemaSimpleTypeInput]SimpleTypeID,
) error {
	switch particle := input.(type) {
	case *schemaAllParticleInput:
		if particle == nil {
			return newSchemaBridgeInvariant(Loc{}, "all simple type allocation has a nil particle input")
		}
		return allocateSchemaSimpleTypeNodeIDsInParticleTerms(particle.members, source, nextBySource, seen)
	case *schemaChoiceParticleInput:
		if particle == nil {
			return newSchemaBridgeInvariant(Loc{}, "choice simple type allocation has a nil particle input")
		}
		return allocateSchemaSimpleTypeNodeIDsInParticleTerms(particle.alternatives, source, nextBySource, seen)
	case *schemaSequenceParticleInput:
		if particle == nil {
			return newSchemaBridgeInvariant(Loc{}, "sequence simple type allocation has a nil particle input")
		}
		return allocateSchemaSimpleTypeNodeIDsInParticleTerms(particle.particles, source, nextBySource, seen)
	case *schemaModelGroupReferenceParticleInput:
		if particle == nil {
			return newSchemaBridgeInvariant(Loc{}, "model-group reference simple type allocation has a nil particle input")
		}
		return nil
	default:
		return newSchemaBridgeInvariant(Loc{}, "complex particle simple type allocation has an unknown particle input")
	}
}

func allocateSchemaSimpleTypeNodeIDsInParticleTerms(
	terms []schemaParticleTermInput,
	source SourceID,
	nextBySource map[SourceID]uint64,
	seen map[*schemaSimpleTypeInput]SimpleTypeID,
) error {
	for _, term := range terms {
		input, ok := schemaElementParticleInputValue(term)
		if !ok || input.typeInput == nil || input.typeInput.inlineSimpleType == nil {
			continue
		}
		if err := allocateSchemaSimpleTypeNodeID(input.typeInput.inlineSimpleType, source, nextBySource, seen); err != nil {
			return err
		}
	}
	return nil
}

func schemaComplexTypeAttributeUseInputs(body schemaComplexTypeBodyInput) []schemaAttributeUseInput {
	switch typed := body.(type) {
	case *schemaComplexTypeDirectBodyInput:
		if typed == nil {
			return nil
		}
		return typed.attributeUses
	case *schemaComplexTypeAttributeOnlyBodyInput:
		if typed == nil {
			return nil
		}
		return typed.attributeUses
	case *schemaComplexTypeSimpleContentBodyInput:
		if typed == nil {
			return nil
		}
		return typed.attributeUses
	case *schemaComplexTypeExtensionBodyInput:
		if typed == nil {
			return nil
		}
		return typed.attributeUses
	case *schemaComplexTypeGroupedExtensionBodyInput:
		if typed == nil {
			return nil
		}
		return typed.attributeUses
	case *schemaComplexTypeRestrictionBodyInput:
		return nil
	default:
		return nil
	}
}

//nolint:gocognit // Keep deterministic recursive model-node allocation explicit.
func allocateSchemaSimpleTypeNodeID(
	input *schemaSimpleTypeInput,
	source SourceID,
	nextBySource map[SourceID]uint64,
	seen map[*schemaSimpleTypeInput]SimpleTypeID,
) error {
	if input == nil {
		return newSchemaBridgeInvariant(Loc{}, "simple type node allocation received a nil input")
	}
	if assigned, ok := seen[input]; ok {
		if assigned.Source() != source {
			return newSchemaBridgeInvariant(input.loc, "simple type node is shared across source documents")
		}
		return nil
	}
	next := nextBySource[source]
	if next == 0 {
		next = 1
	}
	if next == ^uint64(0) {
		return newSchemaBridgeInvariant(input.loc, "simple type node ordinal overflows uint64")
	}
	input.nodeID = SimpleTypeID{source: source, ordinal: next}
	input.hasNodeID = true
	seen[input] = input.nodeID
	nextBySource[source] = next + 1

	model := input.model
	if model == nil {
		return nil
	}
	switch typed := model.(type) {
	case *schemaSimpleTypeRestrictionModelInput:
		if typed == nil || typed.base.kind != schemaSimpleTypeAnonymousReferenceInput {
			return nil
		}
		return allocateSchemaSimpleTypeNodeID(typed.base.anonymous, source, nextBySource, seen)
	case *schemaSimpleTypeListModelInput:
		if typed == nil || typed.itemType.kind != schemaSimpleTypeAnonymousReferenceInput {
			return nil
		}
		return allocateSchemaSimpleTypeNodeID(typed.itemType.anonymous, source, nextBySource, seen)
	case *schemaSimpleTypeUnionModelInput:
		if typed == nil {
			return nil
		}
		for _, member := range typed.members {
			if member.kind != schemaSimpleTypeAnonymousReferenceInput {
				continue
			}
			if err := allocateSchemaSimpleTypeNodeID(member.anonymous, source, nextBySource, seen); err != nil {
				return err
			}
		}
		return nil
	default:
		return newSchemaBridgeInvariant(input.loc, "simple type node allocation has an unknown model")
	}
}

func cloneSchemaParticleTermInputs(inputs []schemaParticleTermInput) []schemaParticleTermInput { //nolint:gocognit // Each admitted term needs an owned copy of its input facts.
	if len(inputs) == 0 {
		return nil
	}
	clones := make([]schemaParticleTermInput, len(inputs))
	for index, input := range inputs {
		switch term := input.(type) {
		case schemaElementParticleInput:
			clones[index] = cloneSchemaElementParticleInput(term)
		case *schemaElementParticleInput:
			if term != nil {
				clone := cloneSchemaElementParticleInput(*term)
				clones[index] = clone
			}
		case schemaWildcardParticleInput:
			clone := term
			clone.occurrences = term.occurrences.clone()
			clone.namespaceConstraint = cloneSchemaWildcardNamespaceConstraint(term.namespaceConstraint)
			clone.qnameConstraint = cloneSchemaWildcardQNameConstraint(term.qnameConstraint)
			clones[index] = clone
		case *schemaWildcardParticleInput:
			if term != nil {
				clone := *term
				clone.occurrences = term.occurrences.clone()
				clone.namespaceConstraint = cloneSchemaWildcardNamespaceConstraint(term.namespaceConstraint)
				clone.qnameConstraint = cloneSchemaWildcardQNameConstraint(term.qnameConstraint)
				clones[index] = clone
			}
		case *schemaModelGroupReferenceParticleInput:
			clones[index] = cloneSchemaModelGroupReferenceParticleInput(term)
		case *schemaExcludedGroupReferenceInput:
			if term != nil {
				clones[index] = &schemaExcludedGroupReferenceInput{reference: cloneSchemaModelGroupReferenceParticleInput(term.reference)}
			}
		case *schemaChoiceParticleInput:
			if term != nil {
				clones[index] = &schemaChoiceParticleInput{
					loc:          term.loc,
					occurrences:  term.occurrences.clone(),
					alternatives: cloneSchemaParticleTermInputs(term.alternatives),
				}
			}
		case *schemaSequenceParticleInput:
			if term != nil {
				clones[index] = &schemaSequenceParticleInput{
					loc:         term.loc,
					occurrences: term.occurrences.clone(),
					particles:   cloneSchemaParticleTermInputs(term.particles),
				}
			}
		default:
			clones[index] = nil
		}
	}
	return clones
}

func cloneSchemaElementParticleInput(input schemaElementParticleInput) schemaElementParticleInput {
	clone := input
	clone.occurrences = input.occurrences.clone()
	if input.reference != nil {
		reference := *input.reference
		clone.reference = &reference
	}
	if input.typeInput != nil {
		clone.typeInput = cloneSchemaElementInput(input.typeInput)
	}
	return clone
}

func elementParticleValue(particle Particle) (ElementParticle, bool) {
	switch concrete := particle.(type) {
	case ElementParticle:
		return concrete, true
	case *ElementParticle:
		if concrete == nil {
			return ElementParticle{}, false
		}
		return *concrete, true
	default:
		return ElementParticle{}, false
	}
}

func elementReferenceParticleValue(particle Particle) (ElementReferenceParticle, bool) {
	switch concrete := particle.(type) {
	case ElementReferenceParticle:
		return concrete, true
	case *ElementReferenceParticle:
		if concrete == nil {
			return ElementReferenceParticle{}, false
		}
		return *concrete, true
	default:
		return ElementReferenceParticle{}, false
	}
}

func modelGroupReferenceParticleValue(particle Particle) (ModelGroupReferenceParticle, bool) {
	switch concrete := particle.(type) {
	case ModelGroupReferenceParticle:
		return concrete, true
	case *ModelGroupReferenceParticle:
		if concrete == nil {
			return ModelGroupReferenceParticle{}, false
		}
		return *concrete, true
	default:
		return ModelGroupReferenceParticle{}, false
	}
}

func wildcardParticleValue(particle Particle) (WildcardParticle, bool) {
	switch concrete := particle.(type) {
	case WildcardParticle:
		return concrete, true
	case *WildcardParticle:
		if concrete == nil {
			return WildcardParticle{}, false
		}
		return *concrete, true
	default:
		return WildcardParticle{}, false
	}
}
