# KCL AWS S3 Fetcher

A plugin for KCL that integrates with AWS S3 to download content into the KCL context.

## How to use it

> [!TIP]
> TLDR;
>
> ```kcl
> import kcl_plugin.s3
> 
> content = s3.read("s3://my-bucket/path/to/my-object")
> ```

Check the current [examples](./examples/)!

When running locally:

1. Make sure you have a local S3 server launched:

    ```sh
    make start_infra
    ```

1. Make sure the proper envvars are configured:

    ```sh
    export $(grep -v '^#' test/.env.integration)
    ```

1. Create the bucket if it doesn't exist:

    ```sh
    aws s3api create-bucket --bucket my-bucket --endpoint-url "${AWS_S3_ENDPOINT}" --region "${AWS_S3_REGION}"
    ```

1. Make sure the `path/to/my-object` object is uploaded to the `my-bucket` bucket:

    ```sh
    aws s3 cp test/data/openapi.yaml s3://my-bucket/path/to/my-object --endpoint-url "${AWS_S3_ENDPOINT}" --region "${AWS_S3_REGION}"
    ```

1. Run the example:

    ```sh
    go run examples/plugin/main.go
    ```

## Testing

```sh
make test
```
