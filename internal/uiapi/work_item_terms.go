package uiapi

import (
	"context"

	"github.com/dynamiscode/dyco-gym/internal/engagement"
	"github.com/dynamiscode/dyco-gym/internal/identity"
)

func (h *Handler) workItemLabels(ctx context.Context, principal identity.Principal, workspaceID identity.WorkspaceID) (engagement.Labels, error) {
	if h.home == nil {
		return engagement.Labels{}, nil
	}
	return h.home.Labels(ctx, principal, workspaceID)
}
