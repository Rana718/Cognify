package ydoc

import (
	"github.com/reearth/ygo/crdt"
)

type Builder struct {
	doc  *crdt.Doc
	frag *crdt.YXmlFragment
	next int
}

func NewBuilder() *Builder {
	doc := crdt.New()
	return &Builder{doc: doc, frag: doc.GetXmlFragment(FragmentName)}
}

func (b *Builder) AddBlock(id, blockType string, attrs map[string]string, text string) {
	index := b.next
	b.next++

	b.doc.Transact(func(txn *crdt.Transaction) {
		container := crdt.NewYXmlElement("blockContainer")
		b.frag.InsertElement(txn, index, container)
		container.SetAttribute(txn, "id", id)
		container.SetAttribute(txn, "type", blockType)

		inner := crdt.NewYXmlElement(blockType)
		container.InsertElement(txn, 0, inner)
		for key, value := range attrs {
			inner.SetAttribute(txn, key, value)
		}

		if text != "" {
			content := crdt.NewYXmlText()
			inner.InsertText(txn, 0, content)
			content.Insert(txn, 0, text, nil)
		}
	})
}

func (b *Builder) Encode() ([]byte, error) {
	return crdt.EncodeStateAsUpdateV1(b.doc, nil), nil
}

func (b *Builder) XML() string {
	return b.frag.ToXML()
}
