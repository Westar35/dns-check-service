package domain_aggregate_domain

import (
	"time"

	normDomainName "github.com/Westar35/dns-check-service/internal/domain/model/normalizeddomainname"
	verifieduser "github.com/Westar35/dns-check-service/internal/domain/aggregate/domain/model/verifieduser"
)

type Domain struct {
	domainName    normDomainName.NormalizedDomainName
	verifiedUsers []verifieduser.VerifiedUser
	createdAt     time.Time
	updatedAt     time.Time
}

func Create() (Domain, error) {
	return Domain{}, nil
}