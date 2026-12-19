package treelinks

// Treelinks stores a set of links and gets embedded in a larger struct that
// represents a node in some kind of object graph of DB-persistable object;
// the links are pointers to the other objects (i.e. structs) in memory,
// but when they are persisted to the DB or read back in, UUIDs are used.
//
// In simplest (and initial) usage, the fields for parent, previous peer, and
// next peer can be persisted and are sufficient to rebuild a tree when read
// back in. In later usage, two enhancements are provided for:
//   - Fields for first kid and last kid can be persisted, which provides
//     redundancy when maintaining and rebuilding a tree, providing robustness.
//   - These treelinks can also be provided for other "directions", and not
//     just for the kind of default tree that grows "downward", as for a
//     filesystem or a markup document. Other directions can support things
//     like incoming links and metadata facets and versions. This concept is
//     being developed under the name "Quadranode".
//   - Implementation note: When a tree structure is built that extends upward,
//     with the root at the bottom, maybe some of these field names should be
//     aliased to avoid confusion, since "up" & "down" are reversed, and in a
//     way, so are "parent" and "kid".
//
// A Treelinks has, in additon to the parent and peer links, additional fields:
//   - outerOwner, a pointer to a larger struct that embeds the Treelinks; this
//     lets code for maintenance and building and rebuilding focus on just the
//     Treelinks, without worrying about methods "bubbling up" to be methods of
//     enbedding structs.
//   - level, a number that starts at zero for the root node.
//   - OID is NOT defined here: it is defined "one level up" in package [nork],
//     such that a [nork.Nork] can manage multiple sets of Treelinks. An OID is
//     a unique identifier and database index and reference, and is discussed
//     in more detail in package [oid].
//
// About the fields of Treelinks:
//   - fields prnt prev next are each a single item
//   - prnt is for a single parent (iff it fits conceptually): tipicly thought
//     of as "Up", but should get rendered to the left, like in NexSTEP
//   - kids are ordered child nodes and outgoing links: tipicly thought of as
//     "Down", but should get rendered to the right, like in NexSTEP
//   - usrs are referrers (like in a ToC or ditamap) and incoming links: tipicly
//     thought of as "Up", but should get rendered to the left, like in NexSTEP
//   - tags are metadata tags/facets: should get rendered as coming in from
//     above (can include properties ?)
//   - vers are previous versions (should get rendered below, and as a stack)
//     (represented simply, as a list, not as a tree)
//
// .
type Treelinks struct {
	outerOwner Treelinkser  // not: ~Treelinks, which is a constraint
	prnt       *Treelinks   // left: optional: shown at top of L-H list
	prev       *Treelinks   // previous sibling, or nil if is the first
	next       *Treelinks   // next sibling,  or nil if it is the last
	kid0       *Treelinks   // first kid in linked list of kids
	kidN       *Treelinks   //  last kid in linked list of kids
	usrs       []*Treelinks // left: incoming: symlinks(FSO)/referrers(CMS)
	//    tags []*Treelinks // topp: incoming: (TBS) tags/facets
	//    vers []*Treelinks // botm: versions: (TBD) is a list, not a tree
	// Level is zero-based (i.e. root Nork's is 0)
	level int
}

// ===========================
//   THESE NEXT THREE func's
//  BELONG IN (say) miscutils
// ===========================

// ZV returns the zero value for any T.
// https://www.perplexity.ai/search/717b5c69-194e-4599-88d6-2f00ee7a236a
func ZV[T comparable]() T {
	// zed is not initialized to any specific valur,
	// so it gets initialized to the "zero value".
	// Problem solved.
	var zed T
	return zed
}

// IsZV reports whether arg is the zero value for T.
// https://www.perplexity.ai/search/717b5c69-194e-4599-88d6-2f00ee7a236a
// NOTE: "==" works byte-for-byte for UUIDs cos they are an array, not a slice!
// See https://www.perplexity.ai/search/717b5c69-194e-4599-88d6-2f00ee7a236a
// .
func IsZV[T comparable](arg T) bool {
	var zed T
	return arg == zed
}

// NotZV reports whether arg is the zero value for T.
// https://www.perplexity.ai/search/717b5c69-194e-4599-88d6-2f00ee7a236a
// NOTE: "==" works byte-for-byte for UUIDs cos they are an array, not a slice!
// See https://www.perplexity.ai/search/717b5c69-194e-4599-88d6-2f00ee7a236a
// .
func NotZV[T comparable](arg T) bool {
	var zed T
	return arg != zed
}
