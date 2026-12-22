package usecase

type DNSServerAdapter interface {
	ListAdapter
	ModifyAdapter
}
type Usecase struct {
	dns DNSServerAdapter
}

func New(dns DNSServerAdapter) *Usecase {
	return &Usecase{dns: dns}
}
