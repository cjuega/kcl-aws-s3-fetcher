package main

import (
	"fmt"

	_ "github.com/cjuega/kcl-aws-s3-fetcher/pkg/plugin"
	"kcl-lang.io/kcl-go/pkg/kcl"
)

func main() {
	yaml := kcl.MustRun("main.k", kcl.WithCode(code)).GetRawYamlResult()
	fmt.Println(yaml)
}

const code = `
import kcl_plugin.s3

name = "kcl"
file = s3.read("s3://my-bucket/path/to/my-object")
`
