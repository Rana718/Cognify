package ws

import (
	"encoding/json"
	"log/slog"
	"time"

	"github.com/fasthttp/websocket"
	"github.com/google/uuid"
)

func (h *Hub) Serve(conn *websocket.Conn, userID, username, avatarURL string) {
	conn.SetReadLimit(readLimitBytes)
	_ = conn.SetReadDeadline(time.Now().Add(pongTimeout))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongTimeout))
	})

	c := &Client{
		id:        uuid.NewString(),
		userID:    userID,
		username:  username,
		avatarURL: avatarURL,
		conn:      conn,
		hub:       h,
		send:      make(chan Outbound, sendBuffer),
		done:      make(chan struct{}),
	}

	h.register(c)

	if userID != "" {
		h.reg.join(RoomUser(userID), c)
	}

	writeDone := make(chan struct{})
	go func() {
		defer close(writeDone)
		c.writePump()
	}()

	c.Send(EventConnected, map[string]any{"socketId": c.id, "userId": userID}, nil)

	c.readPump()
	c.close()
	<-writeDone

	h.cleanup(c)
}

func (c *Client) readPump() {
	for {
		typ, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		_ = c.conn.SetReadDeadline(time.Now().Add(pongTimeout))

		if typ == websocket.BinaryMessage {
			if event, payload, ok := parseBinary(data); ok {
				c.hub.handleBinary(c, event, payload)
			}
			continue
		}

		var frame Frame
		if err := json.Unmarshal(data, &frame); err != nil {
			continue
		}
		c.hub.handle(c, frame)
	}
}

func (h *Hub) cleanup(c *Client) {
	c.mu.Lock()
	workspaceID := c.currentWorkspace
	fileID := c.currentFile
	editing := c.editing
	c.mu.Unlock()

	if workspaceID != "" {
		if users, removed := h.reg.leaveWorkspace(workspaceID, c.userID, c.id); removed {
			h.EmitToWorkspace(workspaceID, EventPresenceUpdate, map[string]any{
				"workspaceId": workspaceID,
				"users":       users,
			})
		}
	}

	if fileID != "" {
		if presence, changed := h.reg.leaveFile(fileID, c.userID, c.id); changed && presence != nil {
			h.Emit(RoomFile(fileID), EventFilePresence, presence)
		}
	}

	for _, wsID := range h.reg.releaseLocksOwnedBy(c.id) {
		h.broadcastWorkspaceLocks(wsID)
	}

	if editing != nil {
		h.EmitExcept(RoomWorkspace(editing.WorkspaceID), c.id, EventEditingStop, map[string]any{
			"itemId": editing.ItemID,
		})
	}

	h.unregister(c)
	c.close()
}

func (h *Hub) ack(c *Client, frame Frame, result ackResult) {
	if frame.AckID == "" {
		return
	}
	c.Send(EventAck, result, nil)
}

