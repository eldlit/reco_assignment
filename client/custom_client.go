package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"
)

const (
	maxRetries = 2
)

type Client struct {
	httpClient *http.Client
	authToken  string
}

func New() *Client {
	return &Client{
		httpClient: &http.Client{},
	}
}

func (c *Client) SetAuthToken(authToken string) {
	c.authToken = authToken
}

func (c *Client) buildHttpRequest(method, url string, headers map[string]string) (*http.Request, error) {
	req, err := http.NewRequest(method, url, nil)

	if err != nil {
		return nil, fmt.Errorf("unable to build a request %w", err)
	}

	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	if c.authToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.authToken)
	}

	return req, nil
}

func (c *Client) Get(url string, headers map[string]string) []byte {
	req, err := c.buildHttpRequest(http.MethodGet, url, headers)

	if err != nil {
		log.Printf("Error building a request %v", err)
		return nil
	}

	for retry := 0; retry < maxRetries; retry++ {
		resp, err := c.httpClient.Do(req)
		if err != nil {
			log.Printf("Error making a request %v", err)
			return nil
		}

		if resp == nil {
			return nil
		}

		//This is going to be 429
		if resp.StatusCode == http.StatusTooManyRequests {
			retryAfter := retryAfterDuration(resp.Header.Get("Retry-After"))
			log.Printf("Rate limited 429, going to retry after %v", retryAfter)
			resp.Body.Close()

			time.Sleep(retryAfter)
			var buildErr error

			req, buildErr = c.buildHttpRequest(http.MethodGet, url, headers)
			if buildErr != nil {
				log.Printf("Error building retry request %v", buildErr)
				return nil
			}
			continue
		}

		// other status codes not success
		if resp.StatusCode < 200 || resp.StatusCode > 300 {
			switch {
			case resp.StatusCode == http.StatusUnauthorized:
				log.Printf("Request is unauthorized ")
			case resp.StatusCode == http.StatusForbidden:
				log.Printf("Request is 403 forbidden")
			case resp.StatusCode == http.StatusInternalServerError:
				log.Printf("Internal server error occured")
			default:
				log.Printf("Somenting went wrong with request %v", resp.StatusCode)
			}
			resp.Body.Close()
			return nil
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			log.Printf("Error reading response body ")
			return nil
		}
		trimmed := bytes.TrimSpace(body)

		decoded := json.NewDecoder(bytes.NewReader(trimmed))

		var payload any
		if err := decoded.Decode(&payload); err != nil {
			log.Printf("Response is not a valid Json or cannot decode, process")
			return nil
		}
		if err := decoded.Decode(new(any)); err != io.EOF {
			log.Printf("Response is not a valid json, something is wrong")
			return nil
		}
		return trimmed
	}
	return nil
}

// I assume they will have header, if not, retry after 1 sec
func retryAfterDuration(header string) time.Duration {
	if header == "" {
		return time.Second
	}

	secs, err := strconv.Atoi(header)

	// TODO what if it's not seconds, but date

	if err != nil {
		log.Printf("Retry after header is most likely not an integer")
		return time.Second
	}

	return time.Duration(secs)
}
