package data

import _ "embed"

//go:embed sources.json
var Catalog []byte

//go:embed sources.schema.json
var Schema []byte

//go:embed skills.json
var Skills []byte
