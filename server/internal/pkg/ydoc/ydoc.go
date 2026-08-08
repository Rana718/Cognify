package ydoc

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/reearth/ygo/crdt"
)

const FragmentName = "document-content"

type Block struct {
	ID             string
	Type           string
	Props          map[string]string
	Content        string
	PlainText      string
	StructuredText string
	UpdatedAt      time.Time
}

func Apply(state, update []byte) ([]byte, error) {
	doc := crdt.New()
	if len(state) > 0 {
		if err := crdt.ApplyUpdateV1(doc, state, nil); err != nil {
			return nil, err
		}
	}
	if err := crdt.ApplyUpdateV1(doc, update, nil); err != nil {
		return nil, err
	}
	return crdt.EncodeStateAsUpdateV1(doc, nil), nil
}

func Merge(updates ...[]byte) ([]byte, error) {
	nonEmpty := make([][]byte, 0, len(updates))
	for _, u := range updates {
		if len(u) > 0 {
			nonEmpty = append(nonEmpty, u)
		}
	}
	if len(nonEmpty) == 0 {
		return nil, nil
	}
	return crdt.MergeUpdatesV1(nonEmpty...)
}

func ToXML(state []byte) (string, error) {
	doc := crdt.New()
	if len(state) > 0 {
		if err := crdt.ApplyUpdateV1(doc, state, nil); err != nil {
			return "", err
		}
	}
	return doc.GetXmlFragment(FragmentName).ToXML(), nil
}

func ExtractBlocks(state []byte) ([]Block, error) {
	markup, err := ToXML(state)
	if err != nil {
		return nil, err
	}
	return parseBlocks(markup)
}

func parseBlocks(markup string) ([]Block, error) {
	decoder := xml.NewDecoder(strings.NewReader("<root>" + markup + "</root>"))

	blocks := []Block{}
	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		start, ok := tok.(xml.StartElement)
		if !ok || start.Name.Local != "blockContainer" {
			continue
		}

		block, err := parseContainer(decoder, start)
		if err != nil {
			return nil, err
		}
		if block != nil {
			blocks = append(blocks, *block)
		}
	}
	return blocks, nil
}

func parseContainer(decoder *xml.Decoder, start xml.StartElement) (*Block, error) {
	containerAttrs := attrMap(start)

	var (
		innerName  string
		innerAttrs map[string]string
		text       strings.Builder
		depth      int
	)

	for {
		tok, err := decoder.Token()
		if err != nil {
			return nil, err
		}

		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth == 1 {
				innerName = t.Name.Local
				innerAttrs = attrMap(t)
			}

		case xml.CharData:
			text.Write(t)

		case xml.EndElement:
			if depth == 0 {
				id := containerAttrs["id"]
				if id == "" && innerAttrs != nil {
					id = innerAttrs["id"]
				}
				if id == "" {
					return nil, nil
				}

				raw := strings.TrimSpace(text.String())
				props := innerAttrs
				if props == nil {
					props = map[string]string{}
				}

				return &Block{
					ID:             id,
					Type:           innerName,
					Props:          props,
					Content:        raw,
					PlainText:      raw,
					StructuredText: structured(innerName, props, raw),
					UpdatedAt:      time.Now().UTC(),
				}, nil
			}
			depth--
		}
	}
}

func structured(blockType string, props map[string]string, raw string) string {
	switch blockType {
	case "heading":
		level := 1
		if v, err := strconv.Atoi(props["level"]); err == nil && v > 0 {
			level = v
		}
		return strings.Repeat("#", level) + " " + raw
	case "bulletListItem", "numberedListItem":
		return "- " + raw
	case "quote":
		return "> " + raw
	case "code", "codeBlock":
		return "```\n" + raw + "\n```"
	default:
		return raw
	}
}

func attrMap(el xml.StartElement) map[string]string {
	out := make(map[string]string, len(el.Attr))
	for _, a := range el.Attr {
		out[a.Name.Local] = a.Value
	}
	return out
}
