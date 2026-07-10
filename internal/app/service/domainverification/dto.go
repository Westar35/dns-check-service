package domainverification

type VerificationRecord struct {
	Domain           string
	RecordType       string
	RecordName       string
	RecordValue      string
	VerificationHash string
}
