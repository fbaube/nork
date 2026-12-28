package nork

import(
    "github.com/fbaube/oid"
	FU "github.com/fbaube/fileutils"
	TL "github.com/fbaube/treelinks"
)

// StringFunc is used by interface Norker, so a 
// method signature actually (MAYBE!) looks like:
//   func (*Nork) FuncName() string
type StringFunc func(Norker) string

// LinksPtr overrides the same-named func of
// the *Treelinks, aktho it does the same thing.
// NOTE: It should not be necessary BUT it is !!
func (p *Nork) LinksPtr() *TL.Treelinks {
      return p.links
}


// Nork is an all-weather, all-terrain tree node.
// It adds kid node prdering on top of [Treelinks],
// and it provides for multiple sets of Treelinks
// for support advanced "Quadranode" functionality
// like incoming references, attached metadata
// facets, and versioning. 
//
// Child nodes ("Kid"s) have an externally-defined 
// order, implying that child nodes should not be
// directly compared (via [Comparable]) amongst
// themselves.
//
// The ability to impose a specific specified order
// on child nodes is essential for representation
// of content markup.
//
// Paths always use "/" as the separator. 
//
// Catalog of Fields
// 
// In addition to a basic set of Treelinks, several
// additional fields are provided, and documented
// here to make them visible, because many of these
// fields are not public (i.e. capitalised). 
//  - Name string: the typical field for a tree node 
//  - links Treelinks: links built & kept in-memory 
//  - oidLinks Treelinks: links as-persisted; these
//    OIDs are behind a pointer because if a tree 
//    is IN-MEM and its nodes do not correspond to
//    objects ON-DISK, such as nodes in a XML file, 
//    then assigning OIDs is just wasteful & confusing.
//  - OID oid.OID: includes the DB table, so that 
//    [OuterOwner] (the embedding super-struct) can 
//    be fetched by OID directly from the DB, rather 
//    than going thru some kind of in-memory router / 
//    map / OID registry that figures out which table.
//  - Errer: collection point for errors associated
//    with this tree node 
//  - UC string: Use Case, when using as a QuadraMode
//  - creatPath string: the path that was used to make
//    the node. It is not validated, and should conform
//    to package [path] (not [path/filepath]), and
//    should be ignored after another path is available
//    in an embedding struct. It always uses forward
//    slash "/" as the path separator.
//  - IsFocused, IsSelected, IsExpanded, IsVisible,
//    IsMafked bool: GUI-related stuff 
//  - level int: this is actually stored with Treelinks,
//    and is not appropriate here; note that zero marks
//    a root node; note that we don't also/alternatively
//    test on whether Prnt is nil, because we might find
//    other uses for Prnt, such as the file that contains
//    a document tree.) 
//    Discussion of level: It is equal to the number of
//    "/" path separators *separating* path elements (i.e.
//    not including any leading or trailing separators).
//    Therefore it is 0 for an XML document root node or
//    the local root of a file & dir tree (where in both
//    cases, isRoot() is true and parent() is [probably]
//    nil)), and it is >0 for others. Reserve negative
//    numbers for future (ab)use.
//
// About level 
//
// level is equal to the total number of "/" path separators 
// between path elements (i.e. not including any leading or
// trailing separators). Therefore it is 0 for an XML document
// root node or the local root of a file & dir tree (where in 
// both cases, isRoot() is true and parent() is tipicly nil)),
// and it is >0 for others. Reserve negative numbers for future
// (ab)use.
//
// About root node
//
// When testing for [isRoot] we shouldn't also/alternatively 
// test whether the prnt link is nil, because we might find 
// other uses for rrnt, such as the file that contains the 
// tree or markup nodes. 
// 
// A Root has a RelPath of "." and can (in principle) be an absFP 
// that is the rooted absolute path of this root node w.r.t. the
// external environment (for a file or dir, the file system root;
// for a markup node, the absolute path of the containing file).
// .
type Nork struct {

   FU.Errer 
// === NODE ID ===
   oid.OID
   Name string
   UC   string 
   creatPath string 
// === OIDs ON-DISK ===
   oidLinks *TL.Treelinks 
// === OIDs IN-MEM ===
   links *TL.Treelinks
// === GUI STUFF ===
   IsFocused, IsSelected, IsExpanded, IsVisible, IsMarked bool
}

func (p *Nork) CreatPath() string { return p.creatPath } 

// =============

// NEED ECHO (assume html), INFOS, DEBUG
/*
func (p *Nork) IsDir() bool  { return p.IsDir() }
func (p *Nork) IsRoot() bool { return p.level == 0 }
func (p *Nork) IsDirlike() bool { return p.IsDirlike() }
*/

