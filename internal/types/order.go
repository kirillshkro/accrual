package types

type OrderRequest struct {
	Order string `json:"order"`
	Goods []Good `json:"goods"`
}
