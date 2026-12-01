// Package waste finds resources that cost money while doing nothing:
// unattached EBS volumes, Elastic IPs not associated with anything and
// snapshots older than a cut-off that no lifecycle policy manages.
package waste

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

// Mumbai (ap-south-1) list prices from the AWS Price List API, 2026-11-19.
var (
	PricePerGBMonth = map[types.VolumeType]float64{
		types.VolumeTypeGp3:      0.0912,
		types.VolumeTypeGp2:      0.114,
		types.VolumeTypeStandard: 0.08,
		types.VolumeTypeSc1:      0.0174,
		types.VolumeTypeSt1:      0.051,
	}
	SnapshotPerGBMonth = 0.05
	PublicIPv4PerHour  = 0.005
)

const hoursPerMonth = 730

type Finding struct {
	Kind    string
	ID      string
	Detail  string
	Monthly float64 // estimate in USD
}

// API is the part of *ec2.Client used here.
type API interface {
	ec2.DescribeVolumesAPIClient
	ec2.DescribeSnapshotsAPIClient
	DescribeAddresses(ctx context.Context, in *ec2.DescribeAddressesInput, opts ...func(*ec2.Options)) (*ec2.DescribeAddressesOutput, error)
}

func Find(ctx context.Context, api API, snapshotCutoff time.Time) ([]Finding, error) {
	var out []Finding

	vols := ec2.NewDescribeVolumesPaginator(api, &ec2.DescribeVolumesInput{
		Filters: []types.Filter{{Name: aws.String("status"), Values: []string{"available"}}},
	})
	for vols.HasMorePages() {
		page, err := vols.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("volumes: %w", err)
		}
		for _, v := range page.Volumes {
			out = append(out, volumeFinding(v))
		}
	}

	addrs, err := api.DescribeAddresses(ctx, &ec2.DescribeAddressesInput{})
	if err != nil {
		return nil, fmt.Errorf("addresses: %w", err)
	}
	for _, a := range addrs.Addresses {
		if f, ok := addressFinding(a); ok {
			out = append(out, f)
		}
	}

	snaps := ec2.NewDescribeSnapshotsPaginator(api, &ec2.DescribeSnapshotsInput{
		OwnerIds: []string{"self"},
	})
	for snaps.HasMorePages() {
		page, err := snaps.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("snapshots: %w", err)
		}
		for _, s := range page.Snapshots {
			if f, ok := snapshotFinding(s, snapshotCutoff); ok {
				out = append(out, f)
			}
		}
	}
	return out, nil
}

func volumeFinding(v types.Volume) Finding {
	size := float64(aws.ToInt32(v.Size))
	return Finding{
		Kind:    "ebs-volume",
		ID:      aws.ToString(v.VolumeId),
		Detail:  fmt.Sprintf("%s %d GB, created %s, not attached", v.VolumeType, aws.ToInt32(v.Size), aws.ToTime(v.CreateTime).Format("2006-01-02")),
		Monthly: size * PricePerGBMonth[v.VolumeType],
	}
}

func addressFinding(a types.Address) (Finding, bool) {
	if a.AssociationId != nil {
		return Finding{}, false // in use; still billed, but not waste
	}
	return Finding{
		Kind:    "elastic-ip",
		ID:      aws.ToString(a.AllocationId),
		Detail:  aws.ToString(a.PublicIp) + " not associated",
		Monthly: PublicIPv4PerHour * hoursPerMonth,
	}, true
}

func snapshotFinding(s types.Snapshot, cutoff time.Time) (Finding, bool) {
	if !aws.ToTime(s.StartTime).Before(cutoff) {
		return Finding{}, false
	}
	for _, t := range s.Tags {
		// Data Lifecycle Manager tags what it creates and deletes it on schedule.
		if aws.ToString(t.Key) == "aws:dlm:lifecycle-policy-id" {
			return Finding{}, false
		}
	}
	size := float64(aws.ToInt32(s.VolumeSize))
	return Finding{
		Kind:   "snapshot",
		ID:     aws.ToString(s.SnapshotId),
		Detail: fmt.Sprintf("%d GB volume, taken %s, %q", aws.ToInt32(s.VolumeSize), aws.ToTime(s.StartTime).Format("2006-01-02"), aws.ToString(s.Description)),
		// Snapshots are incremental; the volume size is an upper bound.
		Monthly: size * SnapshotPerGBMonth,
	}, true
}
