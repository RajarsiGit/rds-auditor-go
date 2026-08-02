package rdsclient

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/aws/aws-sdk-go-v2/service/rds/types"
)

// fakeClient implements rds.DescribeDBInstancesAPIClient and
// rds.DescribeDBSnapshotsAPIClient with two manually paginated pages each,
// so Fetch's pagination loop is exercised without hitting AWS.
type fakeClient struct {
	// instancePages holds one slice per DescribeDBInstances page, served
	// in order.
	instancePages [][]types.DBInstance
	// snapshotPages holds one slice per DescribeDBSnapshots page, served
	// in order.
	snapshotPages [][]types.DBSnapshot
	// instanceCalls tracks how many DescribeDBInstances pages have been
	// served so far, indexing into instancePages.
	instanceCalls int
	// snapshotCalls tracks how many DescribeDBSnapshots pages have been
	// served so far, indexing into snapshotPages.
	snapshotCalls int
}

// DescribeDBInstances serves the next page from instancePages, setting
// Marker whenever more pages remain.
func (f *fakeClient) DescribeDBInstances(ctx context.Context, params *rds.DescribeDBInstancesInput, optFns ...func(*rds.Options)) (*rds.DescribeDBInstancesOutput, error) {
	idx := f.instanceCalls
	f.instanceCalls++
	out := &rds.DescribeDBInstancesOutput{DBInstances: f.instancePages[idx]}
	if idx+1 < len(f.instancePages) {
		out.Marker = aws.String("next")
	}
	return out, nil
}

// DescribeDBSnapshots serves the next page from snapshotPages, setting
// Marker whenever more pages remain.
func (f *fakeClient) DescribeDBSnapshots(ctx context.Context, params *rds.DescribeDBSnapshotsInput, optFns ...func(*rds.Options)) (*rds.DescribeDBSnapshotsOutput, error) {
	idx := f.snapshotCalls
	f.snapshotCalls++
	out := &rds.DescribeDBSnapshotsOutput{DBSnapshots: f.snapshotPages[idx]}
	if idx+1 < len(f.snapshotPages) {
		out.Marker = aws.String("next")
	}
	return out, nil
}

func TestFetchPaginatesAndConverts(t *testing.T) {
	createTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	fake := &fakeClient{
		instancePages: [][]types.DBInstance{
			{
				{
					DBInstanceIdentifier: aws.String("db1"),
					DBInstanceClass:      aws.String("db.t3.micro"),
					Engine:               aws.String("postgres"),
					DBInstanceStatus:     aws.String("available"),
					TagList:              []types.Tag{{Key: aws.String("Environment"), Value: aws.String("prod")}},
				},
			},
			{
				{
					DBInstanceIdentifier: aws.String("db2"),
					DBInstanceClass:      aws.String("db.r6g.large"),
					Engine:               aws.String("mysql"),
					DBInstanceStatus:     aws.String("available"),
				},
			},
		},
		snapshotPages: [][]types.DBSnapshot{
			{
				{
					DBSnapshotIdentifier: aws.String("snap1"),
					DBInstanceIdentifier: aws.String("db1"),
					SnapshotType:         aws.String("manual"),
					Status:               aws.String("available"),
					SnapshotCreateTime:   aws.Time(createTime),
				},
			},
		},
	}

	data, err := Fetch(context.Background(), fake)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data.Instances) != 2 {
		t.Fatalf("got %d instances, want 2 (paginated across 2 pages)", len(data.Instances))
	}
	if data.Instances[0].Tags["Environment"] != "prod" {
		t.Errorf("Instances[0].Tags[Environment] = %q, want prod", data.Instances[0].Tags["Environment"])
	}

	if len(data.Snapshots) != 1 {
		t.Fatalf("got %d snapshots, want 1", len(data.Snapshots))
	}
	if !data.Snapshots[0].CreateTime.Equal(createTime) {
		t.Errorf("CreateTime = %v, want %v", data.Snapshots[0].CreateTime, createTime)
	}
	if data.Snapshots[0].SourceInstanceID != "db1" {
		t.Errorf("SourceInstanceID = %q, want db1", data.Snapshots[0].SourceInstanceID)
	}
}
