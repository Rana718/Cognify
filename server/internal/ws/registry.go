package ws

import (
	"encoding/json"
	"sync"
	"time"
)

type Frame struct {
	Event string          `json:"event"`
	Data  json.RawMessage `json:"data,omitempty"`
	AckID string          `json:"ackId,omitempty"`
}

type Outbound struct {
	Event  string `json:"event"`
	Data   any    `json:"data,omitempty"`
	AckID  string `json:"ackId,omitempty"`
	binary []byte
}

type FilePresence struct {
	UserID    string `json:"userId"`
	Username  string `json:"username"`
	AvatarURL string `json:"avatarUrl,omitempty"`
}

type GenerationLock struct {
	OwnerID      string `json:"ownerId"`
	WorkspaceID  string `json:"workspaceId"`
	Username     string `json:"username"`
	Progress     int    `json:"progress"`
	ResourceID   string `json:"resourceId"`
	ParentID     string `json:"parentId"`
	CurrentCount int    `json:"currentCount"`
	TotalCards   int    `json:"totalCards"`

	grantedAt time.Time
}

type fileUser struct {
	userID    string
	username  string
	avatarURL string
	sockets   map[string]bool
}

type registry struct {
	mu sync.RWMutex

	rooms map[string]map[*Client]bool

	workspacePresence map[string]map[string]map[string]bool
	filePresence      map[string]map[string]*fileUser
	locks             map[string]*GenerationLock
}

func newRegistry() *registry {
	return &registry{
		rooms:             make(map[string]map[*Client]bool),
		workspacePresence: make(map[string]map[string]map[string]bool),
		filePresence:      make(map[string]map[string]*fileUser),
		locks:             make(map[string]*GenerationLock),
	}
}

func (r *registry) join(room string, c *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.rooms[room] == nil {
		r.rooms[room] = make(map[*Client]bool)
	}
	r.rooms[room][c] = true
}

func (r *registry) leave(room string, c *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if members, ok := r.rooms[room]; ok {
		delete(members, c)
		if len(members) == 0 {
			delete(r.rooms, room)
		}
	}
}

func (r *registry) leaveAll(c *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for room, members := range r.rooms {
		if members[c] {
			delete(members, c)
			if len(members) == 0 {
				delete(r.rooms, room)
			}
		}
	}
}

func (r *registry) members(room string) []*Client {
	r.mu.RLock()
	defer r.mu.RUnlock()
	members := r.rooms[room]
	out := make([]*Client, 0, len(members))
	for c := range members {
		out = append(out, c)
	}
	return out
}

func (r *registry) joinWorkspace(workspaceID, userID, socketID string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.workspacePresence[workspaceID] == nil {
		r.workspacePresence[workspaceID] = make(map[string]map[string]bool)
	}
	users := r.workspacePresence[workspaceID]
	if users[userID] == nil {
		users[userID] = make(map[string]bool)
	}
	users[userID][socketID] = true

	return keys(users)
}

func (r *registry) leaveWorkspace(workspaceID, userID, socketID string) ([]string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	users, ok := r.workspacePresence[workspaceID]
	if !ok {
		return nil, false
	}
	sockets, ok := users[userID]
	if !ok {
		return nil, false
	}

	delete(sockets, socketID)
	if len(sockets) > 0 {
		return keys(users), false
	}

	delete(users, userID)
	if len(users) == 0 {
		delete(r.workspacePresence, workspaceID)
	}
	return keys(users), true
}

func (r *registry) joinFile(fileID string, p FilePresence, socketID string) []FilePresence {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.filePresence[fileID] == nil {
		r.filePresence[fileID] = make(map[string]*fileUser)
	}
	users := r.filePresence[fileID]

	if existing, ok := users[p.UserID]; ok {
		existing.sockets[socketID] = true
	} else {
		users[p.UserID] = &fileUser{
			userID:    p.UserID,
			username:  p.Username,
			avatarURL: p.AvatarURL,
			sockets:   map[string]bool{socketID: true},
		}
	}
	return filePresenceList(users)
}

func (r *registry) leaveFile(fileID, userID, socketID string) ([]FilePresence, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	users, ok := r.filePresence[fileID]
	if !ok {
		return nil, false
	}
	session, ok := users[userID]
	if !ok {
		return nil, false
	}

	delete(session.sockets, socketID)
	if len(session.sockets) > 0 {
		return filePresenceList(users), false
	}

	delete(users, userID)
	if len(users) == 0 {
		delete(r.filePresence, fileID)
		return nil, true
	}
	return filePresenceList(users), true
}

func (r *registry) workspaceLocks(workspaceID string) []*GenerationLock {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := []*GenerationLock{}
	for _, lock := range r.locks {
		if lock.WorkspaceID == workspaceID {
			out = append(out, lock)
		}
	}
	return out
}

func (r *registry) acquireLock(lock *GenerationLock) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.locks[lock.ResourceID]; exists {
		return "already_locked", false
	}
	if lock.ParentID != "" {
		if _, exists := r.locks[lock.ParentID]; exists {
			return "parent_locked", false
		}
	}
	for _, state := range r.locks {
		if state.ParentID == lock.ResourceID {
			return "child_locked", false
		}
	}

	lock.grantedAt = time.Now()
	r.locks[lock.ResourceID] = lock
	return "", true
}

func (r *registry) updateLock(resourceID string, progress, current, total int) (*GenerationLock, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	lock, ok := r.locks[resourceID]
	if !ok {
		return nil, false
	}
	lock.Progress = progress
	lock.CurrentCount = current
	lock.TotalCards = total
	return lock, true
}

func (r *registry) releaseLock(resourceID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.locks, resourceID)
}

func (r *registry) releaseLockIfOwner(resourceID, ownerID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	lock, ok := r.locks[resourceID]
	if !ok || lock.OwnerID != ownerID {
		return false
	}
	delete(r.locks, resourceID)
	return true
}

func (r *registry) releaseLocksOwnedBy(ownerID string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	var workspaces []string
	for id, lock := range r.locks {
		if lock.OwnerID == ownerID {
			workspaces = append(workspaces, lock.WorkspaceID)
			delete(r.locks, id)
		}
	}
	return workspaces
}

func keys(m map[string]map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func filePresenceList(users map[string]*fileUser) []FilePresence {
	out := make([]FilePresence, 0, len(users))
	for _, u := range users {
		out = append(out, FilePresence{UserID: u.userID, Username: u.username, AvatarURL: u.avatarURL})
	}
	return out
}
