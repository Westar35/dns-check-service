package query

type Query struct {
	AccountID string
	Domain    string
}

type Result struct {
	Domain           string
	RecordType       string
	RecordName       string
	RecordValue      string
	VerificationHash string
}
