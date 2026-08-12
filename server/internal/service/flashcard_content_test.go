package service

import (
	"testing"

	"live_server/internal/model"
	"live_server/internal/pkg/ydoc"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestCollectBlocksWithoutBlockOrder(t *testing.T) {
	t.Parallel()
	fileID := bson.NewObjectID()
	blocks, _ := collectBlocks([]model.File{{
		ID: fileID,
		Blocks: map[string]model.Block{
			"b2": {ID: "b2", PlainText: "second"},
			"b1": {ID: "b1", PlainText: "first"},
		},
	}})
	if len(blocks) != 2 || blocks[0].BlockID != "b1" || blocks[1].BlockID != "b2" {
		t.Fatalf("unexpected blocks: %#v", blocks)
	}
}

func TestCollectBlocksExtractsRealtimeDocument(t *testing.T) {
	t.Parallel()
	builder := ydoc.NewBuilder()
	builder.AddBlock("live-block", "paragraph", nil, "content only in ydoc")
	state, err := builder.Encode()
	if err != nil {
		t.Fatal(err)
	}
	blocks, _ := collectBlocks([]model.File{{ID: bson.NewObjectID(), ContentBinary: state}})
	if len(blocks) != 1 || blocks[0].Text != "content only in ydoc" {
		t.Fatalf("unexpected blocks: %#v", blocks)
	}
}

func TestCollectBlocksFallsBackToFilePlainText(t *testing.T) {
	t.Parallel()
	fileID := bson.NewObjectID()
	blocks, lookup := collectBlocks([]model.File{{ID: fileID, PlainText: "legacy document text"}})
	if len(blocks) != 1 || blocks[0].Text != "legacy document text" {
		t.Fatalf("unexpected blocks: %#v", blocks)
	}
	if _, ok := lookup["file:"+fileID.Hex()]; !ok {
		t.Fatal("legacy source block missing from lookup")
	}
}
