package dto

type ListResponse struct {
	Addresses []string
}

type AddRequest struct {
	Ip string
}

type DeleteRequest struct {
	Ip string
}
