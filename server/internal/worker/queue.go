package worker

import (
	"context"
	"encoding/json"

	"github.com/hibiken/asynq"
)

const (
	TaskTermIndex  = "termindex:rebuild"
	TaskPDFProcess = "pdf:process"
)

type PDFPayload struct {
	FolderID    string `json:"folderId"`
	WorkspaceID string `json:"workspaceId"`
	PDFUrl      string `json:"pdfUrl"`
	StartOffset int    `json:"startOffset"`
	EndOffset   int    `json:"endOffset"`
	Title       string `json:"title"`
}

func NewPDFTask(payload PDFPayload) (*asynq.Task, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TaskPDFProcess, body, asynq.MaxRetry(3), asynq.TaskID("pdf:"+payload.FolderID)), nil
}

func NewTermIndexTask() *asynq.Task {
	return asynq.NewTask(TaskTermIndex, nil)
}

func RedisOptions(url string) (asynq.RedisConnOpt, error) {
	return asynq.ParseRedisURI(url)
}

type Enqueuer struct {
	client *asynq.Client
}

func NewEnqueuer(opt asynq.RedisConnOpt) *Enqueuer {
	return &Enqueuer{client: asynq.NewClient(opt)}
}

func (e *Enqueuer) EnqueuePDF(ctx context.Context, payload PDFPayload) error {
	task, err := NewPDFTask(payload)
	if err != nil {
		return err
	}
	_, err = e.client.EnqueueContext(ctx, task)
	return err
}

func (e *Enqueuer) Close() error {
	return e.client.Close()
}
