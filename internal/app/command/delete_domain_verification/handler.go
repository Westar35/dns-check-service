package command

import (
	"context"
	"errors"

	domainaggregate "github.com/Westar35/dns-check-service/internal/domain/aggregate/domain"
	domainaggregatecommand "github.com/Westar35/dns-check-service/internal/domain/aggregate/domain/command"
	accountID "github.com/Westar35/dns-check-service/internal/domain/model/account_id"
	domainname "github.com/Westar35/dns-check-service/internal/domain/model/domain_name"
	domainstatus "github.com/Westar35/dns-check-service/internal/domain/model/domain_status"
	normalizeddomainname "github.com/Westar35/dns-check-service/internal/domain/model/normalized_domain_name"
)

type Handler struct {
	repo domainaggregate.Repository
}

func NewHandler(repo domainaggregate.Repository) *Handler { return &Handler{repo: repo} }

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

	existing, err := h.repo.FindByDomain(ctx, domain)
	if errors.Is(err, domainaggregate.ErrNotFound) {
		return Result{Domain: domain.String(), Status: domainstatus.StatusNotVerified.String()}, nil
	}
	if err != nil {
		return Result{}, err
	}

	updated, err := existing.RemoveVerifiedUser(
		domainaggregatecommand.RemoveVerifiedUser{AccountID: accountID.String()},
	)
	if err != nil {
		return Result{}, err
	}

	if updated.IsEmpty() {
		if err := h.repo.Delete(ctx, domain); err != nil {
			return Result{}, err
		}
	} else {
		if err := h.repo.Save(ctx, updated); err != nil {
			return Result{}, err
		}
	}

	return Result{
		Domain: domain.String(),
		Status: domainstatus.StatusNotVerified.String(),
	}, nil
}
