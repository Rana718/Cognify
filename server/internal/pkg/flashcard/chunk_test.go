package flashcard

import "testing"

func TestChunkBlocksSplitsOnCharBudget(t *testing.T) {
	blocks := []SourceBlock{
		{BlockID: "a", Text: "12345"},
		{BlockID: "b", Text: "12345"},
		{BlockID: "c", Text: "12345"},
	}

	chunks := ChunkBlocks(blocks, 10)
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}
	if len(chunks[0]) != 2 || len(chunks[1]) != 1 {
		t.Errorf("chunk sizes = %d,%d want 2,1", len(chunks[0]), len(chunks[1]))
	}
}

func TestChunkBlocksKeepsAllBlocks(t *testing.T) {
	blocks := make([]SourceBlock, 50)
	for i := range blocks {
		blocks[i] = SourceBlock{BlockID: string(rune('a' + i%26)), Text: "some text here"}
	}

	total := 0
	for _, chunk := range ChunkBlocks(blocks, 100) {
		total += len(chunk)
	}
	if total != len(blocks) {
		t.Errorf("kept %d blocks, want %d", total, len(blocks))
	}
}

func TestChunkBlocksEmpty(t *testing.T) {
	if got := ChunkBlocks(nil, 100); len(got) != 0 {
		t.Errorf("expected no chunks, got %d", len(got))
	}
}

func TestDistributeTargetsSumsToCardCount(t *testing.T) {
	cases := []struct{ cards, chunks int }{
		{10, 3}, {7, 7}, {1, 4}, {100, 6},
	}
	for _, tc := range cases {
		targets := DistributeTargets(tc.cards, tc.chunks)
		if len(targets) != tc.chunks {
			t.Fatalf("targets len = %d, want %d", len(targets), tc.chunks)
		}
		sum := 0
		for _, n := range targets {
			sum += n
		}
		if sum != tc.cards {
			t.Errorf("cards=%d chunks=%d: sum=%d", tc.cards, tc.chunks, sum)
		}
	}
}

func TestDistributeTargetsSpreadsRemainderToFront(t *testing.T) {
	got := DistributeTargets(10, 3)
	want := []int{4, 3, 3}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
