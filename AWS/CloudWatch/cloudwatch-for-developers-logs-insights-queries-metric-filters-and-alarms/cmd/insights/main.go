// Command insights runs a CloudWatch Logs Insights query and prints the rows.
//
//	go run ./cmd/insights -group /ecs/shorty -since 1h \
//	  -query 'filter msg = "request" | stats count(*) by status'
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs/types"
)

func main() {
	group := flag.String("group", "/ecs/shorty", "log group name")
	query := flag.String("query", `filter level = "ERROR" | sort @timestamp desc | limit 20`, "Logs Insights query")
	since := flag.Duration("since", time.Hour, "how far back to search")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatal(err)
	}
	cw := cloudwatchlogs.NewFromConfig(cfg)

	end := time.Now()
	start, err := cw.StartQuery(ctx, &cloudwatchlogs.StartQueryInput{
		LogGroupNames: []string{*group},
		QueryString:   aws.String(*query),
		StartTime:     aws.Int64(end.Add(-*since).Unix()),
		EndTime:       aws.Int64(end.Unix()),
	})
	if err != nil {
		log.Fatal(err)
	}

	for {
		time.Sleep(time.Second)
		res, err := cw.GetQueryResults(ctx, &cloudwatchlogs.GetQueryResultsInput{QueryId: start.QueryId})
		if err != nil {
			log.Fatal(err)
		}
		switch res.Status {
		case types.QueryStatusScheduled, types.QueryStatusRunning:
			continue
		case types.QueryStatusComplete:
			printRows(res.Results)
			if res.Statistics != nil {
				fmt.Fprintf(os.Stderr, "scanned %.1f MB, %d records matched\n",
					res.Statistics.BytesScanned/1e6, int64(res.Statistics.RecordsMatched))
			}
			return
		default:
			log.Fatalf("query ended with status %s", res.Status)
		}
	}
}

func printRows(rows [][]types.ResultField) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	defer tw.Flush()
	for i, row := range rows {
		var names, values []string
		for _, f := range row {
			if aws.ToString(f.Field) == "@ptr" {
				continue // internal pointer to the log event
			}
			names = append(names, aws.ToString(f.Field))
			values = append(values, aws.ToString(f.Value))
		}
		if i == 0 {
			fmt.Fprintln(tw, strings.Join(names, "\t"))
		}
		fmt.Fprintln(tw, strings.Join(values, "\t"))
	}
}
