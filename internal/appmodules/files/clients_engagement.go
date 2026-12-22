package files

import (
	"context"
	"database/sql"
	"errors"

	"github.com/dynamiscode/dyco-gym/internal/engagement"
	appfiles "github.com/dynamiscode/dyco-gym/internal/files"
	"github.com/dynamiscode/dyco-gym/internal/identity"
	"github.com/dynamiscode/dyco-gym/internal/platform/id"
)

// AttachEngagement enables agreement-file links only when both Clients and Files are selected.
func AttachEngagement(engagementService *engagement.Service, fileService *appfiles.Service) {
	engagementService.SetAgreementFileLookup(func(ctx context.Context, tx *sql.Tx, workspaceID identity.WorkspaceID, fileID string) (int64, error) {
		key, err := id.DecodeKey(id.TypeFile, fileID)
		if err != nil {
			return 0, engagement.ErrInvalidInput
		}
		if _, err := fileService.GetInTx(ctx, tx, workspaceID, appfiles.FileID(key)); errors.Is(err, appfiles.ErrNotFound) {
			return 0, engagement.ErrInvalidInput
		} else if err != nil {
			return 0, err
		}
		return key, nil
	})
}
