package handler

import (
	"live_server/internal/pkg/apperr"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func objectID(raw, message string) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(raw)
	if err != nil {
		return bson.NilObjectID, apperr.BadRequest(message)
	}
	return id, nil
}
