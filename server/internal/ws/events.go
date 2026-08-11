package ws

const (
	EventWorkspaceJoin   = "workspace:join"
	EventWorkspaceLeave  = "workspace:leave"
	EventWorkspaceDenied = "workspace:denied"
	EventPresenceUpdate  = "presence:update"

	EventEditingStart  = "presence:remote-editing-start"
	EventEditingTyping = "presence:remote-editing-typing"
	EventEditingStop   = "presence:remote-editing-stop"

	EventFileJoin      = "file:join"
	EventFileLeave     = "file:leave"
	EventFilePresence  = "file:presence"
	EventFileUpdateRaw = "file:update-raw"
	EventFileUpdate    = "file:update"
	EventFileAwareness = "file:awareness-update"

	EventRequestGenStart   = "request_gen_start"
	EventReportProgress    = "report_progress"
	EventRequestGenEnd     = "request_gen_end"
	EventGetWorkspaceLocks = "get_workspace_locks"

	EventLockGranted          = "lock_granted"
	EventLockDenied           = "lock_denied"
	EventGenStatusUpdate      = "gen_status_update"
	EventGenCompleted         = "gen_completed"
	EventWorkspaceLocksUpdate = "workspace_locks_update"

	EventFlashcardSetCreated   = "flashcard_set_created"
	EventFlashcardSetDeleted   = "flashcard_set_deleted"
	EventFlashcardSetCompleted = "flashcard_set_completed"

	EventWorkspaceTreeUpdate = "workspace:tree:update"
	EventMembersUpdate       = "members:update"

	EventNotificationNew     = "notification:new"
	EventWorkspaceInvitation = "workspace-invitation"
	EventInvitationResponse  = "workspace-invitation-response"
	EventWorkspaceJoined     = "workspace:joined"
	EventWorkspaceLeft       = "workspace:left"

	EventUserRejoin = "user:rejoin"
	EventAck        = "ack"
	EventConnected  = "connected"
)

const (
	TreeFolderCreated  = "folder_created"
	TreeFolderUpdated  = "folder_updated"
	TreeFolderTrashed  = "folder_trashed"
	TreeFolderRestored = "folder_restored"
	TreeFolderDeleted  = "folder_deleted"

	TreeFileCreated  = "file_created"
	TreeFileUpdated  = "file_updated"
	TreeFileTrashed  = "file_trashed"
	TreeFileRestored = "file_restored"
	TreeFileDeleted  = "file_deleted"

	TreeFileStatsUpdated = "file_stats_updated"
	TreeActivityCreated  = "activity_created"
	TreeUsageUpdated     = "usage_updated"

	TreeFlashcardSetUpdated     = "flashcard_set_updated"
	TreeFlashcardSetOutdated    = "flashcard_set_outdated"
	TreeFlashcardSetRegenerated = "flashcard_set_regenerated"
	TreeFlashcardCardRegen      = "flashcard_card_regenerated"

	TreePDFProcessing      = "pdf_processing"
	TreePDFFileCreated     = "pdf_file_created"
	TreePDFFolderCompleted = "pdf_folder_completed"
	TreePDFFolderError     = "pdf_folder_error"
	TreePDFTotalFiles      = "pdf_total_files_update"
	TreePDFParseProgress   = "pdf_parse_progress"
)

type TreeUpdate struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

func RoomWorkspace(id string) string { return "workspace:" + id }
func RoomFile(id string) string      { return "file:" + id }
func RoomUser(id string) string      { return "user:" + id }
