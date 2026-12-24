// package treelinks defines interface [TreeLinkser] and struct
// [TreeLinks], which hold links for a tree node, and is intended
// for embedding in nodes in tree structures of larger structs.
// Kid nodes are stored in a linked list, and uniquely identified
// (for implementing persistence) by a slightly modified UUIDv7.
// Links per node are parent, prev-peer, next-peer, first kid,
// last kid. A tree can be reconstituted by saving only the first
// three; the last two add redundancy for integrity checking.
// 
// Methods on TreeLink should accept (and when necessary, return)
// interface [Treelinkser] wherever possible; only actual interface
// implementations take as the method receiver a [*Treelinks] ptr.
//
// A useful design discussion was 
// https://www.perplexity.ai/session/69c2e8ed-f4d5-4338-871a-912b3e88cf52
//
// # Outer Owner
// 
// It's best to keep Treelinks simple. But sometimes we will have a (ptr 
// to a) Treelinks and we will want to get a ptr to the outer-owner struct 
// that embeds that particular Treelinks. (We choose this course - invoking
// methods directly on TreeLinks rather than invoking methods on embedding
// "outer-owner" structs - because it keeps Treelinks methods simple, aad
// we do not need to think about what happens when Treelinks methods are
// promoted to be methods of the outer-owner structs.)
//
// So if we simplify the methods on Treelinks to apply only to Treelinks
// themselves, then we need to choose one of these two ways to get a ptr
// to a Treelinks's embedding  outer-owner struct: 
//   - Store an explicit ptr-to outer-owner in the Treelinks, or
//   - Create and manage a basically-global mapping that links
//     UUIDs to outer-owners 
//
// The latter seems dangerous and klunky, because it does things globally;
// the former keeps an embedding outer-owner tightly linked to its own 
// Treelinks but does not expose the pair to other code.
//
// # On Storing and Maintaining Kids
//
// On input (i.e. when reading from DB) we use UUIDs to link TreeLinks (and
// their outer owners) into a tree, and on output (i.e. when writing to the
// DB) we write out the UUIDs.
//
// We need to persist the order of Kid nodes to the DB, so
//   - keep using fields Prev and Next, and
//   - make sure they get persisted to the DB, and
//   - when storing them in memory, continue to use a
//     linked list instead of storing kids in a slice.
//
// We'd like to use a slice to store Kids. It would be simpler and faster and
// use less memory. But a slice does not preserve prev/next info when persisted
// to the DB. To persist prev/next info, we need a unique ID for each node,
// but... if we use an ID assigned by SQLite, or the node's abs/rel path -
// these are error-prone. Instead we now use a UUID, so it makes sense to also
// use the UUID for prev/next. Therefore when we persist a node to the DB:
//   - We MUST persist the UUID for the parent node
//   - We MUST for the prev & next nodes too
//   - We MAY  for the first & last kids (kid0 & kidN)
//   - A tree may be reconstructed using only the first three fields
//     (parent,prev,next), but using five provides redundancy for error
//     checking: when we read a tree back in from the DB, we check paths
//     to match kids to parents independently of UUIDs
//
// Another problem with using slices is that if for example we want prev
// or next peer/sibling, we must somehow use the input ptr to access the 
// containing slice... but if parent is nil, there is no access.
//
// So it makes sense to match parents and kids (and prev and next) using 
// UUIDs. So when a tree is redd (back) in from the DB, it should be 
// straightforward to validate each set of (parent + kid(s)).
//
// A 1-to-1 link can be stored dirctly in a persisted items rather than 
// in a línk table, as required for 1-to-N or N-to-1. Links for parent, 
// prev, next, firstKid, and lastKid are all 1-to-1. Parent-to-kids is 
// in principle 1-to-N but this link is not strictly necessary becaue 
// of e linked list using firstKid and lastKid. 
//
// Therefore a persisted Nork has five fields of which three are essential
// and the other two add redundancy for integrity checking: Prnt, Prev,
// Next ; Kid0, KidN.
// .
package treelinks
