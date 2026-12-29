package ast

import (
	"github.com/arnodel/golua/token"
)

// Etc is the "..." expression node (ellipsis).
type Etc struct {
	Location
}

var _ ExpNode = Etc{}
var _ TailExpNode = Etc{}

// NewEtc returns an Etc instance at the location given by the passed token.
func NewEtc(tok *token.Token) Etc {
	return Etc{Location: LocFromToken(tok)}
}

// ProcessExp uses the given ExpProcessor to process the receiver.
func (e Etc) ProcessExp(p ExpProcessor) {
	p.ProcessEtcExp(e)
}

// ProcessTailExp uses the given TailExpProcessor to process the reveiver.
func (e Etc) ProcessTailExp(p TailExpProcessor) {
	p.ProcessEtcTailExp(e)
}

// InBrackets turns the receiver into a BEtc.
func (e Etc) InBrackets() BEtc {
	return BEtc{Location: e.Location}
}

// HWrite prints a tree representation of the node.
func (e Etc) HWrite(w HWriter) {
	w.Writef("...")
}

// BEtc is an ellipsis in brackets, "(...)".  It is one value, the first one, so
// unlike Etc it is not a TailExpNode.
type BEtc struct {
	Location
}

var _ ExpNode = BEtc{}

// ProcessExp uses the given ExpProcessor to process the receiver, which as an
// expression is the same as an ellipsis without brackets.
func (e BEtc) ProcessExp(p ExpProcessor) {
	p.ProcessEtcExp(Etc{Location: e.Location})
}

// HWrite prints a tree representation of the node.
func (e BEtc) HWrite(w HWriter) {
	w.Writef("(...)")
}
