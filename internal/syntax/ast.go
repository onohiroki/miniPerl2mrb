package syntax

import "fmt"

type Node interface {
	Pos() Pos
}

type Expr interface {
	Node
	exprNode()
}

type Stmt interface {
	Node
	stmtNode()
}

type node struct {
	pos Pos
}

func (n node) Pos() Pos { return n.pos }

type StringPart struct {
	Text string
	Expr Expr
}

type LiteralExpr struct {
	node
	Value any
}

func (*LiteralExpr) exprNode() {}

type HandleExpr struct {
	node
	Name string
}

func (*HandleExpr) exprNode() {}

type StringExpr struct {
	node
	Parts []StringPart
}

func (*StringExpr) exprNode() {}

type VarExpr struct {
	node
	Sigil   byte
	Name    string
	Package string
	Deref   bool
	Base    Expr
}

func (*VarExpr) exprNode() {}

type ListExpr struct {
	node
	Elems []Expr
}

func (*ListExpr) exprNode() {}

type ArrayExpr struct {
	node
	Elems []Expr
}

func (*ArrayExpr) exprNode() {}

type HashPair struct {
	Key   Expr
	Value Expr
}

type PairExpr struct {
	node
	Key   Expr
	Value Expr
}

func (*PairExpr) exprNode() {}

type HashExpr struct {
	node
	Pairs []HashPair
}

func (*HashExpr) exprNode() {}

type UnaryExpr struct {
	node
	Op string
	X  Expr
}

func (*UnaryExpr) exprNode() {}

type BinaryExpr struct {
	node
	Op          string
	Left, Right Expr
}

func (*BinaryExpr) exprNode() {}

type TernaryExpr struct {
	node
	Cond, Yes, No Expr
}

func (*TernaryExpr) exprNode() {}

type AssignExpr struct {
	node
	Op      string
	Targets []Expr
	Value   Expr
}

func (*AssignExpr) exprNode() {}

type IncExpr struct {
	node
	Op     string
	Target Expr
	Prefix bool
}

func (*IncExpr) exprNode() {}

type RefExpr struct {
	node
	X Expr
}

func (*RefExpr) exprNode() {}

type IndexExpr struct {
	node
	Base  Expr
	Index Expr
}

func (*IndexExpr) exprNode() {}

type HashIndexExpr struct {
	node
	Base Expr
	Key  Expr
}

func (*HashIndexExpr) exprNode() {}

type SliceExpr struct {
	node
	Base    Expr
	Indices []Expr
}

func (*SliceExpr) exprNode() {}

type CallExpr struct {
	node
	Name  string
	Args  []Expr
	Paren bool
	Block *BlockExpr
}

func (*CallExpr) exprNode() {}

type MethodCallExpr struct {
	node
	Receiver Expr
	Name     string
	Args     []Expr
}

func (*MethodCallExpr) exprNode() {}

type RangeExpr struct {
	node
	Left, Right Expr
	Op          string
}

func (*RangeExpr) exprNode() {}

type RegexExpr struct {
	node
	Pattern  string
	Flags    string
	Compiled bool
}

func (*RegexExpr) exprNode() {}

type SubstExpr struct {
	node
	Pattern     string
	Replacement string
	Flags       string
}

func (*SubstExpr) exprNode() {}

type TranslitExpr struct {
	node
	Pattern     string
	Replacement string
	Flags       string
}

func (*TranslitExpr) exprNode() {}

type ExprStmt struct {
	node
	X Expr
}

func (*ExprStmt) stmtNode() {}

type MyStmt struct {
	node
	Decls      []*VarExpr
	Value      Expr
	HasInit    bool
	ListDecl   bool
	FileGlobal bool
}

func (*MyStmt) stmtNode() {}

type MyExpr struct {
	node
	Decls    []*VarExpr
	Value    Expr
	ListDecl bool
}

func (*MyExpr) exprNode() {}

type OurStmt struct {
	node
	Decls []*VarExpr
	Value Expr
}

func (*OurStmt) stmtNode() {}

type UseStmt struct {
	node
	Module string
	Args   []Expr
}

func (*UseStmt) stmtNode() {}

type IfBranch struct {
	Cond Expr
	Body []Stmt
	Pos  Pos
}

type IfStmt struct {
	node
	Cond   Expr
	Then   []Stmt
	Elifs  []IfBranch
	Else   []Stmt
	Unless bool
}

func (*IfStmt) stmtNode() {}

type WhileStmt struct {
	node
	Cond  Expr
	Body  []Stmt
	Until bool
	Label string
}

func (*WhileStmt) stmtNode() {}

type ForStmt struct {
	node
	Init  Stmt
	Cond  Expr
	Step  Stmt
	Body  []Stmt
	Label string
}

func (*ForStmt) stmtNode() {}

type ForeachStmt struct {
	node
	Var   *VarExpr
	Decl  bool
	List  Expr
	Body  []Stmt
	Label string
}

func (*ForeachStmt) stmtNode() {}

type JumpStmt struct {
	node
	Kind  string
	Label string
}

func (*JumpStmt) stmtNode() {}

type BlockStmt struct {
	node
	Body []Stmt
}

func (*BlockStmt) stmtNode() {}

type PackageStmt struct {
	node
	Name string
}

func (*PackageStmt) stmtNode() {}

type ReturnStmt struct {
	node
	Value Expr
}

func (*ReturnStmt) stmtNode() {}

type SubStmt struct {
	node
	Name    string
	Body    []Stmt
	Package string
}

func (*SubStmt) stmtNode() {}

type AnonymousSubExpr struct {
	node
	Body []Stmt
}

func (*AnonymousSubExpr) exprNode() {}

type DoStmt struct {
	node
	Body  []Stmt
	Cond  Expr
	Loop  bool
	Until bool
}

func (*DoStmt) stmtNode() {}

type DoExpr struct {
	node
	Body []Stmt
}

func (*DoExpr) exprNode() {}

type BlockExpr struct {
	node
	Body []Stmt
}

func (*BlockExpr) exprNode() {}

type EvalStmt struct {
	node
	Body []Stmt
}

func (*EvalStmt) stmtNode() {}

type EvalExpr struct {
	node
	Body []Stmt
}

func (*EvalExpr) exprNode() {}

type BeginStmt struct {
	node
	Body []Stmt
}

func (*BeginStmt) stmtNode() {}

type Program struct {
	Body []Stmt
}

func (e *LiteralExpr) String() string { return fmt.Sprintf("%v", e.Value) }
func (e *VarExpr) String() string     { return string(e.Sigil) + e.Name }
