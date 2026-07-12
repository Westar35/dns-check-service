package domain_verification

type VerificationRecord struct {
	Domain           string
	RecordType       string
	RecordName       string
	RecordValue      string
	VerificationHash string
}
