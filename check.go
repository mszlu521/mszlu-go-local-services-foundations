package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

func check(target string) error {
	parsed, err := url.Parse(target)
	if err != nil || parsed.Scheme != "http" || parsed.Host == "" || parsed.User != nil {
		return errors.New("check target must be an HTTP URL without credentials")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	transport := &http.Transport{Proxy: nil}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 1025))
	if err != nil {
		return err
	}
	if len(data) > 1024 {
		return errors.New("health body exceeds 1024 bytes")
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("health status=%d", response.StatusCode)
	}
	var result struct{ Name, Status string }
	if err := json.Unmarshal(data, &result); err != nil || result.Status != "ready" || result.Name == "" {
		return errors.New("unexpected health JSON")
	}
	fmt.Printf("CHECK status=200 name=%s\n", result.Name)
	return nil
}
