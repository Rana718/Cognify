package flashcard

type SourceBlock struct {
	FileID      string
	BlockID     string
	Text        string
	ContentHash string
}

func ChunkBlocks(blocks []SourceBlock, maxChunkChars int) [][]SourceBlock {
	if maxChunkChars <= 0 {
		maxChunkChars = 12000
	}

	chunks := [][]SourceBlock{}
	current := []SourceBlock{}
	length := 0

	for _, block := range blocks {
		if length+len(block.Text) > maxChunkChars {
			chunks = append(chunks, current)
			current = []SourceBlock{}
			length = 0
		}
		current = append(current, block)
		length += len(block.Text)
	}

	if len(current) > 0 {
		chunks = append(chunks, current)
	}
	return chunks
}

func DistributeTargets(cardCount, chunkCount int) []int {
	if chunkCount <= 0 {
		return nil
	}
	base := cardCount / chunkCount
	remainder := cardCount % chunkCount

	targets := make([]int, chunkCount)
	for i := range targets {
		targets[i] = base
		if i < remainder {
			targets[i]++
		}
	}
	return targets
}