func (h *Hub) handle(c *Client, frame Frame) {
	switch frame.Event {

	case EventWorkspaceJoin:
		payload, ok := decode[joinWorkspacePayload](frame.Data)
		if !ok || payload.WorkspaceID == "" {
			return
		}
		if c.userID == "" {
			c.Send(EventWorkspaceDenied, map[string]any{"reason": "unauthenticated"}, nil)
			h.ack(c, frame, ackResult{OK: false, Reason: "unauthenticated"})
			return
		}

		c.mu.Lock()
		c.currentWorkspace = payload.WorkspaceID
		c.mu.Unlock()

		h.reg.join(RoomWorkspace(payload.WorkspaceID), c)
		users := h.reg.joinWorkspace(payload.WorkspaceID, c.userID, c.id)

		h.EmitToWorkspace(payload.WorkspaceID, EventPresenceUpdate, map[string]any{
			"workspaceId": payload.WorkspaceID,
			"users":       users,
		})
		h.ack(c, frame, ackResult{OK: true})

	case EventWorkspaceLeave:
		payload, ok := decode[joinWorkspacePayload](frame.Data)
		if !ok {
			return
		}
		h.reg.leave(RoomWorkspace(payload.WorkspaceID), c)
		if users, removed := h.reg.leaveWorkspace(payload.WorkspaceID, c.userID, c.id); removed {
			h.EmitToWorkspace(payload.WorkspaceID, EventPresenceUpdate, map[string]any{
				"workspaceId": payload.WorkspaceID,
				"users":       users,
			})
		}

	case EventEditingStart:
		payload, ok := decode[editingPayload](frame.Data)
		if !ok {
			return
		}
		c.mu.Lock()
		c.editing = &editingState{WorkspaceID: payload.WorkspaceID, ItemID: payload.ItemID}
		c.mu.Unlock()

		h.EmitExcept(RoomWorkspace(payload.WorkspaceID), c.id, EventEditingStart, map[string]any{
			"itemId":   payload.ItemID,
			"userId":   payload.UserID,
			"username": payload.Username,
		})

	case EventEditingTyping:
		payload, ok := decode[editingPayload](frame.Data)
		if !ok {
			return
		}
		h.EmitExcept(RoomWorkspace(payload.WorkspaceID), c.id, EventEditingTyping, map[string]any{
			"itemId":    payload.ItemID,
			"tempTitle": payload.TempTitle,
		})

	case EventEditingStop:
		payload, ok := decode[editingPayload](frame.Data)
		if !ok {
			return
		}
		c.mu.Lock()
		c.editing = nil
		c.mu.Unlock()

		h.EmitExcept(RoomWorkspace(payload.WorkspaceID), c.id, EventEditingStop, map[string]any{
			"itemId": payload.ItemID,
		})

	case EventFileJoin:
		payload, ok := decode[joinFilePayload](frame.Data)
		if !ok || payload.FileID == "" || c.userID == "" {
			return
		}
		h.joinFile(c, payload.FileID)

	case EventFileLeave:
		payload, ok := decode[joinFilePayload](frame.Data)
		if !ok || c.userID == "" {
			return
		}
		h.reg.leave(RoomFile(payload.FileID), c)
		if presence, changed := h.reg.leaveFile(payload.FileID, c.userID, c.id); changed && presence != nil {
			h.Emit(RoomFile(payload.FileID), EventFilePresence, presence)
		}
		c.mu.Lock()
		if c.currentFile == payload.FileID {
			c.currentFile = ""
		}
		c.mu.Unlock()

	case EventRequestGenStart:
		payload, ok := decode[genStartPayload](frame.Data)
		if !ok {
			return
		}
		lock := &GenerationLock{
			OwnerID:     c.id,
			WorkspaceID: payload.WorkspaceID,
			Username:    orDefault(payload.Username, "Anonymous"),
			ResourceID:  payload.ResourceID,
			ParentID:    payload.ParentID,
		}
		if reason, granted := h.reg.acquireLock(lock); !granted {
			c.Send(EventLockDenied, map[string]any{
				"resourceId": payload.ResourceID,
				"reason":     reason,
			}, nil)
			return
		}

		c.Send(EventLockGranted, map[string]any{"rId": payload.ResourceID}, nil)
		h.EmitToWorkspace(payload.WorkspaceID, EventGenStatusUpdate, map[string]any{
			"resourceId":   lock.ResourceID,
			"workspaceId":  lock.WorkspaceID,
			"progress":     lock.Progress,
			"currentCount": lock.CurrentCount,
			"totalCards":   lock.TotalCards,
		})
		h.broadcastWorkspaceLocks(payload.WorkspaceID)

		go h.expireLock(payload.ResourceID, c.id, payload.WorkspaceID)

	case EventReportProgress:
		payload, ok := decode[genProgressPayload](frame.Data)
		if !ok {
			return
		}
		if _, found := h.reg.updateLock(payload.ResourceID, payload.Progress, payload.CurrentCount, payload.TotalCards); !found {
			return
		}
		h.EmitToWorkspace(payload.WorkspaceID, EventGenStatusUpdate, payload)
		h.broadcastWorkspaceLocks(payload.WorkspaceID)

	case EventRequestGenEnd:
		payload, ok := decode[genEndPayload](frame.Data)
		if !ok {
			return
		}
		h.reg.releaseLock(payload.ResourceID)
		h.broadcastWorkspaceLocks(payload.WorkspaceID)
		h.EmitToWorkspace(payload.WorkspaceID, EventGenCompleted, map[string]any{"resourceId": payload.ResourceID})
		h.EmitToWorkspace(payload.WorkspaceID, EventFlashcardSetCompleted, map[string]any{"resourceId": payload.ResourceID})

	case EventGetWorkspaceLocks:
		payload, ok := decode[joinWorkspacePayload](frame.Data)
		if !ok {
			return
		}
		c.Send(EventWorkspaceLocksUpdate, h.reg.workspaceLocks(payload.WorkspaceID), nil)

	case EventUserRejoin:
		if c.userID != "" {
			h.reg.join(RoomUser(c.userID), c)
		}
	}
}

func (h *Hub) handleBinary(c *Client, event string, payload []byte) {
	switch event {
	case EventFileUpdateRaw:
		fileID := c.currentFileID()
		if fileID == "" {
			return
		}
		h.EmitBinary(RoomFile(fileID), c.id, EventFileUpdateRaw, payload)
		if h.onFileUpdate != nil {
			h.onFileUpdate(fileID, payload, c.userID)
		}

	case EventFileAwareness:
		fileID := c.currentFileID()
		if fileID == "" {
			return
		}
		h.EmitBinary(RoomFile(fileID), c.id, EventFileAwareness, payload)
	}
}

func (h *Hub) joinFile(c *Client, fileID string) {
	c.mu.Lock()
	c.currentFile = fileID
	c.mu.Unlock()

	h.reg.join(RoomFile(fileID), c)

	presence := h.reg.joinFile(fileID, FilePresence{
		UserID:    c.userID,
		Username:  c.username,
		AvatarURL: c.avatarURL,
	}, c.id)

	h.Emit(RoomFile(fileID), EventFilePresence, presence)

	if h.onFileHydrate == nil {
		return
	}
	state, err := h.onFileHydrate(fileID)
	if err != nil {
		h.log.Warn("file hydrate failed", slog.String("fileId", fileID), slog.String("error", err.Error()))
		return
	}
	if len(state) > 0 {
		c.Send(EventFileUpdateRaw, nil, state)
	}
}

func (h *Hub) expireLock(resourceID, ownerID, workspaceID string) {
	timer := time.NewTimer(lockTTL)
	defer timer.Stop()
	<-timer.C

	if h.reg.releaseLockIfOwner(resourceID, ownerID) {
		h.broadcastWorkspaceLocks(workspaceID)
	}
}

func (c *Client) currentFileID() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.currentFile
}

func orDefault(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
