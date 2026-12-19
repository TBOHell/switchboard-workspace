// Package schemas embeds the reviewed local contracts used by Core.
package schemas

import (
	"bytes"
	_ "embed"
	"errors"
	"io"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v5"
)

//go:embed project-manifest.schema.json
var projectJSON []byte

var projectSchema = sync.OnceValues(func() (*jsonschema.Schema, error) {
	const id = "https://switchboard.local/schemas/project-manifest-0.1.schema.json"
	compiler := jsonschema.NewCompiler()
	compiler.Draft = jsonschema.Draft2020
	compiler.LoadURL = func(string) (io.ReadCloser, error) { return nil, errors.New("external schema loading disabled") }
	compiler.AssertFormat = true
	if err := compiler.AddResource(id, bytes.NewReader(projectJSON)); err != nil {
		return nil, err
	}
	return compiler.Compile(id)
})

func ValidateProject(doc any) error {
	schema, err := projectSchema()
	if err != nil {
		return err
	}
	return schema.Validate(doc)
}
