package query

import (
	"context"

	domainverification "github.com/Westar35/dns-check-service/internal/app/service/domain_verification"
	accountID "github.com/Westar35/dns-check-service/internal/domain/model/account_id"
	domainname "github.com/Westar35/dns-check-service/internal/domain/model/domain_name"
	normalizeddomainname "github.com/Westar35/dns-check-service/internal/domain/model/normalized_domain_name"
)

type Handler struct {
	verification *domainverification.Service
}

func NewHandler(verification *domainverification.Service) *Handler {
	return &Handler{verification: verification}
}

func (h *Handler) Handle(ctx context.Context, query Query) (Result, error) {
	rawDomain, err := domainname.NewDomainName(query.Domain)
	if err != nil {
		return Result{}, err
	}
	domain, err := normalizeddomainname.Normalize(rawDomain)
	if err != nil {
		return Result{}, err
	}
	accountID, err := accountID.New(query.AccountID)
	if err != nil {
		return Result{}, err
	}
	record, err := h.verification.BuildRecord(accountID, domain)
	if err != nil {
		return Result{}, err
	}

	return Result{
		Domain:           record.Domain,
		RecordType:       record.RecordType,
		RecordName:       record.RecordName,
		RecordValue:      record.RecordValue,
		VerificationHash: record.VerificationHash,
	}, nil
}
