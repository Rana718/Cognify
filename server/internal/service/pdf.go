package service

import (
	"context"
	"io"
	"log/slog"
	"strings"

	"live_server/internal/model"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/cloudinary"
	"live_server/internal/pkg/pdf"
	"live_server/internal/repository"
	"live_server/internal/worker"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type PDFService struct {
	folders    *repository.FolderRepository
	workspaces *repository.WorkspaceRepository
	files      *repository.FileRepository

	guard   *Guard
	media   *cloudinary.Client
	queue   *worker.Enqueuer
	extract *pdf.Extractor
	log     *slog.Logger
}

func NewPDFService(
	folders *repository.FolderRepository,
	workspaces *repository.WorkspaceRepository,
	files *repository.FileRepository,
	guard *Guard,
	media *cloudinary.Client,
	queue *worker.Enqueuer,
	extract *pdf.Extractor,
	log *slog.Logger,
) *PDFService {
	return &PDFService{
		folders: folders, workspaces: workspaces, files: files,
		guard: guard, media: media, queue: queue, extract: extract, log: log,
	}
}

type InspectResult struct {
	PDFUrl        string `json:"pdfUrl"`
	Fingerprint   string `json:"pdfFingerprint"`
	PageCount     int    `json:"pageCount"`
	StartOffset   int    `json:"startOffset"`
	EndOffset     int    `json:"endOffset"`
	PDFType       string `json:"pdfType"`
	Confidence    string `json:"confidence"`
	Reason        string `json:"reason"`
	DuplicateOfID string `json:"duplicateOfFolderId,omitempty"`
}

func (s *PDFService) Inspect(ctx context.Context, workspaceID, userID bson.ObjectID, filename string, content io.Reader) (*InspectResult, error) {
	if _, err := s.guard.Workspace(ctx, workspaceID, userID); err != nil {
		return nil, err
	}

	data, err := io.ReadAll(io.LimitReader(content, 200<<20))
	if err != nil {
		return nil, apperr.BadRequest("Failed to read PDF")
	}
	if len(data) == 0 {
		return nil, apperr.BadRequest("A PDF file is required")
	}

	fingerprint := pdf.Fingerprint(data)

	existing, err := s.folders.FindOneOrNil(ctx, bson.M{
		"workspaceId":    workspaceID.Hex(),
		"pdfFingerprint": fingerprint,
	})
	if err != nil {
		return nil, err
	}

	pageCount := pdf.CountPages(data)
	if pageCount == 0 {
		return nil, apperr.BadRequest("Could not read the PDF page count")
	}

	upload, err := s.media.Upload(ctx, filename, strings.NewReader(string(data)), "studysprout-pdfs", cloudinary.ResourceAuto)
	if err != nil {
		return nil, err
	}

	result := &InspectResult{
		PDFUrl:      upload.SecureURL,
		Fingerprint: fingerprint,
		PageCount:   pageCount,
		StartOffset: 1,
		EndOffset:   pageCount,
	}
	if existing != nil {
		result.DuplicateOfID = existing.ID.Hex()
	}

	detected := pdf.DetectType(pageCount, "", 0)
	result.PDFType = detected.Type
	result.Confidence = detected.Confidence
	result.Reason = detected.Reason

	return result, nil
}

type GenerateRequestPDF struct {
	WorkspaceID bson.ObjectID
	UserID      bson.ObjectID
	Title       string
	PDFUrl      string
	Fingerprint string
	PageCount   int
	StartOffset int
	EndOffset   int
	PDFType     string
}

func (s *PDFService) Generate(ctx context.Context, req GenerateRequestPDF) (*model.Folder, error) {
	if s.queue == nil {
		return nil, apperr.New(503, "PDF processing is not configured")
	}
	if req.PDFUrl == "" {
		return nil, apperr.BadRequest("pdfUrl is required")
	}
	if _, err := s.guard.Workspace(ctx, req.WorkspaceID, req.UserID); err != nil {
		return nil, err
	}

	if req.StartOffset <= 0 {
		req.StartOffset = 1
	}
	if req.EndOffset <= 0 || req.EndOffset > req.PageCount {
		req.EndOffset = req.PageCount
	}

	title := req.Title
	if strings.TrimSpace(title) == "" {
		title = "Imported PDF"
	}

	folder := &model.Folder{
		Title:          title,
		IconID:         "⏳",
		Workspace:      req.WorkspaceID.Hex(),
		IsPDFWorkspace: true,
		Status:         "processing",
		PDFUrl:         req.PDFUrl,
		PDFFingerprint: req.Fingerprint,
		PageCount:      req.PageCount,
		StartOffset:    req.StartOffset,
		EndOffset:      req.EndOffset,
		PDFType:        req.PDFType,
		CreatedAt:      now(),
		UpdatedAt:      now(),
	}

	folderID, err := s.folders.Insert(ctx, folder)
	if err != nil {
		return nil, err
	}
	folder.ID = folderID

	if err := s.workspaces.AddFolder(ctx, req.WorkspaceID, folderID); err != nil {
		return nil, err
	}

	if err := s.queue.EnqueuePDF(ctx, worker.PDFPayload{
		FolderID:    folderID.Hex(),
		WorkspaceID: req.WorkspaceID.Hex(),
		PDFUrl:      req.PDFUrl,
		StartOffset: req.StartOffset,
		EndOffset:   req.EndOffset,
		Title:       title,
	}); err != nil {
		_ = s.folders.UpdateByID(ctx, folderID, bson.M{"$set": bson.M{"status": "error"}})
		return nil, apperr.Internal(err, "Failed to queue PDF processing")
	}

	return folder, nil
}

func (s *PDFService) Retry(ctx context.Context, folderID, userID bson.ObjectID) error {
	folder, err := s.folders.FindByID(ctx, folderID)
	if err != nil {
		return err
	}
	if folder.PDFUrl == "" {
		return apperr.BadRequest("This folder has no PDF to retry")
	}

	workspaceID, err := bson.ObjectIDFromHex(folder.Workspace)
	if err != nil {
		return apperr.BadRequest("Folder has no valid workspace")
	}
	if _, err := s.guard.Workspace(ctx, workspaceID, userID); err != nil {
		return err
	}
	if s.queue == nil {
		return apperr.New(503, "PDF processing is not configured")
	}

	if err := s.folders.UpdateByID(ctx, folderID, bson.M{"$set": bson.M{
		"status": "processing", "currentFileCount": 0, "progress": 0,
	}}); err != nil {
		return err
	}

	return s.queue.EnqueuePDF(ctx, worker.PDFPayload{
		FolderID:    folderID.Hex(),
		WorkspaceID: workspaceID.Hex(),
		PDFUrl:      folder.PDFUrl,
		StartOffset: folder.StartOffset,
		EndOffset:   folder.EndOffset,
		Title:       folder.Title,
	})
}
