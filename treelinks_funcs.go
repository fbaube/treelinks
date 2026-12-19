// https://www.perplexity.ai/session/69c2e8ed-f4d5-4338-871a-912b3e88cf52

package treelinks

// ==========================
//  BASIC PARENT/CHILD STUFF
// ==========================

func (p *Treelinks) Unlink() {
	p.prnt, p.prev, p.next, p.kid0, p.kidN = nil, nil, nil, nil, nil
}

func (p *Treelinks) HasKids() bool {
	if NotZV(p.kid0) && NotZV(p.kidN) {
		return true
	}
	if IsZV(p.kid0) && IsZV(p.kidN) {
		return false
	}
	panic("IsZV:FirstKid != IsZV:LastKid")
}

// ==========================
//  ONE-LINER ATOMIC METHODS
// ==========================

func (p *Treelinks) Level() int                      { return p.level }
func (p *Treelinks) SetLevel(newL int)               { p.level = newL }
func (p *Treelinks) Parent() Treelinkser             { return p.prnt }
func (p *Treelinks) FirstKid() Treelinkser           { return p.kid0 }
func (p *Treelinks) LastKid() Treelinkser            { return p.kidN }
func (p *Treelinks) SetParent(newP Treelinkser)      { p.prnt = newP.LinksPtr() }
func (p *Treelinks) OuterOwner() Treelinkser         { return p.outerOwner }
func (p *Treelinks) SetOuterOwner(newOO Treelinkser) { p.outerOwner = newOO }

// PrependAsFirstKid prepends a Kid to the linked list of Kids.
func (p *Treelinks) PrependAsFirstKid(pNew0 Treelinkser) {
	// This all should be placed behind a lock.
	if !p.HasKids() {
		addAsNewOnlyKid(p, pNew0.(*Treelinks))
	} else {
		var pOld0 = p.kid0
		// Parent <=> new Kid0
		pNew0.SetParent(p)
		p.kid0 = pNew0.(*Treelinks)
		// newKid0 <=> oldKid0
		pNew0.SetPrev(nil)
		pNew0.SetNext(pOld0)
		pOld0.SetPrev(pNew0)
		pNew0.SetLevel(p.Level() + 1)
	}
}

// AppendAsLastKid appends a Kid to the linked list of Kids.
func (p *Treelinks) AppendAsLastKid(pNewN Treelinkser) {
	// This all should be placed behind a lock.
	if !p.HasKids() {
		addAsNewOnlyKid(p, pNewN.(*Treelinks))
	} else {
		var pOldN = p.kidN
		// Parent <=> new KidN
		pNewN.SetParent(p)
		p.kidN = pNewN.(*Treelinks)
		// newKidN <=> oldKidN
		pNewN.SetNext(nil)
		pNewN.SetPrev(pOldN)
		pOldN.SetNext(pNewN)
		pNewN.SetLevel(p.Level() + 1)
	}
}

func addAsNewOnlyKid(pParent, pKid *Treelinks) {
	pKid.prnt = pParent
	pParent.kid0, pParent.kidN = pKid, pKid
	pKid.SetLevel(pParent.Level() + 1)
}

func (p *Treelinks) ValidateKids() error {
	// FIXME
	return nil
}

// =============
//  KID QUERIES
// =============

func (p *Treelinks) KidsAsSlice() []Treelinkser {
	var kidSlice = make([]Treelinkser, 0)
	if !p.HasKids() {
		return kidSlice
	}
	var nextKid *Treelinks
	nextKid = p.kid0
	for NotZV(nextKid) {
		kidSlice = append(kidSlice, nextKid.LinksPtr())
		nextKid = nextKid.Next().(*Treelinks)
	}
	return kidSlice
}

// ======================
//    PREV & NEXT PEER
//  (i.e. SIBLING STUFF)
// ======================

func (p *Treelinks) Prev() Treelinkser { return p.prev }
func (p *Treelinks) Next() Treelinkser { return p.next }

func (p *Treelinks) SetPrev(newP Treelinkser) {
	if newP == nil {
		p.prev = nil
	} else {
		p.prev = newP.LinksPtr()
		newP.SetLevel(p.Level())
	}
}

func (p *Treelinks) SetNext(newN Treelinkser) {
	if newN == nil {
		p.next = nil
	} else {
		p.next = newN.LinksPtr()
		newN.SetLevel(p.Level())
	}
}

// =================
//  CHANGES TO KIDS
// =================

// AppendAllKids appends the supplied Kids to the linked list of Kids.
func (p *Treelinks) AppendAllKids(rKids []Treelinkser) {
	for _, aKid := range rKids {
		p.AppendAsLastKid(aKid.LinksPtr())
	}
	/*
		// Set the level now
		aKid.setLevel(p.Level() + 1)
	*/
}

func (oldTL *Treelinks) BeforeItInsert(newTL Treelinkser) {
	// if oldTL is the first in the list, it's a special case
	newTL.SetParent(oldTL.Parent())
	if oldTL.prev == nil {
		oldTL.prev = newTL.(*Treelinks)
		newTL.SetNext(oldTL)
		newTL.SetPrev(nil)
	} else {
		var oldPrev = oldTL.prev
		oldPrev.SetNext(newTL)
		newTL.SetPrev(oldPrev)
		newTL.SetNext(oldTL)
		oldTL.SetPrev(newTL)
	}
}

func (p *Treelinks) AfterItInsert(p2 Treelinkser) { panic("TBS: AfterItInsert") }
func (p *Treelinks) ReplaceBy(p2 Treelinkser)     { panic("TBS: ReplaceBy") }
