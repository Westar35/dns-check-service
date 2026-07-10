package mapper

import (
	"errors"

	"connectrpc.com/connect"

	sitev1 "github.com/Westar35/dns-check-service/gen/site_verification/v1"
	domainaggregate "github.com/Westar35/dns-check-service/internal/domain/aggregate/domain"
)

func MapError(err error) error {
	switch {
	case errors.Is(err, domainaggregate.ErrNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	default:
		return connect.NewError(connect.CodeInvalidArgument, err)
	}
}

func MapStatus(status string) sitev1.DomainStatus {
	if status == "VERIFIED" {
		return sitev1.DomainStatus_DOMAIN_STATUS_VERIFIED
	}
	return sitev1.DomainStatus_DOMAIN_STATUS_NOT_VERIFIED
}
