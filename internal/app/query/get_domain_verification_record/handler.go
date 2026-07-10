package query

import (
	"context"

	domainverification "github.com/Westar35/dns-check-service/internal/app/service/domainverification"
	accountID "github.com/Westar35/dns-check-service/internal/domain/model/accountid"
	domainname "github.com/Westar35/dns-check-service/internal/domain/model/domainname"
	normalizeddomainname "github.com/Westar35/dns-check-service/internal/domain/model/normalizeddomainname"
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
	domain, err := normalizeddomainname.NewNormalizedDomainName(rawDomain.String())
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
