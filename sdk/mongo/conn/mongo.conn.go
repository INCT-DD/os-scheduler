package mongoconn

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
)

// Checks the MongoDB connection
func CheckConn(mDB *mongo.Database) error {
	if mDB == nil {
		return fmt.Errorf("❌ MongoDB connection is nil, retrying...")
	}

	// Set a timeout to avoid blocking
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := mDB.Client().Ping(ctx, nil)
	if err != nil {
		if strings.Contains(err.Error(), "server selection error") ||
			strings.Contains(err.Error(), "connect: connection refused") {
			return fmt.Errorf("⚠️ MongoDB unavailable: %s", err.Error())
		}
		return err
	}
	return nil
}
