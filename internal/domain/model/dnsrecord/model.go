package domain_model_dnsrecord

import (
	domain "github.com/Westar35/dns-check-service/internal/domain/model/normalizeddomainname"
	recordname "github.com/Westar35/dns-check-service/internal/domain/model/recordname"
	recordvalue "github.com/Westar35/dns-check-service/internal/domain/model/recordvalue"
	verificationHash "github.com/Westar35/dns-check-service/internal/domain/model/verificationhash"
)

const (
	recordTypeTXT = "TXT"
)

type DNSRecord struct {
	recordType  string
	recordName  recordname.RecordName
	recordValue recordvalue.RecordValue
}

func BuildDNSRecordFor(
	domain domain.NormalizedDomainName,
	verificationhash verificationHash.VerificationHash,
) (DNSRecord, error) {
	recordName, err := recordname.NewRecordNameFor(domain)
	if err != nil {
		return DNSRecord{}, err
	}
	recordValue, err := recordvalue.NewRecordValueFor(verificationhash)
	if err != nil {
		return DNSRecord{}, err
	}

	return newDNSRecord(recordName, recordValue), nil
}

func newDNSRecord(name recordname.RecordName, value recordvalue.RecordValue) DNSRecord {
	r := DNSRecord{
		recordType:  recordTypeTXT,
		recordName:  name,
		recordValue: value,
	}
	return r
}

func (r DNSRecord) RecordType() string                   { return r.recordType }
func (r DNSRecord) RecordName() recordname.RecordName    { return r.recordName }
func (r DNSRecord) RecordValue() recordvalue.RecordValue { return r.recordValue }
