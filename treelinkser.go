package treelinks

// Stringser is copied from package [github.com/fbaube/stringutils.Stringser]
// to avoid a dependency. (Infos is spelled that way cos of a name collision
// with a method Info in the stdlib.)
type Stringser interface {
	Echo() string
	Infos() string
	Debug() string
}

// LinksPtr (a method in interface [Treelinkser]) gets promoted in embedding
// structs, so that it can be called on an "outer owning" struct that embeds
// Treelinks in order to obtain a pointer direct to the Treelinks.
func (p *Treelinks) LinksPtr() *Treelinks { return p }

// Treelinkser is implemented by [*Treelinks] and NOT by Treelinks. Therefore
//   - We never use a pointer to it (i.e. "*Treelinkser" makes no sense), and
//   - Every method on a Treelinks has write access to all the fields of the
//     one true instance of that particular TreeLinks
//
// When an interface method returns a Treelinkser, it can return a pointer to
// an outer-owning embedding struct (that is not nil). But for now (2026.12)
// we will strive to return a *Treelinks.
// .
type Treelinkser interface {

	// ==========================
	//  BASIC, SIMPLE PARENT/KID
	//   INFORMATION AND QUERIES
	//    (getters and setters
	//    have no side effects)
	// ==========================

	Unlink()
	Parent() Treelinkser
	Level() int
	SetParent(Treelinkser)
	SetLevel(newLevel int)
	HasKids() bool
	FirstKid() Treelinkser
	LastKid() Treelinkser
	OuterOwner() Treelinkser
	SetOuterOwner(newOO Treelinkser)
	LinksPtr() *Treelinks

	// =======================
	//   PREV & NEXT PEERS
	//  (i.e. SIBLINGS in the
	//  LINKED LIST of KIDS)
	//  (getters and setters
	//  have no side effects)
	// =======================

	Prev() Treelinkser
	Next() Treelinkser
	SetPrev(newPrev Treelinkser)
	SetNext(newNext Treelinkser)

	// =========================
	//  ADVANCED KID OPERATIONS
	// =========================

	KidsAsSlice() []Treelinkser
	ValidateKids() error

	// ==================================
	//    COMPLEX KID OPERATIONS that
	//  affect multiple fields and might
	//  need to be placed behind a Mutex
	// ==================================

	PrependAsFirstKid(Treelinkser)
	AppendAsLastKid(Treelinkser)
	AppendAllKids([]Treelinkser)
	ReplaceBy(newTL Treelinkser)
	BeforeItInsert(Treelinkser)
	AfterItInsert(Treelinkser)
	// DELETE A KID ?
}
