package query

import (
	"context"
	"errors"

	domainaggregate "github.com/Westar35/dns-check-service/internal/domain/aggregate/domain"
	accountID "github.com/Westar35/dns-check-service/internal/domain/model/account_id"
	domainname "github.com/Westar35/dns-check-service/internal/domain/model/domain_name"
	domainstatus "github.com/Westar35/dns-check-service/internal/domain/model/domain_status"
	normalizeddomain "github.com/Westar35/dns-check-service/internal/domain/model/normalized_domain_name"
)

type Handler struct {
	repo domainaggregate.Repository
}

func NewHandler(repo domainaggregate.Repository) *Handler { return &Handler{repo: repo} }

func (h *Handler) Handle(ctx context.Context, query Query) (Result, error) {
	rawDomain, err := domainname.NewDomainName(query.Domain)
	if err != nil {
		return Result{}, err
	}
	domain, err := normalizeddomain.Normalize(rawDomain)
	if err != nil {
		return Result{}, err
	}
	accountID, err := accountID.New(query.AccountID)
	if err != nil {
		return Result{}, err
	}

	agg, err := h.repo.FindByDomain(ctx, domain)
	if errors.Is(err, domainaggregate.ErrNotFound) {
		return Result{Domain: domain.String(), Status: domainstatus.StatusNotVerified.String()}, nil
	}
	if err != nil {
		return Result{}, err
	}

	user, ok := agg.VerifiedUserFor(accountID)
	if !ok {
		return Result{Domain: domain.String(), Status: domainstatus.StatusNotVerified.String()}, nil
	}

	verifiedAt := user.VerifiedAt()
	return Result{
		Domain:     domain.String(),
		Status:     domainstatus.StatusVerified.String(),
		VerifiedAt: &verifiedAt,
	}, nil
}
