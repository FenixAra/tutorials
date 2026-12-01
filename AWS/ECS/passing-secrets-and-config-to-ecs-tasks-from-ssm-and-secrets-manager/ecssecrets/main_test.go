package main

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func load(t *testing.T) []Container {
	t.Helper()
	b, err := os.ReadFile("testdata/taskdef.json")
	if err != nil {
		t.Fatal(err)
	}
	cs, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

func TestWarnings(t *testing.T) {
	got := Warnings(load(t))
	want := []string{
		"shorty: REDIS_URL is a URL with a password in it",
		"shorty: SLACK_TOKEN looks like a secret",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestSecretARN(t *testing.T) {
	cases := map[string]string{
		"arn:aws:secretsmanager:ap-south-1:111122223333:secret:shorty/prod/db-AbCdEf":               "arn:aws:secretsmanager:ap-south-1:111122223333:secret:shorty/prod/db-AbCdEf",
		"arn:aws:secretsmanager:ap-south-1:111122223333:secret:shorty/prod/db-AbCdEf:password::":    "arn:aws:secretsmanager:ap-south-1:111122223333:secret:shorty/prod/db-AbCdEf",
		"arn:aws:secretsmanager:ap-south-1:111122223333:secret:shorty/prod/db-AbCdEf::AWSPREVIOUS:": "arn:aws:secretsmanager:ap-south-1:111122223333:secret:shorty/prod/db-AbCdEf",
	}
	for in, want := range cases {
		if got := SecretARN(in); got != want {
			t.Errorf("SecretARN(%q) = %q", in, got)
		}
	}
}

func TestPolicy(t *testing.T) {
	got, _ := json.Marshal(Policy(load(t), "ap-south-1", "111122223333"))
	want := `[{"Effect":"Allow","Action":["ssm:GetParameters"],"Resource":["arn:aws:ssm:ap-south-1:111122223333:parameter/shorty/prod/BASE_URL","arn:aws:ssm:ap-south-1:111122223333:parameter/shorty/prod/DATABASE_URL"]},` +
		`{"Effect":"Allow","Action":["secretsmanager:GetSecretValue"],"Resource":["arn:aws:secretsmanager:ap-south-1:111122223333:secret:shorty/prod/db-AbCdEf"]},` +
		`{"Effect":"Allow","Action":["s3:GetObject"],"Resource":["arn:aws:s3:::shorty-config-111122223333/prod/shorty.env"]},` +
		`{"Effect":"Allow","Action":["s3:GetBucketLocation"],"Resource":["arn:aws:s3:::shorty-config-111122223333"]}]`
	if string(got) != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestParseContainerArray(t *testing.T) {
	cs, err := Parse([]byte(`[{"name":"a","environment":[{"name":"DB_PASSWORD","value":"x"}]}]`))
	if err != nil || len(Warnings(cs)) != 1 {
		t.Fatalf("cs=%v err=%v", cs, err)
	}
}
