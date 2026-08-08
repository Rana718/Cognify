package ydoc

import (
	"testing"

	"github.com/reearth/ygo/crdt"
)

func buildDoc(t *testing.T) []byte {
	t.Helper()

	doc := crdt.New()
	frag := doc.GetXmlFragment(FragmentName)

	doc.Transact(func(txn *crdt.Transaction) {
		heading := crdt.NewYXmlElement("blockContainer")
		frag.InsertElement(txn, 0, heading)
		heading.SetAttribute(txn, "id", "block-heading")
		inner := crdt.NewYXmlElement("heading")
		heading.InsertElement(txn, 0, inner)
		inner.SetAttribute(txn, "level", "2")
		text := crdt.NewYXmlText()
		inner.InsertText(txn, 0, text)
		text.Insert(txn, 0, "Cell Biology", nil)

		para := crdt.NewYXmlElement("blockContainer")
		frag.InsertElement(txn, 1, para)
		para.SetAttribute(txn, "id", "block-para")
		pInner := crdt.NewYXmlElement("paragraph")
		para.InsertElement(txn, 0, pInner)
		pText := crdt.NewYXmlText()
		pInner.InsertText(txn, 0, pText)
		pText.Insert(txn, 0, "Mitochondria produce ATP.", nil)

		bullet := crdt.NewYXmlElement("blockContainer")
		frag.InsertElement(txn, 2, bullet)
		bullet.SetAttribute(txn, "id", "block-bullet")
		bInner := crdt.NewYXmlElement("bulletListItem")
		bullet.InsertElement(txn, 0, bInner)
		bText := crdt.NewYXmlText()
		bInner.InsertText(txn, 0, bText)
		bText.Insert(txn, 0, "Ribosomes build proteins", nil)
	})

	return crdt.EncodeStateAsUpdateV1(doc, nil)
}

func TestExtractBlocks(t *testing.T) {
	blocks, err := ExtractBlocks(buildDoc(t))
	if err != nil {
		t.Fatalf("ExtractBlocks: %v", err)
	}
	if len(blocks) != 3 {
		t.Fatalf("expected 3 blocks, got %d: %+v", len(blocks), blocks)
	}

	want := []struct {
		id         string
		blockType  string
		plain      string
		structured string
	}{
		{"block-heading", "heading", "Cell Biology", "## Cell Biology"},
		{"block-para", "paragraph", "Mitochondria produce ATP.", "Mitochondria produce ATP."},
		{"block-bullet", "bulletListItem", "Ribosomes build proteins", "- Ribosomes build proteins"},
	}

	for i, w := range want {
		got := blocks[i]
		if got.ID != w.id {
			t.Errorf("block %d: id = %q, want %q", i, got.ID, w.id)
		}
		if got.Type != w.blockType {
			t.Errorf("block %d: type = %q, want %q", i, got.Type, w.blockType)
		}
		if got.PlainText != w.plain {
			t.Errorf("block %d: plainText = %q, want %q", i, got.PlainText, w.plain)
		}
		if got.StructuredText != w.structured {
			t.Errorf("block %d: structuredText = %q, want %q", i, got.StructuredText, w.structured)
		}
	}
}

func TestApplyIsIncremental(t *testing.T) {
	base := buildDoc(t)

	doc := crdt.New()
	if err := crdt.ApplyUpdateV1(doc, base, nil); err != nil {
		t.Fatalf("seed: %v", err)
	}
	frag := doc.GetXmlFragment(FragmentName)
	doc.Transact(func(txn *crdt.Transaction) {
		extra := crdt.NewYXmlElement("blockContainer")
		frag.InsertElement(txn, 3, extra)
		extra.SetAttribute(txn, "id", "block-new")
		inner := crdt.NewYXmlElement("paragraph")
		extra.InsertElement(txn, 0, inner)
		text := crdt.NewYXmlText()
		inner.InsertText(txn, 0, text)
		text.Insert(txn, 0, "Added later", nil)
	})
	full := crdt.EncodeStateAsUpdateV1(doc, nil)

	merged, err := Apply(base, full)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}

	blocks, err := ExtractBlocks(merged)
	if err != nil {
		t.Fatalf("ExtractBlocks after apply: %v", err)
	}
	if len(blocks) != 4 {
		t.Fatalf("expected 4 blocks after merge, got %d", len(blocks))
	}
	if blocks[3].ID != "block-new" || blocks[3].PlainText != "Added later" {
		t.Errorf("unexpected appended block: %+v", blocks[3])
	}
}

func TestExtractBlocksEmptyState(t *testing.T) {
	blocks, err := ExtractBlocks(nil)
	if err != nil {
		t.Fatalf("ExtractBlocks(nil): %v", err)
	}
	if len(blocks) != 0 {
		t.Fatalf("expected no blocks, got %d", len(blocks))
	}
}
