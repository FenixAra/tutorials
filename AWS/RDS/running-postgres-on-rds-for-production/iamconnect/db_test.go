package rdsdb

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
)

// No AWS call is made: the token is a presigned URL built locally.
// testca.pem is any PEM certificate (pgx loads sslrootcert at parse time), e.g.
//   openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=test -keyout /dev/null -out testca.pem
func TestBeforeConnectSetsToken(t *testing.T) {
	awsCfg := aws.Config{
		Region:      "ap-south-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIDEXAMPLE", "fake-secret", ""),
	}
	host := "shorty-prod.abc123xyz.ap-south-1.rds.amazonaws.com"
	cfg, err := Config(awsCfg, host, "shorty_app", "shorty", "testca.pem")
	if err != nil {
		t.Fatal(err)
	}
	cc := cfg.ConnConfig.Copy()
	if err := cfg.BeforeConnect(context.Background(), cc); err != nil {
		t.Fatal(err)
	}
	t.Logf("token: %.90s...", cc.Password)
	u, err := url.Parse("https://" + cc.Password)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if u.Host != host+":5432" || q.Get("Action") != "connect" || q.Get("DBUser") != "shorty_app" {
		t.Fatalf("unexpected token %s", cc.Password)
	}
	if q.Get("X-Amz-Expires") != "900" || !strings.Contains(q.Get("X-Amz-Credential"), "/ap-south-1/rds-db/") {
		t.Fatalf("unexpected signing params %v", q)
	}
}
