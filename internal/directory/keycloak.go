package directory

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Inspector struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Username string    `json:"username"`
}

type Keycloak struct {
	client       *http.Client
	baseURL      string
	realm        string
	clientID     string
	clientSecret string
}

func NewKeycloak(baseURL, realm, clientID, clientSecret string) *Keycloak {
	return &Keycloak{
		client: &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
		baseURL: strings.TrimRight(baseURL, "/"), realm: url.PathEscape(realm),
		clientID: clientID, clientSecret: clientSecret,
	}
}

func (d *Keycloak) ListInspectors(ctx context.Context) ([]Inspector, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if d.clientSecret == "" {
		return nil, fmt.Errorf("Keycloak directory is not configured")
	}
	form := url.Values{
		"grant_type": {"client_credentials"}, "client_id": {d.clientID}, "client_secret": {d.clientSecret},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.baseURL+"/realms/"+d.realm+"/protocol/openid-connect/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := d.decode(req, &token); err != nil {
		return nil, err
	}
	if token.AccessToken == "" {
		return nil, fmt.Errorf("Keycloak returned an empty service token")
	}

	inspectors := make([]Inspector, 0)
	const pageSize = 100
	for first := 0; ; first += pageSize {
		query := url.Values{"first": {strconv.Itoa(first)}, "max": {strconv.Itoa(pageSize)}}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet,
			d.baseURL+"/admin/realms/"+d.realm+"/roles/inspector/users?"+query.Encode(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token.AccessToken)
		var users []struct {
			ID        uuid.UUID `json:"id"`
			Username  string    `json:"username"`
			FirstName string    `json:"firstName"`
			LastName  string    `json:"lastName"`
			Enabled   bool      `json:"enabled"`
		}
		if err := d.decode(req, &users); err != nil {
			return nil, err
		}
		for _, user := range users {
			if user.Enabled && user.ID != uuid.Nil {
				inspectors = append(inspectors, Inspector{
					ID: user.ID, Username: user.Username, Name: strings.TrimSpace(user.FirstName + " " + user.LastName),
				})
			}
		}
		if len(users) < pageSize {
			return inspectors, nil
		}
	}
}

func (d *Keycloak) decode(req *http.Request, dst any) error {
	res, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("Keycloak directory returned HTTP %d", res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(dst)
}
