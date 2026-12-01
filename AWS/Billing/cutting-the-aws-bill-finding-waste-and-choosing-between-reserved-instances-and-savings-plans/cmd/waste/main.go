// Command waste lists idle EBS volumes, unassociated Elastic IPs and old
// snapshots in one region, with a rough monthly cost for each. Read only.
//
//	AWS_REGION=ap-south-1 go run ./cmd/waste -snapshot-age 720h
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"text/tabwriter"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"

	"github.com/fenixara/aws-waste/internal/waste"
)

func main() {
	age := flag.Duration("snapshot-age", 30*24*time.Hour, "report snapshots older than this")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatal(err)
	}
	found, err := waste.Find(ctx, ec2.NewFromConfig(cfg), time.Now().Add(-*age))
	if err != nil {
		log.Fatal(err)
	}
	sort.Slice(found, func(i, j int) bool { return found[i].Monthly > found[j].Monthly })

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "KIND\tID\tUSD/MONTH\tDETAIL")
	var total float64
	for _, f := range found {
		fmt.Fprintf(tw, "%s\t%s\t%.2f\t%s\n", f.Kind, f.ID, f.Monthly, f.Detail)
		total += f.Monthly
	}
	tw.Flush()
	fmt.Printf("\n%d findings in %s, about $%.2f a month\n", len(found), cfg.Region, total)
}
