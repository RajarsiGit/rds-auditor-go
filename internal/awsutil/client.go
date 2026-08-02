// Package awsutil builds per-target aws.Config values, handling the
// default credential chain, named profiles, and cross-account assume-role.
package awsutil

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/service/sts"

	"rds-auditor/internal/scan"
)

// ConfigForTarget builds an aws.Config scoped to target's region and
// credentials. If target.RoleARN is set, it loads the base (default or
// profile) credentials, then wraps them in an STS AssumeRole provider.
// Otherwise it uses target.Profile (or the default profile if empty)
// directly.
func ConfigForTarget(ctx context.Context, target scan.ScanTarget) (aws.Config, error) {
	var opts []func(*awsconfig.LoadOptions) error
	opts = append(opts, awsconfig.WithRegion(target.Region))
	if target.Profile != "" {
		opts = append(opts, awsconfig.WithSharedConfigProfile(target.Profile))
	}

	base, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return aws.Config{}, fmt.Errorf("loading base credentials for account %q: %w", target.Account, err)
	}

	if target.RoleARN == "" {
		return base, nil
	}

	stsClient := sts.NewFromConfig(base)
	provider := stscreds.NewAssumeRoleProvider(stsClient, target.RoleARN, func(o *stscreds.AssumeRoleOptions) {
		if target.ExternalID != "" {
			o.ExternalID = aws.String(target.ExternalID)
		}
		o.RoleSessionName = "rds-auditor"
	})

	assumed := base.Copy()
	assumed.Credentials = aws.NewCredentialsCache(provider)
	return assumed, nil
}
