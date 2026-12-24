# treelinks
Links for a tree node, with kid nodes stored in a linked list, 
and a lightly-enhanced UUIDv7 used as node identifiers. Links 
of a node are parent, prev-peer, next-peer, first kid, last 
kid. A tree can be reconstituted by saving only the first 
three; the last two add redundancy for integrity checking. 
