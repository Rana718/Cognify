package service

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"time"

	"live_server/internal/model"
	"live_server/internal/pkg/apperr"
	"live_server/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const resultsPerType = 15

type SearchResult struct {
	ID              string    `json:"_id"`
	Type            string    `json:"type"`
	Title           string    `json:"title"`
	IconID          string    `json:"iconId,omitempty"`
	WorkspaceID     string    `json:"workspaceId"`
	WorkspaceTitle  string    `json:"workspaceTitle"`
	FolderID        string    `json:"folderId,omitempty"`
	FolderTitle     string    `json:"folderTitle,omitempty"`
	MatchedInBody   bool      `json:"matchedInContent,omitempty"`
	Snippet         string    `json:"snippet,omitempty"`
	UpdatedAt       string    `json:"updatedAt"`
	updatedAtSortBy time.Time `json:"-"`
}

type SearchService struct {
	workspaces *repository.WorkspaceRepository
	folders    *repository.FolderRepository
	files      *repository.FileRepository
}

func NewSearchService(workspaces *repository.WorkspaceRepository, folders *repository.FolderRepository, files *repository.FileRepository) *SearchService {
	return &SearchService{workspaces: workspaces, folders: folders, files: files}
}

func (s *SearchService) Search(ctx context.Context, userID bson.ObjectID, query, kind string, scoped *bson.ObjectID) ([]SearchResult, error) {
	query = strings.TrimSpace(query)
	if len(query) < 2 {
		return nil, apperr.BadRequest("Query must be atleast 2 characters")
	}

	accessible, err := s.workspaces.AccessibleIDs(ctx, userID, scoped)
	if err != nil {
		return nil, err
	}
	if len(accessible) == 0 {
		return []SearchResult{}, nil
	}

	workspaceIDs := make([]bson.ObjectID, 0, len(accessible))
	titles := make(map[string]string, len(accessible))
	hexIDs := make([]string, 0, len(accessible))
	for _, w := range accessible {
		workspaceIDs = append(workspaceIDs, w.ID)
		hexIDs = append(hexIDs, w.ID.Hex())
		titles[w.ID.Hex()] = fallback(w.Title, "Untitled Workspace")
	}

	pattern := regexp.QuoteMeta(query)
	rx := bson.M{"$regex": pattern, "$options": "i"}
	matcher := regexp.MustCompile("(?i)" + pattern)

	results := []SearchResult{}

	if kind == "all" || kind == "workspace" {
		rows, err := s.workspaces.Find(ctx,
			bson.M{"_id": bson.M{"$in": workspaceIDs}, "title": rx},
			options.Find().SetLimit(resultsPerType),
		)
		if err != nil {
			return nil, err
		}
		for _, w := range rows {
			title := fallback(w.Title, "Untitled Workspace")
			results = append(results, SearchResult{
				ID: w.ID.Hex(), Type: "workspace", Title: title, IconID: w.IconID,
				WorkspaceID: w.ID.Hex(), WorkspaceTitle: title,
				UpdatedAt: iso(w.UpdatedAt), updatedAtSortBy: w.UpdatedAt,
			})
		}
	}

	if kind == "all" || kind == "folder" {
		rows, err := s.folders.Find(ctx,
			bson.M{"workspaceId": bson.M{"$in": hexIDs}, "title": rx, "inTrash": bson.M{"$ne": true}},
			options.Find().SetLimit(resultsPerType),
		)
		if err != nil {
			return nil, err
		}
		for _, f := range rows {
			wsTitle, ok := titles[f.Workspace]
			if !ok {
				continue
			}
			results = append(results, SearchResult{
				ID: f.ID.Hex(), Type: "folder", Title: fallback(f.Title, "Untitled"), IconID: f.IconID,
				WorkspaceID: f.Workspace, WorkspaceTitle: wsTitle,
				UpdatedAt: iso(f.UpdatedAt), updatedAtSortBy: f.UpdatedAt,
			})
		}
	}

	if kind == "all" || kind == "file" {
		rows, err := s.files.Find(ctx,
			bson.M{
				"workspaceId": bson.M{"$in": workspaceIDs},
				"inTrash":     bson.M{"$ne": true},
				"$or": []bson.M{
					{"title": rx},
					{"plainText": rx},
				},
			},
			options.Find().SetLimit(resultsPerType),
		)
		if err != nil {
			return nil, err
		}

		folderIDs := []bson.ObjectID{}
		for _, f := range rows {
			if f.Folder != nil {
				folderIDs = append(folderIDs, *f.Folder)
			}
		}
		folderTitles := map[string]string{}
		if len(folderIDs) > 0 {
			parents, err := s.folders.Find(ctx, bson.M{"_id": bson.M{"$in": folderIDs}})
			if err != nil {
				return nil, err
			}
			for _, p := range parents {
				folderTitles[p.ID.Hex()] = fallback(p.Title, "Untitled")
			}
		}

		for _, f := range rows {
			if f.Workspace == nil {
				continue
			}
			wsTitle, ok := titles[f.Workspace.Hex()]
			if !ok {
				continue
			}

			titleMatch := matcher.MatchString(f.Title)
			contentMatch := !titleMatch && f.PlainText != "" && matcher.MatchString(f.PlainText)

			result := SearchResult{
				ID: f.ID.Hex(), Type: "file", Title: fallback(f.Title, "Untitled"), IconID: f.IconID,
				WorkspaceID: f.Workspace.Hex(), WorkspaceTitle: wsTitle,
				MatchedInBody: contentMatch,
			}
			if f.Folder != nil {
				result.FolderID = f.Folder.Hex()
				result.FolderTitle = folderTitles[result.FolderID]
			}
			if contentMatch {
				result.Snippet = extractSnippet(f.PlainText, query)
			}

			stamp := f.LastUpdated
			if stamp.IsZero() {
				stamp = f.UpdatedAt
			}
			result.UpdatedAt = iso(stamp)
			result.updatedAtSortBy = stamp
			results = append(results, result)
		}
	}

	sort.SliceStable(results, func(i, j int) bool {
		bi, bj := boolToInt(results[i].MatchedInBody), boolToInt(results[j].MatchedInBody)
		if bi != bj {
			return bi < bj
		}
		return results[i].updatedAtSortBy.After(results[j].updatedAtSortBy)
	})

	return results, nil
}

func extractSnippet(text, query string) string {
	idx := strings.Index(strings.ToLower(text), strings.ToLower(query))
	if idx == -1 {
		if len(text) > 100 {
			return text[:100] + "..."
		}
		return text
	}

	start := max(0, idx-40)
	end := min(len(text), idx+len(query)+60)

	snippet := text[start:end]
	if start > 0 {
		snippet = "..." + snippet
	}
	if end < len(text) {
		snippet += "..."
	}
	return snippet
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func iso(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

func modelTitles(files []model.File) map[string]string {
	out := make(map[string]string, len(files))
	for _, f := range files {
		out[f.ID.Hex()] = f.Title
	}
	return out
}
