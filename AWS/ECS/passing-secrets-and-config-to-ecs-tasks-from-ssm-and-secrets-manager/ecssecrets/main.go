// Command ecssecrets reads an ECS task definition (the JSON from
// "aws ecs describe-task-definition" or a container_definitions file) and
//
//  1. warns about values in "environment" that look like secrets, and
//  2. prints the IAM statements the execution role needs for "secrets".
//
// Usage: ecssecrets -region ap-south-1 -account 111122223333 taskdef.json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
)

type KV struct {
	Name      string `json:"name"`
	Value     string `json:"value,omitempty"`
	ValueFrom string `json:"valueFrom,omitempty"`
}

type EnvFile struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type Container struct {
	Name             string    `json:"name"`
	Environment      []KV      `json:"environment"`
	Secrets          []KV      `json:"secrets"`
	EnvironmentFiles []EnvFile `json:"environmentFiles"`
}

// Parse accepts the describe-task-definition output, a bare task
// definition, or just the container definitions array.
func Parse(b []byte) ([]Container, error) {
	var wrapped struct {
		TaskDefinition struct {
			ContainerDefinitions []Container `json:"containerDefinitions"`
		} `json:"taskDefinition"`
		ContainerDefinitions []Container `json:"containerDefinitions"`
	}
	if err := json.Unmarshal(b, &wrapped); err == nil {
		if c := wrapped.TaskDefinition.ContainerDefinitions; len(c) > 0 {
			return c, nil
		}
		if c := wrapped.ContainerDefinitions; len(c) > 0 {
			return c, nil
		}
	}
	var list []Container
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("not a task definition or container definitions: %w", err)
	}
	return list, nil
}

var (
	secretName = regexp.MustCompile(`(?i)(password|passwd|secret|token|api_?key|private_?key|credential)`)
	urlWithPwd = regexp.MustCompile(`^[a-z][a-z0-9+.-]*://[^/:@\s]+:[^/@\s]+@`)
)

// Warnings lists plaintext environment entries that look like secrets.
func Warnings(cs []Container) []string {
	var out []string
	for _, c := range cs {
		for _, e := range c.Environment {
			switch {
			case urlWithPwd.MatchString(e.Value):
				out = append(out, fmt.Sprintf("%s: %s is a URL with a password in it", c.Name, e.Name))
			case secretName.MatchString(e.Name) && e.Value != "":
				out = append(out, fmt.Sprintf("%s: %s looks like a secret", c.Name, e.Name))
			}
		}
	}
	return out
}

// Statement is one IAM policy statement.
type Statement struct {
	Effect   string   `json:"Effect"`
	Action   []string `json:"Action"`
	Resource []string `json:"Resource"`
}

// SecretARN strips the ECS-only suffix from a Secrets Manager valueFrom:
// arn:aws:secretsmanager:REGION:ACCOUNT:secret:NAME-AbCdEf:json-key:version-stage:version-id
// IAM wants the secret ARN alone (the first 7 fields).
func SecretARN(valueFrom string) string {
	parts := strings.Split(valueFrom, ":")
	if len(parts) > 7 {
		parts = parts[:7]
	}
	return strings.Join(parts, ":")
}

// ParameterARN turns an SSM parameter name into an ARN. ECS accepts a bare
// name for a parameter in the same region, IAM always needs the ARN.
func ParameterARN(valueFrom, region, account string) string {
	if strings.HasPrefix(valueFrom, "arn:") {
		return valueFrom
	}
	if !strings.HasPrefix(valueFrom, "/") {
		valueFrom = "/" + valueFrom
	}
	return fmt.Sprintf("arn:aws:ssm:%s:%s:parameter%s", region, account, valueFrom)
}

// Policy builds the execution role statements for every "secrets" entry
// and every S3 environment file.
func Policy(cs []Container, region, account string) []Statement {
	var ssm, sm, s3obj, s3bucket []string
	for _, c := range cs {
		for _, s := range c.Secrets {
			if strings.HasPrefix(s.ValueFrom, "arn:aws:secretsmanager:") {
				sm = append(sm, SecretARN(s.ValueFrom))
			} else {
				ssm = append(ssm, ParameterARN(s.ValueFrom, region, account))
			}
		}
		for _, f := range c.EnvironmentFiles {
			if f.Type == "s3" {
				s3obj = append(s3obj, f.Value)
				// arn:aws:s3:::bucket/key -> arn:aws:s3:::bucket
				bucket, _, _ := strings.Cut(f.Value, "/")
				s3bucket = append(s3bucket, bucket)
			}
		}
	}
	var out []Statement
	add := func(actions []string, res []string) {
		if len(res) == 0 {
			return
		}
		slices.Sort(res)
		out = append(out, Statement{Effect: "Allow", Action: actions, Resource: slices.Compact(res)})
	}
	add([]string{"ssm:GetParameters"}, ssm)
	add([]string{"secretsmanager:GetSecretValue"}, sm)
	add([]string{"s3:GetObject"}, s3obj)
	add([]string{"s3:GetBucketLocation"}, s3bucket)
	return out
}

func main() {
	region := flag.String("region", "ap-south-1", "region for bare SSM parameter names")
	account := flag.String("account", "111122223333", "account for bare SSM parameter names")
	flag.Parse()
	var r io.Reader = os.Stdin
	if flag.NArg() > 0 {
		f, err := os.Open(flag.Arg(0))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		defer f.Close()
		r = f
	}
	b, err := io.ReadAll(r)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	cs, err := Parse(b)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	warns := Warnings(cs)
	for _, w := range warns {
		fmt.Fprintln(os.Stderr, "WARN", w)
	}
	pol := struct {
		Version   string
		Statement []Statement
	}{"2012-10-17", Policy(cs, *region, *account)}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(pol)
	if len(warns) > 0 {
		os.Exit(1)
	}
}
