// Code generated for API Clients. DO NOT EDIT.

package agents

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"text/template"

	"github.com/ngrok/ngrok-api-go/v9"
	"github.com/ngrok/ngrok-api-go/v9/internal/api"
)

// Agents are the durable records of registered ngrok agents. A record keeps
//  its ID while the agent is offline, so it survives reconnects and restarts.

type Client struct {
	apiClient *api.Client
}

func NewClient(cfg *ngrok.ClientConfig) *Client {
	return &Client{apiClient: api.NewClient(cfg)}
}

// Create a new Agent record with a new ID.
//
// https://ngrok.com/docs/api-reference/agents/create
func (c *Client) Create(ctx context.Context, arg *ngrok.AgentCreate) (*ngrok.Agent, error) {
	if arg == nil {
		arg = new(ngrok.AgentCreate)
	}
	var res ngrok.Agent
	var path bytes.Buffer
	if err := template.Must(template.New("create_path").Parse("/agents")).Execute(&path, arg); err != nil {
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

// Restore an Agent record by ID. A restore makes a soft-deleted record live again.
// It never creates a record, and it never changes the owner. Errors, by
// error_code: an ID outside the caller's account returns 404
// ERR_NGROK_AGENT_NOT_FOUND, a retired record 410 ERR_NGROK_AGENT_RETIRED (no
// record is retired yet), and a caller who may not restore it 403
// ERR_NGROK_AGENT_OWNER_MISMATCH. The account is checked first, so a retired ID in
// another account is 404.
//
// https://ngrok.com/docs/api-reference/agents/restore
func (c *Client) Restore(ctx context.Context, arg *ngrok.AgentRestore) (*ngrok.Agent, error) {
	if arg == nil {
		arg = new(ngrok.AgentRestore)
	}
	var res ngrok.Agent
	var path bytes.Buffer
	if err := template.Must(template.New("restore_path").Parse("/agents/{{ .ID }}/restore")).Execute(&path, arg); err != nil {
		return nil, fmt.Errorf("error building path for restore: %w", err)
	}
	arg.ID = ""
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

// Get an Agent by ID. A soft-deleted record returns with deleted_at set. An ID
// outside the caller's account returns 404 ERR_NGROK_AGENT_NOT_FOUND, and a
// retired record 410 ERR_NGROK_AGENT_RETIRED (no record is retired yet). The
// account is checked first, so a retired ID in another account is 404.
//
// https://ngrok.com/docs/api-reference/agents/get
func (c *Client) Get(ctx context.Context, id string) (*ngrok.Agent, error) {
	arg := &ngrok.Item{ID: id}

	var res ngrok.Agent
	var path bytes.Buffer
	if err := template.Must(template.New("get_path").Parse("/agents/{{ .ID }}")).Execute(&path, arg); err != nil {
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

// Update the name or metadata of an Agent by ID; a field left out keeps its value.
// Only the owner or an account admin may update it; others get 403.
//
// https://ngrok.com/docs/api-reference/agents/update
func (c *Client) Update(ctx context.Context, arg *ngrok.AgentUpdate) (*ngrok.Agent, error) {
	if arg == nil {
		arg = new(ngrok.AgentUpdate)
	}
	var res ngrok.Agent
	var path bytes.Buffer
	if err := template.Must(template.New("update_path").Parse("/agents/{{ .ID }}")).Execute(&path, arg); err != nil {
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

// Delete an Agent by ID. The record is soft-deleted. With keep_session=true the
// agent's live session stays up as a durable: false Agent; otherwise it is
// dropped. An ID outside the caller's account returns 404
// ERR_NGROK_AGENT_NOT_FOUND, a retired record 410 ERR_NGROK_AGENT_RETIRED (no
// record is retired yet), and a caller who may not delete it 403
// ERR_NGROK_AGENT_OWNER_MISMATCH.
//
// https://ngrok.com/docs/api-reference/agents/delete
func (c *Client) Delete(ctx context.Context, id string) error {
	arg := &ngrok.AgentDelete{ID: id}

	var path bytes.Buffer
	if err := template.Must(template.New("delete_path").Parse("/agents/{{ .ID }}")).Execute(&path, arg); err != nil {
		return fmt.Errorf("error building path for delete: %w", err)
	}
	arg.ID = ""
	var (
		apiURL  = &url.URL{Path: path.String()}
		bodyArg interface{}
	)
	apiURL.Path = path.String()
	queryVals := make(url.Values)
	if arg.KeepSession != nil {
		queryVals.Set("keep_session", *arg.KeepSession)
	}
	apiURL.RawQuery = queryVals.Encode()

	if err := c.apiClient.Do(ctx, "DELETE", apiURL, bodyArg, nil); err != nil {
		return err
	}
	return nil
}

// List the Agents of the account. A soft-deleted Agent is listed only while it is
// online; retired Agents are not listed. Where live sessions are listed, online
// Agents come first: connected Agents and a durable: false Agent for each live
// session that is not linked to a record, the most recent started_at first; then
// disconnected Agents, the most recent last_seen first (created_at for one that
// never connected); otherwise the list is the records only, newest first. Take
// before_id from next_page_uri only. A filter keeps the order. While live sessions
// cannot be read, an unfiltered first page lists the records only, and a filtered
// list returns 503. A later page of a list that showed live sessions also returns
// 503; retry the request.
//
// https://ngrok.com/docs/api-reference/agents/list
func (c *Client) List(paging *ngrok.Paging) ngrok.Iter[*ngrok.Agent] {
	if paging == nil {
		paging = new(ngrok.Paging)
	}
	var path bytes.Buffer
	if err := template.Must(template.New("list_path").Parse("/agents")).Execute(&path, paging); err != nil {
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
	items  []ngrok.Agent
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
	var resp ngrok.AgentList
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
	if len(resp.Agents) == 0 {
		return false
	}

	it.n = -1
	it.items = resp.Agents
	return it.Next(ctx)
}

// Item() returns the Agent currently
// pointed to by the iterator.
func (it *iterList) Item() *ngrok.Agent {
	return &it.items[it.n]
}

// If Next() returned false because an error was encountered while fetching the
// next value Err() will return that error. A caller should always check Err()
// after Next() returns false.
func (it *iterList) Err() error {
	return it.err
}
