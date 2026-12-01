package waste

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

type fakeEC2 struct{}

func (fakeEC2) DescribeVolumes(context.Context, *ec2.DescribeVolumesInput, ...func(*ec2.Options)) (*ec2.DescribeVolumesOutput, error) {
	return &ec2.DescribeVolumesOutput{Volumes: []types.Volume{{
		VolumeId: aws.String("vol-0aaa"), VolumeType: types.VolumeTypeGp2, Size: aws.Int32(30),
		CreateTime: aws.Time(time.Date(2019, 1, 10, 0, 0, 0, 0, time.UTC)),
	}}}, nil
}

func (fakeEC2) DescribeAddresses(context.Context, *ec2.DescribeAddressesInput, ...func(*ec2.Options)) (*ec2.DescribeAddressesOutput, error) {
	return &ec2.DescribeAddressesOutput{Addresses: []types.Address{
		{AllocationId: aws.String("eipalloc-used"), PublicIp: aws.String("198.51.100.10"), AssociationId: aws.String("eipassoc-1")},
		{AllocationId: aws.String("eipalloc-idle"), PublicIp: aws.String("198.51.100.11")},
	}}, nil
}

func (fakeEC2) DescribeSnapshots(context.Context, *ec2.DescribeSnapshotsInput, ...func(*ec2.Options)) (*ec2.DescribeSnapshotsOutput, error) {
	old := aws.Time(time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC))
	return &ec2.DescribeSnapshotsOutput{Snapshots: []types.Snapshot{
		{SnapshotId: aws.String("snap-manual"), VolumeSize: aws.Int32(30), StartTime: old, Description: aws.String("before migration")},
		{SnapshotId: aws.String("snap-dlm"), VolumeSize: aws.Int32(40), StartTime: old,
			Tags: []types.Tag{{Key: aws.String("aws:dlm:lifecycle-policy-id"), Value: aws.String("policy-0123")}}},
		{SnapshotId: aws.String("snap-new"), VolumeSize: aws.Int32(40), StartTime: aws.Time(time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC))},
	}}, nil
}

func TestFind(t *testing.T) {
	cutoff := time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)
	got, err := Find(context.Background(), fakeEC2{}, cutoff)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]float64{
		"vol-0aaa":      30 * 0.114,
		"eipalloc-idle": 0.005 * 730,
		"snap-manual":   30 * 0.05,
	}
	if len(got) != len(want) {
		t.Fatalf("got %d findings %+v, want %d", len(got), got, len(want))
	}
	for _, f := range got {
		w, ok := want[f.ID]
		if !ok {
			t.Errorf("unexpected finding %s", f.ID)
			continue
		}
		if math.Abs(f.Monthly-w) > 0.001 {
			t.Errorf("%s monthly = %.3f, want %.3f", f.ID, f.Monthly, w)
		}
	}
}
