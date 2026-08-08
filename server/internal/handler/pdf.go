package handler

import (
	"live_server/internal/middleware"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/response"
	"live_server/internal/service"

	"github.com/gofiber/fiber/v3"
)

type PDFHandler struct {
	pdf *service.PDFService
}

func NewPDFHandler(pdf *service.PDFService) *PDFHandler {
	return &PDFHandler{pdf: pdf}
}

func (h *PDFHandler) Inspect(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	workspaceID, err := objectID(c.FormValue("workspaceId"), "workspaceId is required")
	if err != nil {
		return err
	}

	file, err := c.FormFile("file")
	if err != nil {
		return apperr.BadRequest("A PDF file is required")
	}
	handle, err := file.Open()
	if err != nil {
		return apperr.BadRequest("A PDF file is required")
	}
	defer handle.Close()

	result, err := h.pdf.Inspect(c.Context(), workspaceID, userID, file.Filename, handle)
	if err != nil {
		return err
	}
	return response.Success(c, "PDF inspected", result)
}

func (h *PDFHandler) Generate(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	var body struct {
		WorkspaceID string `json:"workspaceId"`
		Title       string `json:"title"`
		PDFUrl      string `json:"pdfUrl"`
		Fingerprint string `json:"pdfFingerprint"`
		PageCount   int    `json:"pageCount"`
		StartOffset int    `json:"startOffset"`
		EndOffset   int    `json:"endOffset"`
		PDFType     string `json:"pdfType"`
	}
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}
	workspaceID, err := objectID(body.WorkspaceID, "workspaceId is required")
	if err != nil {
		return err
	}

	folder, err := h.pdf.Generate(c.Context(), service.GenerateRequestPDF{
		WorkspaceID: workspaceID,
		UserID:      userID,
		Title:       body.Title,
		PDFUrl:      body.PDFUrl,
		Fingerprint: body.Fingerprint,
		PageCount:   body.PageCount,
		StartOffset: body.StartOffset,
		EndOffset:   body.EndOffset,
		PDFType:     body.PDFType,
	})
	if err != nil {
		return err
	}
	return response.Success(c, "PDF import started", fiber.Map{"folder": folder})
}

func (h *PDFHandler) Retry(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	var body struct {
		FolderID string `json:"folderId"`
	}
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}
	folderID, err := objectID(body.FolderID, "folderId is required")
	if err != nil {
		return err
	}

	if err := h.pdf.Retry(c.Context(), folderID, userID); err != nil {
		return err
	}
	return response.Success(c, "PDF processing restarted", fiber.Map{"folderId": body.FolderID})
}
