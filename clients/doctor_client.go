package clients

import (
	"fmt"
	"log"

	"github.com/go-resty/resty/v2"
)

type ExternalDoctor struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Specialty string `json:"specialty"`
}

func GetExternalDoctorByID(id string) (*ExternalDoctor, error) {
	client := resty.New()

	client.OnBeforeRequest(func(c *resty.Client, req *resty.Request) error {
		log.Printf("[Resty] Request: %s %s", req.Method, req.URL)
		return nil
	})

	client.OnAfterResponse(func(c *resty.Client, resp *resty.Response) error {
		log.Printf("[Resty] Response: %d", resp.StatusCode())
		return nil
	})

	var doctor ExternalDoctor

	_, err := client.R().
		SetHeader("Accept", "application/json").
		SetResult(&doctor).
		Get(fmt.Sprintf("http://localhost:8081/external-doctor/%s", id))

	if err != nil {
		return nil, err
	}

	return &doctor, nil
}
