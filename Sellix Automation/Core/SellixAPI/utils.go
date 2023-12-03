package sellix

import "encoding/json"

func (in *Instance) SterlizeNewStock(obj *ProductObj) ([]byte, error) {
	payload := DumpStockPayload{
		Title:       obj.Title,
		Price:       float64(obj.Price),
		Description: obj.Description,
		Currency:    obj.Currency,
		Gateways:    obj.Gateways,
		Type:        obj.Type,
		Serials:     obj.Serials,
	}

	encoded, err := json.Marshal(payload)

	if err != nil {
		return []byte{}, err
	}

	return encoded, nil
}
