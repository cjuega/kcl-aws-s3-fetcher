package s3_plugin

import (
	"log"

	infrastructure "github.com/cjuega/kcl-aws-s3-fetcher/internal/infrastructure/persistence/s3"
	"kcl-lang.io/kcl-go/pkg/plugin"
)

func init() {
	config := infrastructure.S3ConfigFromEnv()
	client, err := infrastructure.NewS3Client(config)
	if err != nil {
		log.Fatalf("Failed to create S3 client: %v", err)
	}

	reader := infrastructure.NewS3Reader(client)

	plugin.RegisterPlugin(plugin.Plugin{
		Name: "s3",
		MethodMap: map[string]plugin.MethodSpec{
			"read": {
				Body: func(args *plugin.MethodArgs) (*plugin.MethodResult, error) {
					s3Uri := args.StrArg(0)

					content, err := reader.Read(s3Uri)
					if err != nil {
						return nil, err
					}

					return &plugin.MethodResult{V: content}, nil
				},
			},
		},
	})
}
