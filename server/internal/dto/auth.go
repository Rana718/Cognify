package dto

type SignUpRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type VerifyCodeRequest struct {
	Username string `json:"username"`
	Code     string `json:"code"`
}

type LoginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token"`
	UserID   string `json:"userId"`
	Password string `json:"password"`
}

type FeedbackRequest struct {
	UserEmail string `json:"userEmail"`
	Feedbacks []struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"feedbacks"`
}

type LastStudiedRequest struct {
	SetID        string  `json:"setId"`
	SetTitle     string  `json:"setTitle"`
	CardIndex    int     `json:"cardIndex"`
	TotalCards   int     `json:"totalCards"`
	ResourceType string  `json:"resourceType"`
	WorkspaceID  string  `json:"workspaceId"`
	FolderID     *string `json:"folderId"`
}
