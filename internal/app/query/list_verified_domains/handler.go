package query

import (
	"context"

	domainaggregate "github.com/Westar35/dns-check-service/internal/domain/aggregate/domain"
	accountID "github.com/Westar35/dns-check-service/internal/domain/model/account_id"
)

type Handler struct {
	repo domainaggregate.Repository
}

func NewHandler(repo domainaggregate.Repository) *Handler { return &Handler{repo: repo} }

func (h *Handler) Handle(ctx context.Context, query Query) (Result, error) {
	accountID, err := accountID.New(query.AccountID)
	if err != nil {
		return Result{}, err
	}

	domains, err := h.repo.ListByAccount(ctx, accountID)
	if err != nil {
		return Result{}, err
	}

	items := make([]Item, 0, len(domains))
	for _, agg := range domains {
		user, ok := agg.VerifiedUserFor(accountID)
		if !ok {
			continue
		}
		items = append(items, Item{
			Domain:     agg.DomainName().String(),
			Status:     agg.StatusFor(accountID).String(),
			VerifiedAt: user.VerifiedAt(),
			CreatedAt:  user.CreatedAt(),
			UpdatedAt:  user.UpdatedAt(),
		})
	}
	return Result{Items: items}, nil
}
