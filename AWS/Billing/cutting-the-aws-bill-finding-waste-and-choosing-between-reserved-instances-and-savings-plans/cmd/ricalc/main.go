// Command ricalc compares a year of one instance under on-demand, Reserved
// Instances and Savings Plans. Rates are ap-south-1 Linux shared tenancy from
// the AWS Price List API (EC2 offer 2026-11-18, Compute Savings Plan offer
// 2026-11-18).
package main

import (
	"fmt"
	"os"
	"text/tabwriter"
)

const hoursPerYear = 8760

type option struct {
	name    string
	upfront float64
	hourly  float64
}

func main() {
	onDemand := 0.0224 // t3.small
	options := []option{
		{"On-demand", 0, onDemand},
		{"Standard RI, 1yr, no upfront", 0, 0.0141},
		{"Standard RI, 1yr, partial upfront", 59, 0.0067},
		{"Standard RI, 1yr, all upfront", 115, 0},
		{"Convertible RI, 1yr, no upfront", 0, 0.0162},
		{"EC2 Instance SP, 1yr, no upfront", 0, 0.0141},
		{"EC2 Instance SP, 1yr, all upfront", 0, 0.0132},
		{"Compute SP, 1yr, no upfront", 0, 0.0162},
		{"Compute SP, 1yr, all upfront", 0, 0.0151},
		{"t4g.small on-demand (no commitment)", 0, 0.0112},
		{"t4g.small standard RI, 1yr, all upfront", 58, 0},
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(tw, "option\tper year\tper month\tsaving\t")
	base := onDemand * hoursPerYear
	for _, o := range options {
		// A Savings Plan's all-upfront rate is the commitment paid in advance.
		year := o.upfront + o.hourly*hoursPerYear
		fmt.Fprintf(tw, "%s\t$%.2f\t$%.2f\t%.0f%%\t\n", o.name, year, year/12, 100*(1-year/base))
	}
	tw.Flush()
}
