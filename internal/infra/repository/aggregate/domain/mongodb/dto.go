package mongodb

import (
	"time"

	domainaggregate "github.com/Westar35/dns-check-service/internal/domain/aggregate/domain"
	verifieduser "github.com/Westar35/dns-check-service/internal/domain/aggregate/domain/model/verified_user"
	accountID "github.com/Westar35/dns-check-service/internal/domain/model/account_id"
	dnsrecord "github.com/Westar35/dns-check-service/internal/domain/model/dns_record"
	normalizeddomainname "github.com/Westar35/dns-check-service/internal/domain/model/normalized_domain_name"
	hash "github.com/Westar35/dns-check-service/internal/domain/model/verification_hash"
)

type verifiedUserDTO struct {
	AccountID        string    `bson:"account_id"`
	VerificationHash string    `bson:"verification_hash"`
	RecordName       string    `bson:"record_name"`
	RecordValue      string    `bson:"record_value"`
	VerifiedAt       time.Time `bson:"verified_at"`
	CreatedAt        time.Time `bson:"created_at"`
	UpdatedAt        time.Time `bson:"updated_at"`
}

type domainDTO struct {
	Domain        string            `bson:"domain"`
	CreatedAt     time.Time         `bson:"created_at"`
	UpdatedAt     time.Time         `bson:"updated_at"`
	VerifiedUsers []verifiedUserDTO `bson:"verified_users"`
}

func fromDTO(dto domainDTO) (domainaggregate.Domain, error) {
	domainName, err := normalizeddomainname.NewNormalizedDomainName(dto.Domain)
	if err != nil {
		return domainaggregate.Domain{}, err
	}

	users := make([]verifieduser.VerifiedUser, 0, len(dto.VerifiedUsers))
	for _, u := range dto.VerifiedUsers {
		accountID, err := accountID.New(u.AccountID)
		if err != nil {
			return domainaggregate.Domain{}, err
		}
		hash, err := hash.GenerateVerificationHash(accountID, domainName)
		if err != nil {
			return domainaggregate.Domain{}, err
		}
		record, err := dnsrecord.BuildDNSRecordFor(domainName, hash)
		if err != nil {
			return domainaggregate.Domain{}, err
		}
		verifiedUser, err := verifieduser.NewVerifiedUser(accountID, hash, record, u.VerifiedAt, u.CreatedAt, u.UpdatedAt)
		if err != nil {
			return domainaggregate.Domain{}, err
		}
		users = append(users, verifiedUser)
	}
	return domainaggregate.Restore(domainName, users, dto.CreatedAt, dto.UpdatedAt)
}

func toDTO(domain domainaggregate.Domain) domainDTO {
	users := make([]verifiedUserDTO, 0, len(domain.VerifiedUsers()))
	for _, u := range domain.VerifiedUsers() {
		users = append(users, verifiedUserDTO{
			AccountID:        u.AccountID().String(),
			VerificationHash: u.VerificationHash().String(),
			RecordName:       u.Record().RecordName().String(),
			RecordValue:      u.Record().RecordValue().String(),
			VerifiedAt:       u.VerifiedAt(),
			CreatedAt:        u.CreatedAt(),
			UpdatedAt:        u.UpdatedAt(),
		})
	}
	return domainDTO{
		Domain:        domain.DomainName().String(),
		CreatedAt:     domain.CreatedAt(),
		UpdatedAt:     domain.UpdatedAt(),
		VerifiedUsers: users,
	}
}
