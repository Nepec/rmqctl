// Package apitest provides a RabbitMQ client for offline command tests.
package apitest

import "github.com/nepec/rmqctl/internal/api"

// Client calls the functions supplied by a test. Unexpected calls to
// unconfigured operations fail immediately instead of contacting a broker.
type Client struct {
	Vhosts   func() ([]api.Vhost, error)
	Queues   func(string) ([]api.Queue, error)
	Policies func(string) (api.Policies, error)
	Get      func(string, string) (*api.Policy, error)
	Bind     func(string, api.Binding) error
	Put      func(string, string, api.Policy) error
	Declare  func(string, string, api.QueueDeclareOpts) error
}

func (Client) Host() string { return "test-broker" }

func (Client) Port() int { return 0 }

func (c Client) GetPolicy(vhost, name string) (*api.Policy, error) {
	return c.Get(vhost, name)
}

func (c Client) DeclareBinding(vhost string, binding api.Binding) error {
	return c.Bind(vhost, binding)
}

func (c Client) ListVhosts() ([]api.Vhost, error) {
	return c.Vhosts()
}

func (c Client) ListQueuesIn(vhost string) ([]api.Queue, error) {
	return c.Queues(vhost)
}

func (c Client) ListPoliciesIn(vhost string) (api.Policies, error) {
	return c.Policies(vhost)
}

func (c Client) PutPolicy(vhost, name string, p api.Policy) error {
	return c.Put(vhost, name, p)
}

func (c Client) DeclareQueue(vhost, name string, opts api.QueueDeclareOpts) error {
	return c.Declare(vhost, name, opts)
}
