// Package goxsd9 parses supported XML Schema documents into immutable schema
// components and validates supported XML instances, including scalar roots
// and ordered child sequences.
//
// ParseSchema accepts a caller-created ResolvedSource and a Resolver. The
// current subset discovers mixed XSD 1.0 and XSD 1.1 schema graphs and builds
// supported schema-level components, including simple-type atomic restrictions,
// lists, and unions. Anonymous simple types and resolved built-in, named, and
// anonymous simple-type references are modeled, along with global xs:boolean,
// xs:nonNegativeInteger, xs:positiveInteger, and atomic
// xs:string/xs:normalizedString/xs:token/xs:NMTOKEN declarations
// and their named or anonymous restrictions.
// Queries and walks are deterministic. SimpleTypeDefinition.IsBoolean,
// StringEnumerationFacets, and StringWhiteSpaceFacet report immutable kind
// and implemented scalar facts. ParseSchema uses graph-wide Compatibility;
// ParseSchemaWithPolicy applies one validated policy to the complete graph.
// Global notation declarations retain optional public and system identifiers
// and their authored locations. PublicLoc is zero when public is absent, so a
// written empty public value remains distinct. At least one identifier is
// required. Notation-valued types and Go generation of notation components
// remain unsupported.
// xs:normalizedString has distinct built-in identity and replace whiteSpace.
// Restrictions, list items, and union members may reference it. Direct,
// named-typed, and inline atomic-restriction global elements are queryable;
// list/union-typed global elements reject. Direct named-complex choices,
// sequences, direct xs:all, and named-group sequences with their one nested choice
// retain built-in and supported named effective
// xs:normalizedString local element particles for queries, including inherited
// string facets and exact occurrences. Other mapped nonzero placements reject
// at schema admission; both consumers reject owning named-group refs at RefLoc.
// explicit built-in, supported named, and top-level inline atomic
// xs:normalizedString global attributes retain query facts. Applicable 0/0
// locals omit after reference,
// facet, and policy gates. Element-ref particles to
// admitted global elements query; ValidateInstance and GenerateGo reject them.
// xs:QName references are distinct context-sensitive atomics in facet-free
// restrictions, lists, unions, direct/named/inline global elements, and
// explicit built-in/named/inherited global attribute types.
// Mapped nonzero QName-bearing typed local particles reject, including mixed
// precisionDecimal unions; applicable 0/0 forms omit after
// reference, facet, and policy gates. All QName facets reject at schema admission.
// Direct name-bearing local attributes of named empty, direct-choice,
// direct-sequence, direct-all, direct-group, grouped-extension, and direct-sequence-extension
// complex owners admit built-in or facet-free
// named effective QName types for queries. Grouped owners require a supported
// empty/use-free base. Inline, referenced, valued, and broader-owner uses
// reject; validation and generation reject admitted uses.
// Individual default/fixed values on QName-typed global declarations are
// unsupported; simultaneous values or either on an element ref are invalid at
// the conflicting or forbidden attribute.
// ValidateInstance rejects admitted global elements and refs with located
// diagnostics; GenerateGo rejects them with located diagnostics and nil output.
// A successful ParseSchema returns an immutable Schema; Documents, Components,
// Lookup, Find, FindKind, and Walk expose deterministic query views, while
// AttributeDeclaration exposes resolved type and value-constraint facts.
// Compatibility/Strict11 admit inheritable=false/0 on untyped global attributes
// as omission. These components have no AttributeDeclaration view, and local
// references to them remain unsupported at the use location.
// Admitted typed global elements expose ordered immutable unique, key, and keyref
// facts with lexical XPath and namespace context. Identity constraints on an
// untyped global remain unsupported at the first constraint Loc, with no Schema.
// Keyrefs resolve to nested identity IDs before publication.
// Identity-constrained elements are query-only;
// ValidateInstance and GenerateGo return located unsupported diagnostics;
// XPath evaluation, local constraints, and XSD 1.1 ref reuse remain unsupported.
// ValidateInstance and GenerateGo are separate consumers of their supported
// schema projections and do not expand the query model.
// The unqualified schema/@version is an inert optional xs:token label: absent,
// empty, arbitrary, "1.0", and "1.1" values never select or mismatch a policy.
// Chameleon includes adopt the including target namespace and repair
// unqualified direct element-reference QNames in supported particles. In XSD
// 1.1, a local attribute targetNamespace selects its explicit namespace only
// when a containing targetNamespace exists and matches; missing or mismatched
// values are invalid, while Strict10 reports an edition mismatch.
// With admitted syntax, redefine/override/defaultOpenContent, assertions,
// Boolean facets, and datatype facets outside the supported string
// enumeration/whiteSpace, integer/decimal, and optional precisionDecimal
// boundaries return explicit unsupported diagnostics. A malformed Strict10
// schemaLocation on redefine/override fails first at its attribute Loc.
// Global built-in, named, and inline precisionDecimal element/type facts are
// available only under Compatibility or Strict11; Strict10 rejects each before
// validation with a located FeatureDatatypeFacets/FailureUnsupported/ErrUnsupported
// policy diagnostic at the typed reference or type location. Global attributes
// whose resolved type is built-in xs:precisionDecimal or a named type with
// effective precisionDecimal facets retain zero or one optional default/fixed
// AttributeValueConstraint for query only under Compatibility or Strict11;
// type-only declarations return no value constraint. AttributeDeclaration
// ValueConstraint() exposes its kind, collapsed lexical spelling, source Loc,
// and exact defensive StrictPrecisionDecimal through PrecisionDecimalValue
// only when a default or fixed value is present. Strict10 rejects at the
// resolved type Loc before conversion. Inline global attribute default/fixed
// constraints and global attribute-declaration validation remain unsupported.
// Selected local precisionDecimal AttributeUse values validate under admitting policies;
// GenerateGo rejects them and global attribute declarations. Built-in/named
// precisionDecimal roots validate; standalone inline anonymous roots reject,
// while precisionDecimal-only sequence references validate those targets.
// Paths and URLs are never opened by this package. Parsing closes
// the root and every resolved source, but drains and decodes only unseen
// identities; repeated and cyclic identities are closed without decoding.
//
// The schema model exposes one direct ordered sequence and direct choices of local
// built-in xs:boolean, named boolean-restriction, integer, decimal, built-in/named/inline
// xs:negativeInteger, explicitly typed built-in xs:long, supported named
// effective-long, built-in or supported named xs:int/xs:short/xs:byte/
// xs:unsignedLong/xs:nonNegativeInteger, and explicitly typed built-in or
// supported named xs:token/xs:NMTOKEN particles for named global and global
// inline complex types, and atomic xs:string particles for named global
// complex types, global element inline complex types, and supported bounded
// extensions. Inline complexes retain anonymous IDs and query facts
// outside the global walk; supported precisionDecimal attribute roots and
// ordered sequence targets validate, while generation rejects them. The model also admits
// built-in/named/inline xs:negativeInteger and built-in or supported
// named-effective xs:long/xs:int/xs:short/xs:byte/xs:unsignedLong/
// xs:nonNegativeInteger particles in
// supported extension choices and sequences under every policy.
// Direct-sequence negativeInteger validates beside bounded list/union; long-family and
// nonNegativeInteger remain query-only. Generation rejects all these particles.
// Direct and supported extension
// choices/sequences retain exact finite, unbounded, and above-uint64 occurrences;
// bounded describes the supported derivation/base shape, not occurrence limits.
// In named direct choices/sequences, Compatibility/Strict11 map a collapsed
// explicit local-element targetNamespace matching the effective containing
// namespace to the same QName as form="qualified". Strict10 rejects the
// attribute; absent/different containing namespaces and form/ref conflicts
// are invalid. Existing owner, type, occurrence, ValidateInstance, and
// GenerateGo gates still apply; direct-all follows separate member rules.
// Supported local choice/sequence elements may retain a TypeID for a named
// scalar simpleContent complex type, with exact occurrences and no particle on
// the target type.
// That target keeps its ordered attribute uses. Bounded attribute sequences
// validate named targets with selected local
// precisionDecimal uses or precisionDecimal simpleContent without uses; a string
// simpleContent base must be built-in. Generation rejects them. The model
// exposes local inline anonymous atomic
// Boolean, integer, decimal, and
// negativeInteger restrictions
// in direct choices/sequences and bounded extensions under Compatibility,
// Strict10, and Strict11. Their immutable
// TypeReference/AnonymousType views retain SimpleTypeID ownership through
// AnonymousID/NodeID, base QName context, effective facets, source locations, and
// exact particle occurrences; anonymous definitions have zero ComponentID and are
// not global components or Walk entries. Applicable syntax, occurrence,
// element-reference, and policy gates run before local public-particle mapping;
// graph-wide declaration/facet failures still surface, and located gate errors
// preserve their causes/Locs and return no Schema. Ordinary local named/inline
// type mapping is not universal for non-reference 0/0 terms. For every affected
// local owner or term, syntax and exact occurrences precede inline semantic
// resolution. At 0/0, supported inline simple-type forms resolve bases and facets
// before omission; invalid, unresolved, cyclic, wrong-kind, value-constraint,
// and policy failures retain their diagnostics and prevent a Schema. Resolved
// unsupported forms may omit. Direct-all anonymous complex members remain
// located unsupported at every occurrence because their semantic gates are unavailable.
// Direct sequences resolve children before owner omission; direct choices resolve
// child refs without duplicate checks before child omission. Named groups check
// duplicate element refs. As repository policy, named choices and sequences
// resolve direct group refs, including repeated refs and 0/0 terms, before
// owner/child omission. Completed named-group choices reject effective
// substitution overlaps between direct element refs, including choices with
// group-ref alternatives, before publication, even when unused or
// referenced with 0/0 occurrences. Mapped non-0/0 unsupported scalar forms
// return located schema-syntax diagnostics. Ordinary 0/0 forms are admitted only after the
// applicable gates, then the local public particle
// is absent; this is not a
// universal named-type/facet or validation bypass. Strict10 policy admission precedes omission for explicitly typed local
// built-in or named-effective and inline anonymous `precisionDecimal` forms,
// including zero-occurrence cases. Ordinary `int`/`short`/`unsignedLong` and other long-family 0/0
// forms use the admission-then-absence rule under every policy.
// A direct xs:all on a named complex type retains one immutable ordered
// AllParticle member view of local integer/decimal/Boolean declarations,
// including inline Boolean restrictions without explicit facets and inline
// integer/negativeInteger/decimal restrictions with local digit facets and inherited numeric facets,
// built-in/named effective string/normalizedString/token/NMTOKEN/negativeInteger/
// positiveInteger/nonPositiveInteger/nonNegativeInteger/long/int/short/byte/unsignedLong
// declarations, built-in/facet-free named effective language/anyURI locals,
// and element references. Member order is lexical
// for queries; matching remains unsupported. XSD 1.0 limits outer and member occurrences; XSD 1.1 permits
// exact general member bounds. Resolved 0/0 terms omit after their gates;
// named effective unsignedLong bound/enumeration facets require digits-only
// lexical forms under Strict10, including when their members would omit.
// Type identities, reference and base locations, and exact occurrences persist;
// inline complex members reject even at 0/0. Surviving duplicate names,
// other anonymous simple types, excluded member shapes, and other scalar types
// return located diagnostics and no Schema. Other local owners remain gated.
// ValidateInstance rejects modeled all
// particles; GenerateGo returns nil output with an unsupported diagnostic.
// In supported direct choices, direct sequences, and bounded
// extensions, local declared, named, inline, and anonymous restrictions in the
// integer/negativeInteger branch are admitted at the mapped non-0/0 boundary
// when their effective atomic kind is integer or negativeInteger through named,
// forward, imported, included, and chameleon chains. Those shapes also admit
// explicit built-in and supported named nonNegativeInteger particles. Built-in,
// named-effective, and anonymous-inline negativeInteger forms in those shapes
// remain queryable. Bounded list/union direct sequences validate negativeInteger
// as an atomic sibling; other validation paths and GenerateGo reject it. Built-in
// and named effective-long particles in those shapes remain query-only and
// consumer-rejected.
// Direct named-complex choices and sequences admit built-in and named effective
// positiveInteger and nonPositiveInteger locals as query-only particles with exact
// inherited or narrowed bounds.
// Anonymous positiveInteger/nonPositiveInteger derivatives, and inline/anonymous
// long/int/short/byte/unsignedLong/nonNegativeInteger are excluded when mapped non-0/0: ParseSchema returns a located
// FeatureSchemaSyntax/FailureUnsupported/UnsupportedSchemaSyntaxCode/ErrUnsupported
// diagnostic at the type, facet, or element Loc and no Schema. Nested-particle
// exclusions use the nested-particle Loc. Where occurrence grammar permits it,
// a resolved 0/0 local term omits after applicable gates.
// Inline/anonymous long/int/short/byte/unsignedLong/nonNegativeInteger are mapped schema exclusions at their
// type/simpleType Loc; supported direct choices, direct sequences, and bounded
// extensions admit built-in and named-effective
// long/int/short/byte/unsignedLong/nonNegativeInteger as query-only forms.
// The written base QName/base Loc, use-site/type/facet Locs,
// named ID versus built-in zero identity, ownership, and resolved facts remain
// separate. Built-in int retains intrinsic inclusive bounds
// [-2147483648,2147483647] without synthetic bound locations or component IDs;
// built-in short retains [-32768,32767] with no source bound Loc or component ID;
// built-in byte retains [-128,127] with no source bound Loc or component ID;
// built-in unsignedLong retains intrinsic inclusive bounds
// [0,18446744073709551615]; built-in nonNegativeInteger retains intrinsic
// minInclusive=0 without a source Loc; built-in positiveInteger retains
// minInclusive=1 without a source Loc or component ID; built-in nonPositiveInteger
// retains maxInclusive=0 without a source Loc or component ID; built-in negativeInteger retains
// maxInclusive=-1 with no source facet Loc or component ID; named-effective particles retain exact narrowed,
// inclusive/exclusive bounds, integer enumeration/digit facets, source locations,
// identities, graph provenance, and exact occurrences. Outside bounded list/union
// direct sequences, validation rejects negativeInteger and long-family particles;
// GenerateGo rejects them with FailureUnsupported diagnostics.
// The supported anonymous Boolean/integer/decimal restriction facet subset
// remains queryable. Anonymous NCName enumeration uses ordered string-facet
// facts in supported atomic shapes, including global inline attributes, although
// IsString reports false. PrecisionDecimal enumeration also passes its facet
// gate under Compatibility/Strict11; other non-string anonymous enumerations
// return facet-located unsupported diagnostics. Global inline precisionDecimal
// restrictions remain queryable, while mapped nonzero local anonymous
// restrictions fail at the local type location with no schema. Built-in and
// supported named effective atomic NCName local declarations on named empty,
// direct choice/sequence/all/group, grouped, and direct-sequence extension owners retain
// their written type QName, target identity, type location, and copied effective
// enumeration facts. Local NCName inline restrictions, attribute refs, and
// value constraints remain excluded; NCName consumers remain unsupported.
// Independently queryable global-element refs can target built-in, named, or
// inline NCName; owning group refs reject validation and generation at RefLoc.
// Token/NMTOKEN current-state matrix: explicitly typed built-in or supported
// named local particles in direct choices, sequences, and bounded
// extensions are modeled and queryable. Named-group sequences and their one
// nested choice query built-in/named effective token/NMTOKEN locals with copied
// facts; owning group refs reject both consumers at RefLoc. Direct xs:all models
// built-in/named effective token/NMTOKEN locals; inline token/NMTOKEN locals remain excluded there,
// and both consumers reject xs:all. Only non-extension default-occurrence
// homogeneous direct choices made entirely of local token or NMTOKEN
// alternatives validate. Homogeneous direct sequences made entirely of local
// built-in or supported named token or NMTOKEN particles also validate with exact
// occurrences. Anonymous token/NMTOKEN restrictions remain unsupported for
// consumers; local token/NMTOKEN sequences and NMTOKEN choices remain
// GenerateGo-unsupported. Default-occurrence all-token direct choices generate.
// Direct element references remain
// queryable, but token/NMTOKEN reference consumers remain unsupported.
// Global inline string/token/NMTOKEN elements are the separate generation-eligible
// exception.
// Direct xs:any terms with effective ##any/strict, ##any/lax (including an
// omitted namespace with processContents="lax"), ##any/skip with explicit
// processContents="skip", and ##other/strict, ##other/lax, and ##other/skip forms,
// plus positive namespace constraints (##local, ##targetNamespace, and URI lists)
// with strict, lax, or explicit skip processing, are exposed as immutable
// WildcardParticle values.
// Named-global direct choice/sequence xs:any also admits explicit empty namespace
// lists with strict, lax, or skip processing under all policies.
// Compatibility and Strict11 also expose direct notNamespace lists with omitted or explicit
// strict, lax, or skip processing; Strict10 reports a located edition mismatch. Positive sets contain
// included namespaces; negative sets contain excluded namespaces. Both retain sorted,
// unique owner-relative values, normalized lexical forms, and exact attribute locations
// in lexical order with element and reference terms.
// Compatibility and Strict11 support symbolic ##defined and ##definedSibling on
// named-global direct choice/sequence xs:any with ##any, ##other, positive, or
// valid empty namespace sets and strict, lax, or skip processing. Explicit QNames,
// alone or mixed with one or both keywords, require namespace membership. Normalized
// token order, in-scope bindings, and sorted explicit names remain separate
// facts. An explicitly empty notQName list or explicit QName-only list may
// accompany notNamespace with strict, lax, or skip processing, retaining
// presence and location.
// An explicitly empty namespace enumeration may likewise accompany an empty
// notQName list under Compatibility and Strict11 with strict, lax, or skip processing.
// ##defined and ##definedSibling stay symbolic. Negative combinations with
// symbolic notQName require omitted or strict processing; wildcard algebra
// remains unsupported.
// Nonempty lax/skip notQName on inline, group, or extension placements
// rejects; existing strict explicit-QName placement behavior persists.
// QName-constrained derived restrictions reject.
// Nonzero wildcard particles remain unsupported to validation
// and generation consumers.
// Named global direct sequence and choice complex types also expose immutable
// anyAttribute facts for effective ##any and ##other constraints, plus empty and
// positive ##local, ##targetNamespace, and URI namespace enumerations with strict
// processing (omitted processContents defaults to strict). NamespaceConstraint
// resolves markers against the owner's effective schema namespace and returns
// copied, sorted, deduplicated effective values. Normalized lexical forms and
// exact anyAttribute, namespace, and processContents source locations are
// retained, with omitted locations zero. Attribute-wildcard validation and
// generation remain unsupported.
// Compatibility and Strict11 also admit explicit empty namespace and notQName
// lists together for strict-processing named direct choice/sequence attribute wildcards.
// Compatibility and Strict11 also retain strict/lax/skip notNamespace lists on named
// global direct choice/sequence attribute wildcards. NamespaceConstraint
// reports sorted, distinct effective exclusions; Namespace preserves the
// normalized lexical order. Empty notQName lists retain presence and location
// without excluding names. Explicit QNames retain lexical tokens, namespace
// bindings, and sorted unique exclusions after membership for all three modes.
// Negative lists with explicit QName-only notQName admit lax/skip processing;
// symbolic lax/skip, other named shapes, and negative namespace derivation comparisons
// remain unsupported. ##defined stays symbolic and may mix with member QNames.
// Compatibility and Strict11 also expose negative notNamespace with omitted
// (effective strict), explicit strict, lax, or skip processContents on a
// global element's anonymous complex type when it
// contains exactly one written, default-bound empty sequence and no attribute
// uses. Strict and lax require absent notQName; skip admits an explicitly empty
// list. Absent and explicitly empty notQName lists remain distinct; the latter
// retains presence, normalized lexical form, namespace bindings, and Loc.
// The sequence remains queryable with its source Loc and empty terms; wildcard
// lexical order, sorted effective exclusions, adopted target namespace, and
// wildcard locations use the same immutable views.
// A missing or nonempty sequence, nondefault bounds, uses, other wildcard
// constraints, and Strict10 remain unsupported. Validation and generation
// reject this inline wildcard with located diagnostics and no output.
// Compatibility and Strict11 named-global direct choice/sequence strict
// anyAttribute wildcards admit explicit QNames alone, symbolic ##defined alone,
// or both in notQName. Absent or positive namespace constraints admit these
// forms subject to explicit-QName membership; an empty namespace enumeration
// admits the keyword alone. Negative notNamespace constraints also admit these
// strict forms. Tokens retain lexical order and duplicates;
// expanded explicit exclusions are sorted and unique. QName membership
// precedes publication, including when the owner particle omits at 0/0.
// After those gates, effective 0/0 sequence, choice, child, and wildcard ranges
// map to absence. Non-0/0 integer/decimal choice and alternative ranges are
// queryable; direct-choice repetition validation remains unsupported. Direct
// choices made entirely of local Boolean elements use
// built-in xs:boolean or named Boolean restrictions; mixed Boolean/numeric
// choices remain unsupported.
// Local precisionDecimal forms are distinct. Under Compatibility/Strict11, a
// local element declared with built-in `type="xs:precisionDecimal"` or a named
// type whose effective facets are precisionDecimal is admitted in direct
// sequences with exact occurrences, default-occurrence direct choices, and
// bounded attribute-free extension choices. In choices, the owner and mapped
// precisionDecimal alternatives require default occurrences; non-precision alternatives
// may retain non-default query-only ranges. An inline anonymous
// `<xs:simpleType><xs:restriction base="xs:precisionDecimal">` restriction is
// schema-unsupported when mapped; mapped nonzero anonymous restrictions remain
// unsupported. Strict10 returns a located
// FeatureDatatypeFacets/FailureUnsupported/ErrUnsupported policy-mismatch
// diagnostic before 0/0 omission for either mapped form, including zero. Under
// Compatibility/Strict11, mapped non-default precisionDecimal choice/alternative
// ranges are schema-unsupported. PrecisionDecimal-only direct sequences with
// typed locals or global refs validate with exact occurrences; bounded
// list/union sequences also admit anonymous atomic precisionDecimal ref targets.
// Non-extension default-occurrence typed direct choices validate. Extension
// choices and other local anonymous consumers remain query-only or rejected;
// GenerateGo rejects global and local precisionDecimal targets, including
// named-effective, inline, anonymous, and admitted extension shapes.
// Supported local anonymous atomic restrictions are limited to
// Boolean/integer/decimal/negativeInteger across direct choices/sequences,
// bounded extensions, and named-group direct sequences/one nested choice;
// named direct xs:all admits all four as inline members.
// Extension choices remain attribute-free, while direct-sequence extensions
// may also have local uses. Local anonymous
// Boolean/integer/decimal/negativeInteger restrictions remain queryable; bounded
// list/union direct sequences validate anonymous integer/negativeInteger siblings,
// while other direct validation paths and generation reject them;
// mapped local anonymous string/token/NMTOKEN/precisionDecimal restrictions remain
// schema-unsupported when nonzero. Global inline-element atomic precisionDecimal
// restrictions remain query targets only under Compatibility/Strict11; Strict10
// rejects them before validation. Standalone anonymous atomic precisionDecimal roots
// reject validation; global references to them validate beside bounded list/union
// sequences and in precisionDecimal-only direct sequences. Generation rejects
// both. Bounded inline list/union roots
// validate under admitting policies and remain generation exclusions.
// Global element inline complex types accept unqualified mixed="false" and
// mixed="0", with XML whitespace collapse, as omission under Compatibility,
// Strict10, and Strict11 where the body is already supported. They expose no
// lexical-presence fact. True/1 returns located unsupported diagnostics with
// the selected edition's specification reference; malformed Boolean values
// return located invalid diagnostics with their lexical cause. Both return no
// Schema.
// Global elements with supported inline complex types also accept unqualified
// abstract="false"/"0" and nillable="false"/"0" after XML whitespace collapse
// as omission under every policy. True/1 stays located unsupported, and malformed
// Boolean values stay located invalid with their lexical cause; neither returns
// a Schema.
// Otherwise-supported global elements without an authored type expose immutable
// declaration views with IsUntyped, effective abstract/nillable values, and
// authored attribute locations. Omitted, false/0, and true/1 values are
// supported under every policy. The declared QName, type ID and type reference
// remain absent; no synthetic anyType component is published. An explicit
// empty or XML-whitespace-only block retains its location and overrides
// blockDefault. Nonempty effective block remains unsupported. ValidateInstance
// rejects untyped roots and references with located unsupported diagnostics;
// GenerateGo rejects them with nil output.
// On supported global inline complex types, unqualified defaultAttributesApply
// true/false/1/0 is inert under Compatibility/Strict11 after XML whitespace
// collapse. Strict10 reports a located edition mismatch; malformed Boolean
// values are located invalid input. Schema defaultAttributes stays unsupported.
// No presence fact is retained, and existing shape and consumer limits apply.
// Supported inline complex types expose stable anonymous ComplexTypeID nodes,
// exact ordered sequence/reference particles, and attribute uses without
// entering the global component walk. Selected inline precisionDecimal sequences
// and attribute uses validate; GenerateGo still rejects inline complex types.
// Named or inline global precisionDecimal
// list/union elements and direct-sequence local/ref links retain immutable
// variety, ordered item/member facts, locations, and identities. Global inline
// anonymous precisionDecimal atomic declarations retain query facts and identities.
// Particle-plus-use bodies, attribute-only bodies, and scalar simpleContent
// extensions expose ordered defensive
// local, referenced, and anonymous-inline AttributeUse facts. Supported local
// anonymous atomic uses retain AnonymousID/NodeID. Named and global inline
// complexContent grouped extensions with local uses compose a direct opaque
// named-group reference, ordered uses, and a supported named empty base. The
// named zero-use sequence-base form is described below. Direct-sequence
// extensions with local uses admit named and global inline complex owners and
// compose supported ordered members over the same base. Inline owners retain anonymous identity,
// non-ID atomic local and referenced uses, and inherited wildcard facts.
// Validation and generation reject inline complex-content extensions even when
// zero occurrences and prohibited uses leave no effective particle or uses.
// Broader attribute-bearing
// extensions remain unsupported. Top-level direct model-group references on
// complex types require supported named complex owners. Global inline direct-group
// owners remain unsupported, including applicable 0/0 occurrences. Local and referenced
// global targets admit Boolean/integer/decimal plus policy-gated precisionDecimal.
// Named complex owners with empty, direct choice, direct sequence, direct all, direct-group, grouped
// extension, or direct-sequence extension bodies admit built-in or facet-free
// named effective xs:ID local uses for queries.
// Named empty, direct-choice, direct-sequence, direct-all, direct-group, and
// direct-sequence-extension owners, plus named G0 grouped extensions over
// supported empty/use-free bases, admit built-in and facet-free named effective
// xs:QName local uses for queries.
// Named empty, direct choice, direct sequence, and direct all owners admit
// built-in and facet-free named effective xs:language and xs:anyURI local
// declarations. Named direct-sequence extensions over supported use-free empty
// bases admit these same types, as do named grouped extensions and named
// direct-group owners.
// These ordered query-only AttributeUse
// facts apply under every language policy. Inline restrictions, attribute
// refs, local default/fixed values, and owners beyond these named cases and the
// anonymous ref-sequence extension below remain unsupported; consumers reject.
// Named empty, direct choice, and direct sequence owners also admit built-in
// and named effective atomic xs:token and xs:NMTOKEN local declarations,
// retaining copied whitespace and enumeration facts. Named direct-sequence
// extensions over supported empty use-free bases admit these same types;
// named grouped extensions admit direct built-ins and named effective xs:token/xs:NMTOKEN.
// Named direct-group owners admit built-in and named effective atomic xs:token
// and xs:NMTOKEN uses. They also admit built-in and named effective atomic
// xs:NCName and xs:normalizedString local declarations, retaining the opaque
// group reference and completed type facts; consumers reject them.
// Global-element inline complexContent extensions over
// supported named empty bases also admit built-in xs:token and xs:anyURI local
// declarations when the direct sequence contains only global element refs.
// Their lexical use order, anonymous owner, base, and built-in facts persist;
// consumers reject. Inline/list/union types, attribute refs, and values remain
// unsupported for these uses.
// Named empty and direct choice/sequence/all/group owners, plus named direct-sequence
// extensions over supported named empty-content bases without effective
// attribute uses, admit built-in and supported named effective atomic xs:long
// locals. Named grouped extensions over those bases admit the same types.
// Copied exact bounds and type provenance remain queryable under every policy;
// extensions retain representable inherited wildcards. Inline varieties,
// attribute refs, values, other owners,
// validation, and generation reject.
// Named empty and direct choice/sequence/all owners admit built-in and supported named
// effective atomic xs:short, xs:int, xs:byte, and xs:unsignedLong locals with exact
// bounds, digits, enumeration, and type provenance. Named direct-sequence
// extensions over supported empty use-free bases admit the same built-in and
// named atomic uses, retaining their particle ranges and inherited wildcard.
// Named grouped extensions over empty use-free bases admit the same built-in
// and named atomic uses, preserving group and inherited wildcard facts.
// Inline/list/union, refs, values, other owners, validation, and generation
// remain unsupported.
// A named global complex type with an empty body retains effective extension
// and restriction block methods under Compatibility, Strict10, and Strict11.
// An explicit empty or XML-whitespace-only block overrides blockDefault;
// ProhibitedSubstitutionsLoc points to the authored block or inherited default.
// Inline empty complex types with inherited nonempty block remain unsupported;
// authored inline block and malformed block values are invalid.
// A global element naming the empty type remains unsupported at @type
// before instance validation. GenerateGo rejects the admitted standalone
// empty type; unrelated supported roots can still validate.
// Strict10 rejects a second effective ID. Global ID refs, inline ID, ID
// default/fixed/facets/lists/unions, other owners, validation, and generation
// remain unsupported.
// On attribute-bearing owners other than direct-sequence and anonymous grouped
// extensions, local
// named/inline lists with atomic precisionDecimal items and two-member unions
// of precisionDecimal then negativeInteger are admitted. Direct-sequence
// and anonymous grouped extensions admit only existing atomic local-use types.
// A named grouped extension also admits an optional direct local final declaration
// referencing the structurally matched named xs:simpleDerivationSet union/list
// for query facts. Its member and item references, enumerations, identities, and locations
// retain source order; value constraints and consumers remain unsupported.
// Other local varieties remain unsupported. Strict10 rejects
// precisionDecimal by policy. AttributeReferenceUse retains QName, RefLoc, TargetID,
// and effective use. Explicit form or attributeFormDefault selects qualified or
// unqualified local names; XSD 1.1 local targetNamespace selects a namespace only
// when it matches the containing targetNamespace; missing/mismatched values are
// invalid, and Strict10 reports an edition mismatch. Chameleon includes adopt
// the including target namespace.
// Anonymous local types retain AnonymousID/NodeID ownership, and returned views are
// copied. Optional/required uses are effective; prohibited uses are omitted. A valid
// referenced excluded global scalar target fails schema construction with located
// schema-syntax FailureUnsupported/ErrUnsupported at RefLoc, relates its target declaration, and
// returns no partial schema; unresolved, wrong-kind, ambiguous, and inaccessible
// references remain invalid, preserving primary ref/type/base Locs and related
// candidate/target locations. SimpleContent restrictions remain unsupported.
// Supported scalar extensions retain base, type, and ordered-use locations with
// a nil particle. Boolean/string/integer/decimal bases work under every policy;
// precisionDecimal requires Compatibility/Strict11. Named attribute-free owners
// also query built-in or supported named effective atomic xs:normalizedString/xs:token/xs:NMTOKEN
// with copied facets and base identity; ValidateInstance and GenerateGo reject
// those uses. Local
// value/default/fixed semantics and attributeGroup expansion remain unsupported.
// Compatibility/Strict11 admit inheritable=false/0 as omission on named local
// declarations in direct named empty/all/choice/sequence/group complex types and
// named grouped or direct-sequence extensions, and supported name-bearing
// non-ID locals of anonymous global-element inline grouped or direct-sequence extensions.
// Strict10 rejects it; true/1 and explicit inheritable on ref uses reject.
// Other anonymous inline, simpleContent, and attributeGroup owners remain excluded.
// Validation supports local precisionDecimal atomic and bounded
// variety uses on direct empty-content roots and direct sequences of global
// element references to inline or named complex targets or named local complex
// targets. ValidateInstance and GenerateGo reject grouped and direct-sequence
// complexContent extensions with located unsupported diagnostics, even when
// 0/0 or prohibited uses leave no effective particle or use.
// SimpleContent text uses built-in string only
// with selected local precisionDecimal uses, or built-in/named effective
// precisionDecimal. Named effective string remains excluded. Generation rejects these forms.
// Attribute-free named simpleContent extensions also expose built-in/named
// facet-free language and anyURI base facts; validation and generation reject them.
// Element-reference matrix: element-reference particles in local content and
// named groups are queryable immutable facts. Resolution retains QName, RefLoc,
// TargetID, lexical order, and exact occurrences without target-type gating.
// ValidateInstance consumes supported non-extension default-occurrence
// direct-choice references to built-in or named global Boolean, integer, or
// decimal targets without identity constraints. GenerateGo consumes those
// direct-choice references and also default-occurrence direct-sequence references
// to global built-in or named integer and decimal targets. It retains the
// sequence's lexical order and omits standalone wrappers for referenced elements.
// ValidateInstance also admits exact-occurrence direct precisionDecimal-only
// sequence references to built-in, named, or inline anonymous global targets;
// GenerateGo rejects those sequence references.
// ValidateInstance also admits bounded direct-sequence references to global
// inline or named complex targets with local precisionDecimal atomic/variety
// uses or precisionDecimal simpleContent without uses, including repeated refs
// with supported child occurrence ranges. Direct-sequence references to
// admitted global precisionDecimal list/union elements, built-in/named
// negativeInteger, or anonymous string/integer/negativeInteger/precisionDecimal
// targets validate under the bounded variety gate; GenerateGo rejects these
// sequences.
// Constrained targets remain queryable; validation rejects at the instance use
// Loc with the first constraint Loc related. GenerateGo rejects target
// classification at the reference Loc; identity-constrained global elements
// reject at the first constraint Loc with no output.
// References to global `nonNegativeInteger` remain queryable without target-type
// gating; direct-choice and sequence consumers reject them with located
// unsupported diagnostics and nil GenerateGo output.
// Outside bounded variety sequences and selected element-reference forms above,
// anonymous targets, substitution, nested, recursive, and broader forms are consumer
// exclusions; query references retain their resolved facts. Direct model-group
// references retain ordered facts and TargetID. Named global model-group choices
// and sequences admit direct, acyclic references to supported named choices or
// sequences alongside element references. Their members remain opaque. A named
// sequence may retain one nested choice. A named choice may retain one nested
// sequence. Both keep supported element and group refs with exact bounds.
// A global element's anonymous complexContent extension over a supported named
// empty-content base may retain one nested choice of global element refs, one
// nested sequence of a default 1/1 group ref followed by an element ref, or
// both in that order within its direct sequence. Both keep exact occurrences,
// ordered resolved targets, source locations, and the inherited base wildcard;
// refs and base cycles are checked before 0/0 omission. Broader nested
// sequences, direct nested groups, wildcards, local declarations, deeper
// nesting, other owners, and attributes combined with these forms reject.
// Validation and generation reject the admitted extension.
// Named sequences and their one nested choice retain explicitly typed built-in
// or named atomic integer/string/token local elements and built-in/named
// effective atomic NCName locals (existing enumeration restrictions only),
// with copied type facts, QName, source location, and exact bounds. Owning
// group refs reject both consumers at RefLoc. Chameleon
// unprefixed named type references adopt the effective namespace; standalone
// documents retain no namespace. Differing types for one expanded name fail;
// unresolved attribution is explicitly unsupported. Inline anonymous
// Boolean/integer/negativeInteger/decimal atomic restrictions with the existing
// facet subset retain base,
// effective facets, locations, and anonymous node IDs without a component ID
// or Walk entry. Inline simple 0/0 leaves omit only after supported semantic
// resolution; untyped 0/0 leaves omit after their checks. Invalid base/facet
// dependencies, policy failures, and unsupported resolver/facet exits diagnose
// before omission and publish no Schema. Other nonzero inline kinds,
// untyped locals, deeper compositors, and broader model-group references reject.
// Direct/indirect named-group cycles fail schema admission with invalid XSD3062
// at the closing ref and related path; no Schema is published. Reference targets
// are resolved and traversed before an effective 0/0 term is omitted.
// Top-level direct model-group references on named complex types and bounded
// attribute-free extensions over named empty-content bases or named
// complexContent/restriction over built-in xs:anyType with representable
// ##other/lax wildcards are queryable as exact immutable facts without expanding
// target members. Direct model-group references retain `RefLoc`/`TargetID`.
// Consumers reject retained attributes at the first authored use Loc before a
// present group RefLoc; with no earlier gate, they reject the group at RefLoc.
// A named zero-use direct-group extension may also name a completed direct
// default 1/1 sequence base, or an empty-base sequence extension with that
// sequence, containing exactly one 0/1 global element reference. The two
// authored particles retain their own locations and bounds. `Particle` shows
// the declaration's own particle; `BaseReference` links the inherited source.
// The phase-local effective composition has no
// fabricated source location. Supported base wildcards retain provenance;
// deeper chains, other nonempty bases, and consumers remain unsupported.
// A named grouped extension may also use an immediate completed
// sequence-extension base with a default 1/1 sequence, exactly one 0/1
// global-element ref, and exactly one optional direct local ID use. Its own
// ordered uses compose after the inherited ID; duplicate effective names and
// a second effective ID in Strict10 fail before publication. AttributeUses
// returns each declaration's authored slice; BaseReference links inherited facts.
// The copied inherited-ID chain has optional direct final:xs:simpleDerivationSet
// and name:xs:NCName uses. Named effective xs:short/xs:int/xs:byte/
// xs:unsignedLong grouped uses require empty/use-free bases. Consumers still
// reject the inherited-ID chain.
// Named and global-element inline complexContent restrictions expose completed
// named empty, attribute-only, direct, extension, or restriction bases with nil
// effective particle and zero effective attribute uses. Derived wildcards need
// explicit namespace and processContents: namespace must be a subset of the
// base ##any, ##other, or positive namespace set, and process equal or stronger.
// Inherited ##other keeps its declaring namespace through empty extensions;
// XSD 1.0 requires equal ##other exclusions, while XSD 1.1 and Compatibility
// permit exclusion-set containment.
// The base reference retains its ID, QName, and source Loc. Grouped and
// simple-content bases, other nonempty/use-bearing bases, richer derived
// particles, base group refs, notNamespace, and notQName
// remain schema-unsupported; validation and generation reject admitted bodies.
// Attribute-use grouped extensions over supported named empty bases resolve
// the direct group before ordered local uses and base. Effective 0/0 omits the
// group, and prohibited uses may leave no effective uses. The named zero-use
// sequence-base form above follows the same group-first and 0/0 order.
// For reachable empty-base grouped consumer paths, the first authored use Loc
// precedes a present group RefLoc, then the extension Loc. Inline owners reject
// at the instance root or global element as described below. A typed global
// root for the copied inherited-ID chain fails schema admission at @type
// (XSD3003), before either consumer can receive that schema.
// Default-bounded sequences of supported built-in/named integer/decimal or
// all-Boolean particles are emitted as ordered Go struct fields. Local anonymous
// Boolean/integer/decimal/negativeInteger particles retain query facts;
// generation rejects them. Repeated-field generation and direct-choice
// repetition remain unsupported.
// Bounded complexContent/extension over named empty-content complex bases,
// including the supported named `complexContent/restriction` over `xs:anyType`,
// retains extension/base identities, locations, and inherited representable
// `##other`/`lax` wildcard facts. The grouped form also retains ordered
// AttributeUse facts and never expands the referenced group's members.
// Named complex `Final()`/`FinalLoc()` use the declaring document's
// `finalDefault` when local `final` is absent; explicit local values, including
// an empty value, override it, and effective non-empty controls retain their
// local or default source location. This does not expand validation or
// `GenerateGo` consumer support or change occurrence limits.
// An extension with a present direct choice or sequence particle retains its exact
// occurrence. A model-less extension retains its named base identity and locations
// with a nil optional particle, no occurrence, and no synthetic content.
// Ordinary direct-choice/direct-sequence target checks use element/particle
// locations and may include the anonymous type location in related facts.
// Generation checks authored AttributeUse facts first for named complex owners
// that reach that gate: the first use Loc is primary, with definition and use locations
// related. With neither authored uses nor a present group reference, extension Loc
// is primary with related complex-content/base/particle facts (and
// anyAttribute when present). Type-only generation of the copied inherited-ID
// chain rejects earlier at the openAttrs restriction (GOXSD9029), with nil
// output. An inline global extension rejects earlier at its element Loc,
// relating the anonymous type, extension, and base Locs.
// For named owners whose validation plan is reached, a present extension sequence rejects at the
// instance root before uses, retaining declaration/definition and extension
// context. Its nonstreaming choice/omitted-sequence path checks authored uses
// first, then a present group RefLoc, then the extension Loc. Reachable direct
// and empty-base grouped model-group-reference bodies follow that order:
// use diagnostics relate declaration/definition and AttributeUse locations;
// group diagnostics relate the group particle and extension context for
// validation, or group/component/reference/target for generation. These named
// owner gates add no anonymous type Loc. Inline global extensions always
// reject at the instance root before these plans, even after 0/0 or prohibited
// omission, relating the anonymous type and extension context. All return
// located FailureUnsupported/ErrUnsupported; GenerateGo returns no output.
// No copied inherited-ID rooted schema reaches ValidateInstance: its global
// element type is rejected at @type (XSD3003), so no inherited-ID use location
// or downstream validation precedence is asserted for that chain.
//
// Global built-in and named xs:nonNegativeInteger roots validate under
// Compatibility, Strict10, and Strict11 through the exact integer scalar plan.
// Runtime parsing accepts signed-zero lexical forms and compares them as zero.
// It preserves arbitrary precision, schema-owned bounds, enumeration, and their
// located diagnostic causes.
//
// ValidateInstance supports one complete instance rooted at a global element
// declared as direct xs:string or a named/anonymous restriction with effective
// xs:string atomic kind, or built-in/named xs:boolean/xs:token/xs:NMTOKEN/
// xs:integer/xs:nonNegativeInteger/xs:byte/xs:short/xs:int/xs:long/xs:unsignedLong/xs:decimal
// under all policies, or built-in/named xs:precisionDecimal under Compatibility
// or Strict11, or as a supported local-attribute complex root or bounded
// direct sequence of global complex refs or named local complex targets.
// Global unsignedLong roots apply exact bounds and facets; Strict10 requires
// digits-only lexical values, while Compatibility and Strict11 admit leading
// plus signs and signed zero.
// Global inline unsignedLong roots reject validation.
// Named/inline global precisionDecimal lists and bounded unions validate under
// Compatibility/Strict11. Selected local uses admit precisionDecimal atomic,
// precisionDecimal-item list, or precisionDecimal/negativeInteger union types;
// simpleContent text uses built-in string with those uses or built-in/named
// precisionDecimal.
// Other supported named global complex types have one direct
// Boolean-only sequence of local built-in xs:boolean or facet-free named Boolean
// restriction elements, one direct integer/decimal sequence of local built-in or
// named elements, one homogeneous token/NMTOKEN sequence of local built-in or
// supported named token/NMTOKEN elements, one direct precisionDecimal-only
// sequence of exclusively local built-in/named elements or exclusively global
// element references under
// Compatibility/Strict11 (also on inline complex roots, including references
// to anonymous precisionDecimal restrictions), or one direct choice
// whose scalar alternatives use default occurrences and contain local built-in or named
// Boolean, token, NMTOKEN, integer, decimal, or precisionDecimal elements, or, in
// non-extension direct choices, default-occurrence references to global Boolean,
// integer, or decimal elements without identity constraints. Constrained roots
// and referenced targets reject validation at the instance use Loc, relating
// the first constraint Loc.
// Scalar direct local sequences match expanded names in lexical declaration
// order and honor exact finite, unbounded, and above-`uint64` outer and child
// occurrence ranges under Compatibility, Strict10, and Strict11. Direct
// list/union sequences admit typed local string, integer, negativeInteger, or
// precisionDecimal siblings; anonymous local integer/negativeInteger siblings;
// and global element refs, including supported anonymous string/integer/
// negativeInteger/precisionDecimal targets.
// Outer occurrences must default; child ranges remain exact. Selected
// local precisionDecimal atomic/variety attribute sequences likewise honor
// child ranges and require default outer occurrences; other outer ranges
// return a located unsupported diagnostic. List items split collapsed XML
// whitespace, including an empty list; union members run in declared order
// and retain the selected value semantics. Each child's structure check
// precedes its scalar text check; the first encountered failure retains
// instance and related schema locations.
// PrecisionDecimal-only sequences accept expanded-name xsi:schemaLocation as
// a non-resolving hint. Order XSD4010, unexpected-child XSD4011, and occurrence
// XSD4012 diagnostics differ from scalar lexical and facet failures.
// Outside bounded list/union sequences, mixed scalar-family sequences,
// direct-choice repetition, and excluded particle/target shapes remain unsupported.
// Admitted local built-in/named long/int/short/byte/unsignedLong/
// nonNegativeInteger particles and direct named-complex choice/sequence
// built-in positiveInteger/nonPositiveInteger and named effective
// positiveInteger/nonPositiveInteger locals, including direct named-complex
// all members, remain query-only;
// ValidateInstance and GenerateGo reject surviving terms. Global unsignedLong
// refs remain query-only; nonzero inline
// unsignedLong locals fail schema admission. NegativeInteger also validates as
// a bounded variety sibling.
// Direct-choice reference consumers exclude precisionDecimal and anonymous
// targets; precisionDecimal-only direct sequences admit atomic global targets.
// Mixed local Boolean/numeric, token/non-token, or NMTOKEN/non-NMTOKEN choices or sequences are unsupported. Nonzero
// wildcard-bearing particles are explicit unsupported
// behavior in both consumers; absent 0/0 wildcard terms do not enter those
// gates. Scalar elements contain only character data. Global token values and
// supported local token/NMTOKEN choices and token/NMTOKEN sequences
// collapse XML whitespace before effective enumeration comparison without
// changing retained schema facts. Global NMTOKEN values and homogeneous local
// sequences made entirely of built-in or supported named NMTOKEN particles
// collapse XML whitespace and enforce the repository XML NameChar policy.
// Those sequences validate with exact occurrences and NMTOKEN value-space rules;
// their GenerateGo consumers remain unsupported. Global roots with effective
// xs:string atomic kind normalize instance text with effective whiteSpace,
// then compare enumeration values interpreted by each declaration's base type;
// violations retain text and related schema locations. Local atomic string
// particles retain their written
// QName, resolved named identity, immutable type/facet facts, locations, and exact
// occurrences in direct choices, sequences, and supported bounded extensions.
// They validate beside bounded list/union in direct sequences; other consumer
// paths reject them. Other list/union shapes, broader particles,
// and unimplemented semantics remain explicit unsupported behavior.
// Supported global attribute declarations are query-only. Compatibility,
// Strict10, and Strict11 admit built-in or supported named atomic xs:boolean,
// xs:integer, xs:decimal, xs:normalizedString, xs:token, xs:negativeInteger,
// xs:positiveInteger, xs:nonPositiveInteger, xs:language, xs:NCName, xs:anyURI, xs:ID,
// xs:long, xs:int, xs:short, xs:byte, xs:unsignedLong, and facet-free xs:QName. Integer-derived
// types retain copied exact bounds. One inline simpleType may instead declare a
// restriction, list, or union. Its named and anonymous item/member references
// retain lexical order. Top-level atomic xs:normalizedString restrictions admit;
// list/union xs:normalizedString members reject, while xs:string admits only
// below the top type. Effective enumerated NCName
// list items and union members, whether named, anonymous, or inherited,
// reject with located unsupported diagnostics and no Schema; facet-free
// NCName members remain queryable. InlineSimpleType() and
// TypeReference() expose immutable anonymous identities, source/variety/facet
// locations, copied facets, ordered references, and effective final/FinalLoc
// including the containing document's finalDefault. Built-in or supported named
// xs:precisionDecimal is admitted for type/value queries only under
// Compatibility or Strict11; Strict10 rejects it at the type Loc with the
// FeatureDatatypeFacets/FailureUnsupported/XSD3030/ErrUnsupported policy
// diagnostic; inline precisionDecimal leaves are type-only under those policies.
// A type attribute and inline child conflict. Unresolved, invisible, ambiguous,
// wrong-kind, and cyclic member references report located errors without a Schema.
// Declared xs:string, xs:NMTOKEN, xs:nonNegativeInteger, other excluded built-ins,
// and named list/union attribute types remain unsupported. Supported global
// xs:normalizedString references retain effective enumeration and whiteSpace.
// Built-in and named atomic local uses on supported named complex owners expose
// those facts; inline/ref/value forms and consumers reject.
// Built-ins and named references inheriting the intrinsic facet expose unlocated
// replace; named restrictions may expose authored collapse and its source Loc.
// Built-in references have no synthetic ID.
// Unsupported local attribute types
// without default/fixed report FailureUnsupported/UnsupportedSchemaSyntaxCode/
// ErrUnsupported at type Loc. Local default/fixed reports at value Loc before
// type mapping. A typeless local declaration reports at declaration Loc unless
// default/fixed is present; an inline type without a local value constraint reports
// at simpleType Loc. A referenced excluded global use reports at RefLoc with the
// target declaration related. Invalid syntax, edition/policy mismatches, and
// resolution/reference failures retain their existing diagnostic, specification
// reference, cause, and precedence. Unsupported forms return no Schema.
// Type admission is separate from value-constraint support: only Boolean,
// integer, negativeInteger, nonPositiveInteger, positiveInteger, long, int, short, byte, unsignedLong, decimal, token, and precisionDecimal constraints are
// supported. Built-in and supported named negativeInteger, nonPositiveInteger, positiveInteger, long, int, short, byte, and unsignedLong default/fixed values
// use exact IntegerValue and effective integer facets under all three policies. For
// an admitted type, an individual unsupported default or fixed is
// FailureUnsupported/UnsupportedSchemaSyntaxCode/ErrUnsupported at its value
// Loc; an invalid supported value is FailureInvalid/XSD3036 at its value Loc
// with its lexical/facet cause. Default plus fixed is FailureInvalid/XSD3010
// with fixed Loc primary and default Loc related, and no Schema. Built-in
// xs:long, xs:int, and xs:unsignedLong have intrinsic inclusive bounds
// [-9223372036854775808,9223372036854775807], [-2147483648,2147483647],
// and [0,18446744073709551615]; named references retain the written QName/type Loc,
// exact effective integer facets/bounds (including narrowed or exclusive bounds),
// facet/variety locations, provenance, ownership, and named target identity; built-in
// references have no synthetic ComponentID. TypeReference().IntegerBounds()
// returns copied effective bounds for both kinds of integer reference.
// Admitted unsignedLong values require digits-only spelling under Strict10; Compatibility
// and Strict11 permit an optional sign, including negative zero. Constraints
// retain the collapsed lexical spelling and exact value without narrowing.
// Admitted global precisionDecimal constraints retain zero or one optional default/fixed
// AttributeValueConstraint; type-only declarations return no value constraint.
// ValueConstraint() copies kind, collapsed lexical spelling, source Loc, and
// exact defensive StrictPrecisionDecimal through PrecisionDecimalValue only
// when present. Inline global restriction/list/union facts have no default/fixed;
// either constraint is unsupported at its source Loc. Global attribute-declaration
// validation and generation remain unsupported; supported local anonymous atomic
// AttributeUse facts remain queryable.
// GenerateGo matrix: under Compatibility, Strict10, and Strict11, global
// built-in and named-typed nonNegativeInteger element declarations and
// standalone named atomic nonNegativeInteger simple-type components in the
// resolved graph generate only when element declarations have no identity
// constraints; standalone simple-type components have no element facts.
// Element declarations cover direct, named, forward, included, imported, and
// chameleon forms and must be ordinary: abstract=false, nillable=false, and no
// identity constraints. The abstract/nillable gate applies only to global
// element declarations; either
// flag true is unsupported by GenerateGo with FailureUnsupported/GOXSD9029 and
// nil output. Built-in nonNegativeInteger element fields and standalone named
// nonNegativeInteger declarations use StrictInteger; named-typed element fields
// use the generated named type.
// Built-in canonical facts require integer kind/version,
// fractionDigits exactly 0 and fixed, no totalDigits, and exactly minInclusive=0
// with no other bounds. Named restrictions may retain schema-owned bounds/facets;
// malformed/stale built-in or named facts fail closed as FailureInternal/GOXSD9030
// with nil output. Named final, atomic-restriction-variety, and effective-facet
// gates reject unsupported forms with FailureUnsupported/GOXSD9029 and no output.
// Standalone named atomic-long/int/unsignedLong types and direct or named
// global long/int/unsignedLong elements generate under all three policies.
// Built-in fields and standalone named declarations use StrictInteger; named
// fields use their generated type.
// Effective facets retain exact bounds, locations, and named identities.
// Built-in long bounds are [-9223372036854775808,9223372036854775807]; int
// bounds are [-2147483648,2147483647]; unsignedLong bounds are
// [0,18446744073709551615], all inclusive with fixed fractionDigits=0.
// Malformed or stale long/int/unsignedLong facts yield
// FailureInternal/GOXSD9030 and nil output.
// Supported global built-in/named Boolean/integer/decimal and effective
// xs:string-atomic/token/NMTOKEN simple-type components and global element
// declarations generate, as do global inline-element string/token/NMTOKEN
// declarations. Standalone named normalizedString restrictions reject.
// Non-extension default-occurrence direct-choice references to
// global built-in/named Boolean, integer, or decimal targets are generation-
// eligible only when targets have no identity constraints. Default-occurrence
// direct-sequence references to global built-in/named integer or decimal targets
// are also generation-eligible under the same target gates. Any
// identity-constrained global element, including a reference target, makes
// GenerateGo return FailureUnsupported/GOXSD9029 at its first constraint Loc
// with no output. Global attribute declarations remain query-only,
// inline-attribute consumers remain excluded, and GenerateGo rejects every
// ComponentKindAttributeDeclaration. GenerateGo also rejects retained local
// `nonNegativeInteger` particles.
// References to global `nonNegativeInteger` remain queryable
// without target gating; direct-choice and sequence consumers reject them with
// located unsupported diagnostics and nil GenerateGo output. Consumer-only
// exclusions for admitted global `nonNegativeInteger` references include
// repetition/non-default occurrences, nested/recursive/broader references,
// and anonymous targets; they are explicit unsupported behavior with located
// diagnostics and no GenerateGo output. `nonNegativeInteger` attributes/value
// constraints are schema-admission exclusions with located diagnostics and no
// schema. Global inline/anonymous `nonNegativeInteger` element/type declarations
// retain schema/query facts; GenerateGo and ValidateInstance reject them with
// their existing diagnostics.
// Standalone global inline-element Boolean/integer/decimal declarations and global
// element/type negativeInteger/nonPositiveInteger/positiveInteger and
// language/NCName/anyURI/ID declarations retain schema/query facts but their root
// validation and generation consumers reject.
// Direct built-in and supported named atomic-byte global roots validate;
// global inline byte roots and admitted local/reference byte uses reject validation.
// Nonzero local inline byte particles reject schema admission; valid 0/0 omit
// after applicable gates. Standalone named effective-byte simple types and
// direct or named global byte elements generate under every policy. Built-in
// fields use StrictInteger; named fields use their generated named type.
// Exact inclusive [-128,127] bounds and effective named facets are checked
// before output; malformed facts yield FailureInternal/GOXSD9030 and nil output.
// Inline global byte elements, local/choice/sequence/reference consumers,
// and global byte attributes remain unsupported for generation.
// Direct built-in and supported named atomic-short global roots validate;
// global inline short roots and admitted local/reference short uses reject validation.
// Nonzero local inline short particles reject schema admission; valid 0/0 terms
// omit after applicable semantic gates. GenerateGo rejects short-bearing components.
// Direct built-in and supported named atomic-int global roots validate;
// global inline int roots and admitted local/reference int uses reject validation.
// Nonzero local inline int particles reject schema admission; valid 0/0 terms
// omit after applicable semantic gates. GenerateGo rejects global inline int,
// local int particles, int references, and int attributes with located
// unsupported diagnostics and nil output.
// Direct built-in and supported named atomic-long global roots validate;
// global inline long roots and admitted local/reference long uses reject validation.
// Nonzero inline local long particles reject schema admission; valid 0/0 omits.
// Built-in/named local long particles remain query-only; choice/sequence and
// reference consumers reject them. Global long attributes remain query-only;
// GenerateGo rejects those and global inline long elements with located
// unsupported diagnostics and nil output.
// This consumer boundary does not widen the global attribute type or
// value-constraint model described above.
// Built-in xs:short has inclusive [-32768,32767] bounds without a component ID
// or bound Loc; named restrictions retain exact effective bounds.
// Built-in xs:byte has inclusive [-128,127] bounds without a component ID
// or bound Loc; named restrictions retain exact effective bounds.
// Local built-in/named Boolean/integer/decimal particles generate only in
// default-occurrence all-Boolean/numeric direct choices and default-bounded
// direct sequences.
// All-token direct choices also generate: built-in alternatives use string and
// supported named restrictions use their generated type. Local
// long/int/short/byte/unsignedLong/nonNegativeInteger/negativeInteger, string,
// anonymous, NMTOKEN and mixed-token generation, repeated/non-default
// particles, and anonymous generation targets remain unsupported; numeric integer/decimal
// mixtures remain supported.
package goxsd9
