package usecase

type Usecase struct {
	dns ListAdapter
}

func New(dns ListAdapter) *Usecase {
	return &Usecase{dns: dns}
}
