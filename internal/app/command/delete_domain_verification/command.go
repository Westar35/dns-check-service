package command

type Command struct {
	AccountID string
	Domain    string
}

type Result struct {
	Domain string
	Status string
}
