package shop

import (
	"io"
	"net/http"
	"os"
)

// SlipDesk fetches printed slips.
type SlipDesk struct{ client *http.Client }

// Save writes one slip to a file.
func (d SlipDesk) Save(request *http.Request, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	// @sin UncheckedReply
	slip, err := d.client.Do(request)
	if err != nil {
		return err
	}
	_, err = io.Copy(file, slip.Body)

	return err
}

// Reply hands the whole reply to its caller, status and all.
func (d SlipDesk) Reply(request *http.Request) (*http.Response, error) {
	// @righteous UncheckedReply
	slip, err := d.client.Do(request)
	if err != nil {
		return nil, err
	}

	return slip, nil
}
