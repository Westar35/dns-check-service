package domain_verification

import (
	"context"
	"errors"
	"net"

	accountID "github.com/Westar35/dns-check-service/internal/domain/model/account_id"
	dnsrecord "github.com/Westar35/dns-check-service/internal/domain/model/dns_record"
	domain "github.com/Westar35/dns-check-service/internal/domain/model/normalized_domain_name"
	recordname "github.com/Westar35/dns-check-service/internal/domain/model/record_name"
	verificationhash "github.com/Westar35/dns-check-service/internal/domain/model/verification_hash"
)

type DNSResolver interface {
	LookupTXT(ctx context.Context, name recordname.RecordName) ([]string, error)
}

type Service struct {
	dns DNSResolver
}

func New(dns DNSResolver) *Service { return &Service{dns: dns} }

func (s *Service) BuildRecord(
	accountID accountID.AccountID,
	domain domain.NormalizedDomainName,
) (VerificationRecord, error) {
	hash, err := verificationhash.GenerateVerificationHash(accountID, domain)
	if err != nil {
		return VerificationRecord{}, err
	}
	record, err := dnsrecord.BuildDNSRecordFor(domain, hash)
	if err != nil {
		return VerificationRecord{}, err
	}

	return VerificationRecord{
		Domain:           domain.String(),
		RecordType:       record.RecordType(),
		RecordName:       record.RecordName().String(),
		RecordValue:      record.RecordValue().String(),
		VerificationHash: hash.String(),
	}, nil
}

func (s *Service) Check(ctx context.Context, record VerificationRecord) (bool, error) {
	recordName, err := recordname.NewRecordName(record.RecordName)
	if err != nil {
		return false, err
	}
	txts, err := s.dns.LookupTXT(ctx, recordName)
	if err != nil {
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			return false, nil
		}
		return false, err
	}
	for _, t := range txts {
		if t == record.RecordValue {
			return true, nil
		}
	}
	return false, nil
}
