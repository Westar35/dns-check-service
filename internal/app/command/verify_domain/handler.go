package command

import (
	"context"
	"errors"
	"time"

	domainverification "github.com/Westar35/dns-check-service/internal/app/service/domain_verification"
	domainaggregate "github.com/Westar35/dns-check-service/internal/domain/aggregate/domain"
	domainaggregatecommand "github.com/Westar35/dns-check-service/internal/domain/aggregate/domain/command"
	accountID "github.com/Westar35/dns-check-service/internal/domain/model/account_id"
	domainname "github.com/Westar35/dns-check-service/internal/domain/model/domain_name"
	domainstatus "github.com/Westar35/dns-check-service/internal/domain/model/domain_status"
	normalizeddomainname "github.com/Westar35/dns-check-service/internal/domain/model/normalized_domain_name"
)

type Handler struct {
	repo         domainaggregate.Repository
	verification *domainverification.Service
}

func NewHandler(
	repo domainaggregate.Repository,
	verification *domainverification.Service,
) *Handler {
	return &Handler{repo: repo, verification: verification}
}

func (h *Handler) Handle(ctx context.Context, command Command) (Result, error) {
	rawDomain, err := domainname.NewDomainName(command.Domain)
	if err != nil {
		return Result{}, err
	}
	domain, err := normalizeddomainname.Normalize(rawDomain)
	if err != nil {
		return Result{}, err
	}
	accountID, err := accountID.New(command.AccountID)
	if err != nil {
		return Result{}, err
	}

	record, err := h.verification.BuildRecord(accountID, domain)
	if err != nil {
		return Result{}, err
	}

	found, err := h.verification.Check(ctx, record)
	if err != nil {
		return Result{}, err
	}
	if !found {
		return Result{Domain: domain.String(), Status: domainstatus.StatusNotVerified.String()}, nil
	}

	now := time.Now().UTC()
	existing, err := h.repo.FindByDomain(ctx, domain)

	var agg domainaggregate.Domain
	switch {
	case errors.Is(err, domainaggregate.ErrNotFound):
		agg, err = domainaggregate.Create(domainaggregatecommand.CreateDomain{
			Domain:     domain.String(),
			AccountID:  accountID.String(),
			VerifiedAt: now,
		})
	case err == nil:
		agg, err = existing.AddOrUpdateVerifiedUser(domainaggregatecommand.AddOrUpdateVerifiedUser{
			AccountID:  accountID.String(),
			VerifiedAt: now,
		})

	}
	if err != nil {
		return Result{}, err
	}

	if err := h.repo.Save(ctx, agg); err != nil {
		return Result{}, err
	}

	user, _ := agg.VerifiedUserFor(accountID)
	verifiedAt := user.VerifiedAt()
	return Result{
		Domain:     domain.String(),
		Status:     domainstatus.StatusVerified.String(),
		VerifiedAt: &verifiedAt,
	}, nil
}
