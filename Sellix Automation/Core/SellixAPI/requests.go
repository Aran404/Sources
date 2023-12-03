package sellix

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func (in *Instance) GetProduct(id string) (*ProductObj, error) {
	url := Endpoint + "/products/" + id

	resp, err := in.Request("GET", url, nil)

	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("could not get product, Status Code: %v", resp.StatusCode)
	}

	var Response *ProductObj

	if err := json.NewDecoder(resp.Body).Decode(&Response); err != nil {
		return nil, err
	}

	return Response, nil
}

func (in *Instance) EditProduct(serials []any, id string) (int, error) {
	product, err := in.GetProduct(id)

	if err != nil {
		return -1, err
	}

	stock := len(product.Serials)
	product.Serials = serials
	newStock := len(product.Serials)

	encoded, err := in.SterlizeNewStock(product)

	if err != nil {
		return -1, err
	}

	resp, err := in.Request("PUT", Endpoint+"/products/"+id, bytes.NewBuffer(encoded))

	if err != nil {
		return -1, err
	}

	if resp.StatusCode != 200 {
		return -1, fmt.Errorf("could not edit product, Status Code: %v", resp.StatusCode)
	}

	return (stock - newStock), nil
}
