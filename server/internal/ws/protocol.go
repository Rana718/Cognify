package ws

import (
	"encoding/binary"
	"encoding/json"
)

const binaryPrefix byte = 0x01

func frameBinary(event string, payload []byte) []byte {
	name := []byte(event)
	out := make([]byte, 0, 1+2+len(name)+len(payload))
	out = append(out, binaryPrefix)
	out = binary.BigEndian.AppendUint16(out, uint16(len(name)))
	out = append(out, name...)
	out = append(out, payload...)
	return out
}

func parseBinary(data []byte) (string, []byte, bool) {
	if len(data) < 3 || data[0] != binaryPrefix {
		return "", nil, false
	}
	nameLen := int(binary.BigEndian.Uint16(data[1:3]))
	if len(data) < 3+nameLen {
		return "", nil, false
	}
	return string(data[3 : 3+nameLen]), data[3+nameLen:], true
}

type joinWorkspacePayload struct {
	WorkspaceID string `json:"workspaceId"`
}

type joinFilePayload struct {
	FileID string `json:"fileId"`
}

type editingPayload struct {
	WorkspaceID string `json:"workspaceId"`
	ItemID      string `json:"itemId"`
	UserID      string `json:"userId"`
	Username    string `json:"username"`
	TempTitle   string `json:"tempTitle"`
}

type genStartPayload struct {
	ResourceID  string `json:"resourceId"`
	ParentID    string `json:"parentId"`
	WorkspaceID string `json:"workspaceId"`
	Username    string `json:"username"`
}

type genProgressPayload struct {
	ResourceID   string `json:"resourceId"`
	WorkspaceID  string `json:"workspaceId"`
	Progress     int    `json:"progress"`
	CurrentCount int    `json:"currentCount"`
	TotalCards   int    `json:"totalCards"`
}

type genEndPayload struct {
	ResourceID  string `json:"resourceId"`
	WorkspaceID string `json:"workspaceId"`
}

type ackResult struct {
	OK     bool   `json:"ok"`
	Reason string `json:"reason,omitempty"`
}

func decode[T any](raw json.RawMessage) (T, bool) {
	var out T
	if len(raw) == 0 {
		return out, false
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, false
	}
	return out, true
}
