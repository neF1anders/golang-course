package domain

type Slug struct {
	Owner string
	Repo  string
}

func (s Slug) Valid() bool {
	return s.Owner != "" && s.Repo != ""
}
