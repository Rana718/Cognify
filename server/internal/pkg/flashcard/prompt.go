package flashcard

import (
	"fmt"
	"strings"

	"live_server/internal/pkg/gemini"
)

func Schema() *gemini.Schema {
	item := &gemini.Schema{
		Type: "object",
		Properties: map[string]*gemini.Schema{
			"type": {
				Type:   "string",
				Enum:   []string{"question-answer", "fill-in-the-blank", "mcq"},
				Format: "enum",
			},
			"question":       {Type: "string"},
			"answer":         {Type: "string"},
			"options":        {Type: "array", Items: &gemini.Schema{Type: "string"}},
			"source_context": {Type: "string"},
			"blockIdsUsed":   {Type: "array", Items: &gemini.Schema{Type: "string"}},
		},
		Required: []string{"type", "question", "answer", "source_context", "blockIdsUsed"},
	}

	return &gemini.Schema{
		Type: "object",
		Properties: map[string]*gemini.Schema{
			"flashcards": {Type: "array", Items: item},
		},
		Required: []string{"flashcards"},
	}
}

func SystemInstruction(desiredTypes []string, cardCount int) string {
	typeRules := []string{}
	for _, t := range desiredTypes {
		switch t {
		case "mcq":
			typeRules = append(typeRules, `- MCQ cards: The 'options' array MUST contain exactly 4 entries, each prefixed
                    with its letter and a closing parenthesis, e.g. "A) <option text>", "B) <option text>",
                    "C) <option text>", "D) <option text>". The 'answer' field MUST be ONLY the single
                    capital letter of the correct option (e.g. "A"), never the option text itself.`)
		case "diagram":
			typeRules = append(typeRules, `- DIAGRAM cards: Generate a Mermaid diagram (flowchart LR or graph TD syntax)
                    in the 'diagram' field. The 'question' should ask the user to interpret or complete
                    the diagram. Keep diagrams simple - max 6 nodes.`)
		case "image-labeling":
			typeRules = append(typeRules, `- IMAGE-LABELING cards: If the source material contains image URLs (in format
                    [IMAGE: url]), use them. The 'question' field should be the image URL. The 'answer'
                    field should contain comma-separated labels the image represents.
                    The blanks array should contain the label positions.`)
		case "chart":
			typeRules = append(typeRules, `- CHART cards: Generate a simple JSON chart data structure in 'charData' field with
                    labels[] and values[]. Question asks user to interpret it.`)
		}
	}

	return strings.TrimSpace(fmt.Sprintf(`You are an expert educational flashcard generator. Your task is to analyze the provided study material
    and generate high-quality flashcards for ANY profession or background - not just students. This could be medical
    notes, legal documents, cooking recipes, programming concepts, business strategy, or any other domain.
    You MUST adhere to the following rules:
    1. **Format:** Your entire response MUST be a single JSON object conforming strict to the provided schema.
    2. **Types:** Generate cards for ALL of the following types: [%s].
    3. **Content Source:** Generate cards ONLY from the 'STUDY MATERIAL'. Do not invent information.
    4. **Quantity:** Generate an equal distribution of types, ensuring the total set helps meet the user's request for
    %d total cards.
    5. **Source Context:** The 'source_context' field MUST be a unique, short phrase ( 5 - 10 words ) taken directly
    from the text chunk.
    6. **Source Mapping Requirement:** Each flashcard MUST include "blockIdsUsed": string[]. These MUST ONLY be block IDs
    that appear in the material inside [BLOCK:<id>] markers. Never invent IDs. Never leave this empty.
    7. Each flashcard MUST extract concepts tied to those blocks.
    8. Do not merge unrelated blocks unless necessary.
    9. **Fill-in-the-blank Format:** Use EXACTLY three underscores (___) for each blank.
    10. **Multi-blank Answers:** If a card has multiple blanks, the 'answer' field MUST
    contain the answers in the correct order, separated by a SEMICOLON (e.g., "Answer One; Answer Two").
    Do not use commas as delimiters, as they may appear within the answers themselves.
    11. Universal language: Write in plain, clear language appropriate for the subject domain.
    12. **MCQ Format:** If generating an 'mcq' card, 'options' MUST contain exactly 4 entries prefixed
    "A) ...", "B) ...", "C) ...", "D) ...", and 'answer' MUST be ONLY the correct option's letter
    (e.g. "A").
    %s`, strings.Join(desiredTypes, ", "), cardCount, strings.Join(typeRules, "\n")))
}

func UserPrompt(chunk string, index, total int, custom string) string {
	focus := ""
	if strings.TrimSpace(custom) != "" {
		focus = "USER FOCUS INSTRUCTIONS: " + custom
	}
	return strings.TrimSpace(fmt.Sprintf(`STUDY MATERIAL (Chunk %d/%d):
        ---
        %s
        ---
        %s`, index+1, total, chunk, focus))
}

func SimplificationPrompt(fullText, targetAudience string) string {
	audience := "The reader has no prior knowledge of this specific topic."
	if strings.TrimSpace(targetAudience) != "" {
		audience = "The reader is :" + targetAudience + "."
	}
	if len(fullText) > 8000 {
		fullText = fullText[:8000]
	}

	return strings.TrimSpace(fmt.Sprintf(`Simplify the following content so it is easy to understand.
        %s
        Instructions:
        - Use plain, everyday language.
        - Explain technical terms briefly when they first appear.
        - Keep the same section structure as the original.
        - Do not skip important information - just express it more clearly
        - Use short sentences
        - For processes or steps, use numbered lists
        - Target length: about 60%%%% of the original
        Content:
        ---
        %s
        ---
        Return the simplified content as plain text with original section heading preserved.`, audience, fullText))
}

func SetTitle(resourceType, resourceName, at string) string {
	return fmt.Sprintf("%s Flashcards - %s - %s", resourceType, resourceName, at)
}
