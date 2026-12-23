// Code generated for API Clients. DO NOT EDIT.

package personal_access_tokens

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"text/template"

	"github.com/ngrok/ngrok-api-go/v9"
	"github.com/ngrok/ngrok-api-go/v9/internal/api"
)

// Access tokens are scoped bearer credentials for the ngrok agent, the ngrok
//  API, and the ngrok MCP server. A token acts as its owner, a user or a
//  service user, and can use only its scopes, and only while the owner's
//  current role still grants them. The token value is returned only when it
//  is created; store it securely.

type Client struct {
	apiClient *api.Client
}

func NewClient(cfg *ngrok.ClientConfig) *Client {
	return &Client{apiClient: api.NewClient(cfg)}
}

// Create a new access token. The token value is returned only in this response and
// can't be retrieved later. If you lose it, create a new token.
//
// https://ngrok.com/docs/api-reference/personalaccesstokens/create
func (c *Client) Create(ctx context.Context, arg *ngrok.PersonalAccessTokenCreate) (*ngrok.PersonalAccessToken, error) {
	if arg == nil {
		arg = new(ngrok.PersonalAccessTokenCreate)
	}
	var res ngrok.PersonalAccessToken
	var path bytes.Buffer
	if err := template.Must(template.New("create_path").Parse("/access_tokens")).Execute(&path, arg); err != nil {
		return nil, fmt.Errorf("error building path for create: %w", err)
	}
	var (
		apiURL  = &url.URL{Path: path.String()}
		bodyArg interface{}
	)
	apiURL.Path = path.String()
	bodyArg = arg

	if err := c.apiClient.Do(ctx, "POST", apiURL, bodyArg, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// Delete an access token by ID. The token stops working within about two minutes
// and disappears from Get/List, but is not permanently removed -- it may be
// restored by an ngrok operator as part of a support request. Agents that
// connected with the token disconnect when it stops working, and they cannot
// reconnect with it.
//
// https://ngrok.com/docs/api-reference/personalaccesstokens/delete
func (c *Client) Delete(ctx context.Context, id string) error {
	arg := &ngrok.Item{ID: id}

	var path bytes.Buffer
	if err := template.Must(template.New("delete_path").Parse("/access_tokens/{{ .ID }}")).Execute(&path, arg); err != nil {
		return fmt.Errorf("error building path for delete: %w", err)
	}
	arg.ID = ""
	var (
		apiURL  = &url.URL{Path: path.String()}
		bodyArg interface{}
	)
	apiURL.Path = path.String()

	if err := c.apiClient.Do(ctx, "DELETE", apiURL, bodyArg, nil); err != nil {
		return err
	}
	return nil
}

// Revoke an access token by ID. The token stops working within about two minutes.
// Unlike Delete, a revoked token remains visible in Get/List responses. Agents
// that connected with the token disconnect when it stops working, and they cannot
// reconnect with it.
//
// https://ngrok.com/docs/api-reference/personalaccesstokens/revoke
func (c *Client) Revoke(ctx context.Context, id string) error {
	arg := &ngrok.Item{ID: id}

	var path bytes.Buffer
	if err := template.Must(template.New("revoke_path").Parse("/access_tokens/{{ .ID }}/revoke")).Execute(&path, arg); err != nil {
		return fmt.Errorf("error building path for revoke: %w", err)
	}
	arg.ID = ""
	var (
		apiURL  = &url.URL{Path: path.String()}
		bodyArg interface{}
	)
	apiURL.Path = path.String()
	bodyArg = arg

	if err := c.apiClient.Do(ctx, "POST", apiURL, bodyArg, nil); err != nil {
		return err
	}
	return nil
}

// Get an access token by ID.
//
// https://ngrok.com/docs/api-reference/personalaccesstokens/get
func (c *Client) Get(ctx context.Context, id string) (*ngrok.PersonalAccessToken, error) {
	arg := &ngrok.Item{ID: id}

	var res ngrok.PersonalAccessToken
	var path bytes.Buffer
	if err := template.Must(template.New("get_path").Parse("/access_tokens/{{ .ID }}")).Execute(&path, arg); err != nil {
		return nil, fmt.Errorf("error building path for get: %w", err)
	}
	arg.ID = ""
	var (
		apiURL  = &url.URL{Path: path.String()}
		bodyArg interface{}
	)
	apiURL.Path = path.String()

	if err := c.apiClient.Do(ctx, "GET", apiURL, bodyArg, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// List all access tokens for this account
//
// https://ngrok.com/docs/api-reference/personalaccesstokens/list
func (c *Client) List(paging *ngrok.FilteredPaging) ngrok.Iter[*ngrok.PersonalAccessToken] {
	if paging == nil {
		paging = new(ngrok.FilteredPaging)
	}
	var path bytes.Buffer
	if err := template.Must(template.New("list_path").Parse("/access_tokens")).Execute(&path, paging); err != nil {
		return &iterList{err: fmt.Errorf("error building path for list: %w", err)}
	}
	var apiURL = &url.URL{Path: path.String()}
	queryVals := make(url.Values)
	if paging.BeforeID != nil {
		queryVals.Set("before_id", *paging.BeforeID)
	}
	if paging.Limit != nil {
		queryVals.Set("limit", *paging.Limit)
	}
	if paging.Filter != nil {
		queryVals.Set("filter", *paging.Filter)
	}
	apiURL.RawQuery = queryVals.Encode()
	return &iterList{
		client:   c,
		n:        -1,
		nextPage: apiURL,
	}
}

// iter allows the caller to iterate through a list of values while
// automatically fetching new pages worth of values from the API.
type iterList struct {
	client *Client
	n      int
	items  []ngrok.PersonalAccessToken
	err    error

	nextPage *url.URL
}

// Next returns true if there is another value available in the iterator. If it
// returs true it also advances the iterator to that next available item.
func (it *iterList) Next(ctx context.Context) bool {
	// no more if there is an error
	if it.err != nil {
		return false
	}

	// advance the iterator
	it.n += 1

	// is there an available item?
	if it.n < len(it.items) {
		return true
	}

	// no more items, do we have a next page?
	if it.nextPage == nil {
		return false
	}

	// fetch the next page
	var resp ngrok.PersonalAccessTokenList
	err := it.client.apiClient.Do(ctx, "GET", it.nextPage, nil, &resp)
	if err != nil {
		it.err = err
		return false
	}

	// parse the next page URI as soon as we get it and store it
	// so we can use it on the next fetch
	if resp.NextPageURI != nil {
		it.nextPage, it.err = url.Parse(*resp.NextPageURI)
		if it.err != nil {
			return false
		}
	} else {
		it.nextPage = nil
	}

	// page with zero items means there are no more
	if len(resp.Tokens) == 0 {
		return false
	}

	it.n = -1
	it.items = resp.Tokens
	return it.Next(ctx)
}

// Item() returns the PersonalAccessToken currently
// pointed to by the iterator.
func (it *iterList) Item() *ngrok.PersonalAccessToken {
	return &it.items[it.n]
}

// If Next() returned false because an error was encountered while fetching the
// next value Err() will return that error. A caller should always check Err()
// after Next() returns false.
func (it *iterList) Err() error {
	return it.err
}

// Update the description, scopes, or acl of an access token by ID.
//
// https://ngrok.com/docs/api-reference/personalaccesstokens/update
func (c *Client) Update(ctx context.Context, arg *ngrok.PersonalAccessTokenUpdate) (*ngrok.PersonalAccessToken, error) {
	if arg == nil {
		arg = new(ngrok.PersonalAccessTokenUpdate)
	}
	var res ngrok.PersonalAccessToken
	var path bytes.Buffer
	if err := template.Must(template.New("update_path").Parse("/access_tokens/{{ .ID }}")).Execute(&path, arg); err != nil {
		return nil, fmt.Errorf("error building path for update: %w", err)
	}
	arg.ID = ""
	var (
		apiURL  = &url.URL{Path: path.String()}
		bodyArg interface{}
	)
	apiURL.Path = path.String()
	bodyArg = arg

	if err := c.apiClient.Do(ctx, "PATCH", apiURL, bodyArg, &res); err != nil {
		return nil, err
	}
	return &res, nil
}
