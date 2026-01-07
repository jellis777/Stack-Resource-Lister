package crlist

import (
	"context"
	"fmt"

	"golang.org/x/exp/slog"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation"
)

var Client *cloudformation.Client

func init() {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		fmt.Println("Error: ", err)
	}
	Client = cloudformation.NewFromConfig(cfg)
}

// Type for holding logicalId and status
type ResourceStatus struct {
	LogicalID string
	Status    string
}

func GetStatus(client *cloudformation.Client, stackname *string) (*[]ResourceStatus, error) {
	states := &[]ResourceStatus{}

	params := &cloudformation.DescribeStackResourcesInput{
		StackName: stackname,
	}
	resp, err := client.DescribeStackResources(context.Background(), params)
	if err != nil {
		slog.Error("Failed to describe stack resources",
			slog.String("stack_name", *stackname),
			slog.String("operation", "DescribeStackResources"),
			slog.String("error", err.Error()),
		)
		return nil, err
	}

	for _, resource := range resp.StackResources {
		*states = append(*states, ResourceStatus{
			LogicalID: *resource.LogicalResourceId,
			Status:    string(resource.ResourceStatus),
		})
	}

	slog.Info("Successfully retrieved stack resources",
		slog.String("stack_name", *stackname),
		slog.Int("resource_count", len(*states)),
	)

	return states, nil
}
