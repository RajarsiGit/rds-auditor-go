// Package rdsclient fetches RDS instance and snapshot data and converts it
// into the plain structs used by internal/checks, decoupling the audit
// logic from the AWS SDK types.
package rdsclient

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/aws/aws-sdk-go-v2/service/rds/types"

	"rds-auditor/internal/scan"
)

// Fetch retrieves all DB instances and snapshots visible to client and
// converts them into scan.RegionData. It uses the SDK's generated
// paginator API-client interfaces so callers can inject a fake client in
// tests.
func Fetch(ctx context.Context, client interface {
	rds.DescribeDBInstancesAPIClient
	rds.DescribeDBSnapshotsAPIClient
}) (scan.RegionData, error) {
	instances, err := fetchInstances(ctx, client)
	if err != nil {
		return scan.RegionData{}, fmt.Errorf("describing db instances: %w", err)
	}

	snapshots, err := fetchSnapshots(ctx, client)
	if err != nil {
		return scan.RegionData{}, fmt.Errorf("describing db snapshots: %w", err)
	}

	return scan.RegionData{Instances: instances, Snapshots: snapshots}, nil
}

// fetchInstances pages through DescribeDBInstances and converts each
// result into a scan.DBInstance.
func fetchInstances(ctx context.Context, client rds.DescribeDBInstancesAPIClient) ([]scan.DBInstance, error) {
	var out []scan.DBInstance
	paginator := rds.NewDescribeDBInstancesPaginator(client, &rds.DescribeDBInstancesInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, dbi := range page.DBInstances {
			out = append(out, scan.DBInstance{
				Identifier:    aws.ToString(dbi.DBInstanceIdentifier),
				InstanceClass: aws.ToString(dbi.DBInstanceClass),
				Engine:        aws.ToString(dbi.Engine),
				Status:        aws.ToString(dbi.DBInstanceStatus),
				Tags:          tagsToMap(dbi.TagList),
			})
		}
	}
	return out, nil
}

// fetchSnapshots pages through DescribeDBSnapshots and converts each
// result into a scan.DBSnapshot.
func fetchSnapshots(ctx context.Context, client rds.DescribeDBSnapshotsAPIClient) ([]scan.DBSnapshot, error) {
	var out []scan.DBSnapshot
	paginator := rds.NewDescribeDBSnapshotsPaginator(client, &rds.DescribeDBSnapshotsInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, snap := range page.DBSnapshots {
			out = append(out, scan.DBSnapshot{
				Identifier:       aws.ToString(snap.DBSnapshotIdentifier),
				SourceInstanceID: aws.ToString(snap.DBInstanceIdentifier),
				SnapshotType:     aws.ToString(snap.SnapshotType),
				Status:           aws.ToString(snap.Status),
				CreateTime:       aws.ToTime(snap.SnapshotCreateTime),
				Tags:             tagsToMap(snap.TagList),
			})
		}
	}
	return out, nil
}

// tagsToMap converts the SDK's []types.Tag into a plain key/value map,
// returning nil (not an empty map) when there are no tags.
func tagsToMap(tags []types.Tag) map[string]string {
	if len(tags) == 0 {
		return nil
	}
	out := make(map[string]string, len(tags))
	for _, t := range tags {
		out[aws.ToString(t.Key)] = aws.ToString(t.Value)
	}
	return out
}
