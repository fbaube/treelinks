package treelinks

import(
)

// As laid out at
// https://www.perplexity.ai/session/69c2e8ed-f4d5-4338-871a-912b3e88cf52
// 
// It's best to keep Treelinks simple. If we simplify this 
// package's methods to apply only to Treelinks itself, so
// that we don't try to get clever by promoting its methods 
// to emedding super-structs, then we have two choices about 
// how to get a pointer to a Treelinks's embedding super-struct:
//  - an explicit owner reference in the Treelinks, or
//  - a sort-of-global  UUID-to-node lookup.
// 
// The latter seems dangerous, cos it does things globally; the
// former keeps an embedding super-struct tightly linked to its 
// own Treelinks but does not make the pair reachable from other 
// code.

// Treelinks stores a set of links for a tree node embedded in 
// a DB-persistable object. In simplest (and initial) usage,
// the fields for parent, previous peer, and next peer can be
// persisted and are sufficient to rebuild a tree when read
// back in. In later usage, two enhancements are provided for:
//  - fields for first kid and last kid can be persisted, which
//    provides redundancy when maintaining and rebuilding a tree,
//    providing robustness.
//  - these treelinks can also be provided for other "directions",
//    and not just for the kind of default that grows "downward",
//    as for a filesystem or a markup document. Other directions
//    can support things like incoming links and metadata facets
//    and versions. This concept is being developed under the
//    name "Quadranode". 
//  - Implementation note: When a tree structure is built that 
//    extends upward, with the root at the bottom, maybe some 
//    of these field names should be aliased to avoid confusion, 
//    since "up" & "down" are reversed, and so are "parent & "kid". 
//
// A set of Treelinks has, in additon to the parent and peer links,
// additional fields:
//  - outerOwner, a pointer to the larger struct that embeds the
//    Treelinks; this lets code for maintenance and building and
//    rebuilding focus on just the Treelinks, without worrying
//    about methods "bubbling up" to be methods of enbedding
//    structs.
//  - level, a number that starts at zero for the root node. 
//  - OID is NOT defined here: it is defined "one level up"
//    in package nork, which can manage multiple sets of
//    Treelinks. An OID is a unique identifier and database 
//    index and reference, and is discussed in more detail
//    in package [oid].
//
// About the Treelinks:
//  - fields Prnt Prev Next are each a single item
//  - prnt is for a single parent (iff it fits conceptually)
//    (typ."Up", but gets rendered to the left, like in NexSTEP)
//  - kids is ordered child nodes and outgoing links
//    (typ."Down", but gets rendered to the right, like in NexSTEP)
//  - usrs is referrers (like in a ToC or ditamap) and incoming links
//    (typ."Up", but gets rendered to the left, like in NexSTEP)
//  - tags is metadata tags/facets (gets rendered above)
//    (can include properties ?)
//  - vers is previous versions (gets rendered below, as a deck)
//   (done as a list, not a tree)
// .
type Treelinks struct {
     outerOwner Treelinkser // not: ~Treelinks, which is a constraint 
     prnt *Treelinks   // left: optional: shown at top of L-H list
     prev *Treelinks   // previous sibling, or nil if is the first 
     next *Treelinks   // next sibling,  or nil if it is the last 
     kid0 *Treelinks   // first kid in linked list of kids 
     kidN *Treelinks   //  last kid in linked list of kids 
     usrs []*Treelinks // left: incoming: symlinks(FSO)/referrers(CMS)
//   tags []*Treelinks // topp: incoming: (TBS) tags/facets 
//   vers []*Treelinks // botm: versions: (TBD) is a list, not a tree 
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

