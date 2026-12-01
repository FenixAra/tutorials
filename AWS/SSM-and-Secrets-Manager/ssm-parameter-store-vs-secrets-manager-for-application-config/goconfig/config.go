// Package awsconfig loads shorty's settings from Parameter Store and
// Secrets Manager.
package awsconfig

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

// LoadParams reads every parameter under prefix (e.g. "/shorty/prod/") and
// returns them keyed by the last path element: /shorty/prod/CACHE_TTL -> CACHE_TTL.
// SecureString values come back decrypted.
func LoadParams(ctx context.Context, client *ssm.Client, prefix string) (map[string]string, error) {
	out := map[string]string{}
	p := ssm.NewGetParametersByPathPaginator(client, &ssm.GetParametersByPathInput{
		Path:           aws.String(prefix),
		Recursive:      aws.Bool(true),
		WithDecryption: aws.Bool(true),
	})
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("parameters under %s: %w", prefix, err)
		}
		for _, prm := range page.Parameters {
			name := aws.ToString(prm.Name)
			out[name[strings.LastIndex(name, "/")+1:]] = aws.ToString(prm.Value)
		}
	}
	return out, nil
}

// DBSecret is the JSON shape RDS uses for the secrets it manages.
type DBSecret struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// SecretCache keeps a secret for ttl so we don't call Secrets Manager (and
// pay for it) on every request, but still pick up a rotated value.
type SecretCache struct {
	client *secretsmanager.Client
	ttl    time.Duration

	mu      sync.Mutex
	value   map[string]string
	fetched map[string]time.Time
}

func NewSecretCache(client *secretsmanager.Client, ttl time.Duration) *SecretCache {
	return &SecretCache{client: client, ttl: ttl, value: map[string]string{}, fetched: map[string]time.Time{}}
}

// Get returns the secret string, from cache if it's fresh enough.
func (c *SecretCache) Get(ctx context.Context, id string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if t, ok := c.fetched[id]; ok && time.Since(t) < c.ttl {
		return c.value[id], nil
	}
	out, err := c.client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{SecretId: aws.String(id)})
	if err != nil {
		return "", fmt.Errorf("secret %s: %w", id, err)
	}
	c.value[id] = aws.ToString(out.SecretString)
	c.fetched[id] = time.Now()
	return c.value[id], nil
}

// Forget drops a cached secret, e.g. after the database rejected the password.
func (c *SecretCache) Forget(id string) {
	c.mu.Lock()
	delete(c.fetched, id)
	c.mu.Unlock()
}

// DB reads and decodes a database secret.
func (c *SecretCache) DB(ctx context.Context, id string) (DBSecret, error) {
	s, err := c.Get(ctx, id)
	if err != nil {
		return DBSecret{}, err
	}
	var d DBSecret
	if err := json.Unmarshal([]byte(s), &d); err != nil {
		return DBSecret{}, fmt.Errorf("secret %s is not the expected JSON: %w", id, err)
	}
	return d, nil
}
