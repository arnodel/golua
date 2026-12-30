package ast

// Brackets is a function call or an ellipsis in brackets, "(f(x))" or "(...)".
// The brackets make it one value, where without them there can be any number:
//
//	return f(x)   -- returns all the values that f(x) returns, a tail call
//	return (f(x)) -- returns one value, not a tail call
//
// So unlike the expression in it, it is not a TailExpNode.  Brackets around
// other expressions change nothing and have no node.
type Brackets struct {
	Exp ExpNode
}

var _ ExpNode = Brackets{}

// Locate returns the location of the expression in the brackets.
func (b Brackets) Locate() Location {
	return b.Exp.Locate()
}

// ProcessExp uses the given ExpProcessor to process the expression in the
// brackets, which gives one value when it is not processed as a TailExpNode.
func (b Brackets) ProcessExp(p ExpProcessor) {
	b.Exp.ProcessExp(p)
}

// HWrite prints a tree representation of the node.
func (b Brackets) HWrite(w HWriter) {
	w.Writef("brackets")
	w.Indent()
	w.Next()
	b.Exp.HWrite(w)
	w.Dedent()
}
