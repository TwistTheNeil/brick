package utils

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

// HTTPGet some json
func HTTPGet(url string, response interface{}) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}

	bodyBytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	err = json.Unmarshal(bodyBytes, &response)
	if err != nil {
		return err
	}

	return nil
}
