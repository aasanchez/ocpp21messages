//go:build !unit && !integration

package ocpp21messages

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The schema conformance tests check the messages against the official
// OCPP 2.1 JSON schemas (Part 3). The schemas in testdata/schemas are the
// 181 files of the 2025-01-23 edition, copied unchanged from
// spec.d/2.1/OCPP-2.1_part3_JSON_schemas of github.com/aasanchez/ocpp.md.
// They are the same files as the testdata of ocpp21types. The schemas name
// Edition 1, and the module follows the text of Edition 2.
//
// The schema <Message>Request.json describes the Request of the package
// named after the message in lower case, and <Message>Response.json its
// Response. NotifyPeriodicEventStream is a SEND message: its schema,
// NotifyPeriodicEventStream.json, describes its Request, and it has no
// Response. The tests check:
//
//   - that the schemas and the packages hold the same messages;
//   - for each field of a RequestFields or ResponseFields struct: its
//     name, its Go type (the string length, integer, decimal, dateTime,
//     boolean, anyType, enumeration, class or list), the cardinality that
//     its godoc states (required, optional, minItems, maxItems) and the
//     bounds (minimum, maximum) that its godoc states;
//   - that every property of a schema has a field.
//
// The tests do not check the definitions of the datatypes and enumerations
// that each schema repeats: the schema conformance tests of ocpp21types
// check them. They do not check "default" either: a default says what an
// absent field means to the reader of a JSON message, which the OCPP-J
// library handles.

const (
	// schemaDir holds the official schemas.
	schemaDir = "testdata/schemas"
	// schemaPattern matches the file name of every schema.
	schemaPattern = "*.json"
	// schemaExtension ends the file name of every schema.
	schemaExtension = ".json"
	// schemaCount is the number of schemas: a request and a response for
	// 90 messages, and the SEND message NotifyPeriodicEventStream.
	schemaCount = 181
	// messageCount is the number of messages of Part 2, section 1.
	messageCount = 91
	// sendMessage is the one message of type SEND. Its schema has no
	// Request suffix.
	sendMessage = "NotifyPeriodicEventStream"
	// requestPart and responsePart end the name of a schema, and start the
	// name of the source file and of the Fields struct of each part.
	requestPart  = "Request"
	responsePart = "Response"
	// fieldsSuffix ends the name of the struct that holds the fields of a
	// part.
	fieldsSuffix = "Fields"
	// goExtension ends the name of a Go source file.
	goExtension = ".go"
	// typesPrefix starts the Go name of a type of ocpp21types.
	typesPrefix = "types."
	// refPrefix starts a reference to a definition.
	refPrefix = "#/definitions/"
	// optionalPrefix starts the Go type of an optional field.
	optionalPrefix = "*"
	// listPrefix starts the Go type of a list.
	listPrefix = "[]"
	// manyItems is the upper cardinality of a list with no maxItems.
	manyItems = "*"
	// JSON types and formats of the schemas.
	jsonArray      = "array"
	jsonString     = "string"
	jsonInteger    = "integer"
	jsonNumber     = "number"
	jsonBoolean    = "boolean"
	formatDateTime = "date-time"
	// Go types of the primitives.
	goDateTime = "DateTime"
	goInteger  = "Integer"
	goDecimal  = "Decimal"
	goBoolean  = "bool"
	// goAnyType is the Go type of an anyType field, which the schemas give
	// no type. nil means that the field is absent, so it has no pointer.
	goAnyType = "json.RawMessage"
	// Doc spellings of the string types, before "[0..N]".
	docString           = "string"
	docIdentifierString = "identifierString"
	// Go names of the string types, before N.
	goString           = "String"
	goIdentifierString = "IdentifierString"
	// Indexes of the submatches of fieldDocPattern.
	docGoName      = 1
	docJSONName    = 2
	docType        = 3
	docCardinality = 4
	// stringDocLength is the index of the length in stringDocPattern.
	stringDocLength = 2
	// stringDocKind is the index of the kind in stringDocPattern.
	stringDocKind = 1
	// requiredLower and optionalLower are the lower cardinality of a
	// field.
	requiredLower = "1"
	optionalLower = "0"
	// singleUpper is the upper cardinality of a field that is not a list.
	singleUpper = "1"
	// cardinalitySeparator joins the lower and the upper cardinality.
	cardinalitySeparator = ".."
	// shortestFloat and floatBits format a bound in as few digits as
	// needed.
	shortestFloat = -1
	floatBits     = 64
)

// fieldDocPattern matches the start of the godoc of a message field, for
// example "Interval is interval, integer, 1..1." It captures the Go name,
// the spec name, the type and the cardinality.
var fieldDocPattern = regexp.MustCompile(
	`^(\w+) is (\w+), (.+?), (\d+\.\.(?:\d+|\*))(?:[ .]|$)`,
)

// stringDocPattern matches the type of a string field in its godoc, for
// example "identifierString[0..36]". It captures the kind and the length.
var stringDocPattern = regexp.MustCompile(`^(\w+)\[0\.\.(\d+)\]$`)

// schemaNode is the part of a draft-06 schema or property that the OCPP
// 2.1 message schemas use at the top level, without description, javaType
// and default.
type schemaNode struct {
	Ref                  string                 `json:"$ref"`
	Type                 string                 `json:"type"`
	Format               string                 `json:"format"`
	Properties           map[string]*schemaNode `json:"properties"`
	Required             []string               `json:"required"`
	AdditionalProperties *bool                  `json:"additionalProperties"`
	Items                *schemaNode            `json:"items"`
	MinItems             *int                   `json:"minItems"`
	MaxItems             *int                   `json:"maxItems"`
	MaxLength            *int                   `json:"maxLength"`
	Minimum              *float64               `json:"minimum"`
	Maximum              *float64               `json:"maximum"`
}

// messagePart is one schema: the package and the part (Request or
// Response) that it describes.
type messagePart struct {
	pkg  string
	part string
}

// goField is one field of a Fields struct, as the source states it.
type goField struct {
	name   string
	goType string
	doc    string
}

// fieldDoc is what the start of the godoc of a message field states.
type fieldDoc struct {
	goName      string
	jsonName    string
	ocppType    string
	cardinality string
}

// schemaField is one property of a message, and whether the message
// requires it.
type schemaField struct {
	property *schemaNode
	required bool
}

// loadSchemas reads every schema and returns it by the message part that
// it describes.
func loadSchemas(t *testing.T) map[messagePart]*schemaNode {
	t.Helper()

	files, err := filepath.Glob(filepath.Join(schemaDir, schemaPattern))
	if err != nil {
		t.Fatalf("filepath.Glob: %v", err)
	}

	if len(files) != schemaCount {
		t.Fatalf("schemas = %d, want %d", len(files), schemaCount)
	}

	schemas := map[messagePart]*schemaNode{}

	for _, file := range files {
		schemas[partOf(file)] = readSchema(t, file)
	}

	return schemas
}

// partOf returns the message part that a schema file describes.
func partOf(file string) messagePart {
	name := strings.TrimSuffix(filepath.Base(file), schemaExtension)
	if name == sendMessage {
		return messagePart{pkg: strings.ToLower(name), part: requestPart}
	}

	if message, ok := strings.CutSuffix(name, responsePart); ok {
		return messagePart{pkg: strings.ToLower(message), part: responsePart}
	}

	message := strings.TrimSuffix(name, requestPart)

	return messagePart{pkg: strings.ToLower(message), part: requestPart}
}

// readSchema decodes one schema file.
func readSchema(t *testing.T, file string) *schemaNode {
	t.Helper()

	data, err := os.ReadFile(file) //nolint:gosec // A file of testdata.
	if err != nil {
		t.Fatalf("os.ReadFile(%s): %v", file, err)
	}

	var node schemaNode

	err = json.Unmarshal(data, &node)
	if err != nil {
		t.Fatalf("json.Unmarshal(%s): %v", file, err)
	}

	return &node
}

// sourceParts returns the fields of the Fields struct of each message
// part of the module: request.go and response.go of each package.
func sourceParts(t *testing.T) map[messagePart][]goField {
	t.Helper()

	parts := map[messagePart][]goField{}

	for _, part := range []string{requestPart, responsePart} {
		pattern := filepath.Join("*", strings.ToLower(part)+goExtension)

		files, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatalf("filepath.Glob: %v", err)
		}

		for _, file := range files {
			key := messagePart{pkg: filepath.Dir(file), part: part}
			parts[key] = fileFields(t, file, part+fieldsSuffix)
		}
	}

	return parts
}

// fileFields parses one Go file and returns the fields of its struct
// named structName.
func fileFields(t *testing.T, file, structName string) []goField {
	t.Helper()

	parsed, err := parser.ParseFile(
		token.NewFileSet(), file, nil, parser.ParseComments,
	)
	if err != nil {
		t.Fatalf("parser.ParseFile(%s): %v", file, err)
	}

	for _, decl := range parsed.Decls {
		if fields, ok := declFields(decl, structName); ok {
			return fields
		}
	}

	t.Fatalf("%s has no struct %s", file, structName)

	return nil
}

// declFields returns the fields of the struct named structName, if decl
// declares it.
func declFields(decl ast.Decl, structName string) ([]goField, bool) {
	general, ok := decl.(*ast.GenDecl)
	if !ok || general.Tok != token.TYPE {
		return nil, false
	}

	for _, spec := range general.Specs {
		if structType := namedStruct(spec, structName); structType != nil {
			return structFields(structType), true
		}
	}

	return nil, false
}

// namedStruct returns the struct that spec declares, if spec declares a
// struct named structName, and nil if not.
func namedStruct(spec ast.Spec, structName string) *ast.StructType {
	typeSpec, isType := spec.(*ast.TypeSpec)
	if !isType || typeSpec.Name.Name != structName {
		return nil
	}

	structType, isStruct := typeSpec.Type.(*ast.StructType)
	if !isStruct {
		return nil
	}

	return structType
}

// structFields returns the fields of a struct with their Go type, without
// the package name of ocpp21types, and their godoc on one line.
func structFields(structType *ast.StructType) []goField {
	var fields []goField

	for _, field := range structType.Fields.List {
		goType := strings.ReplaceAll(
			types.ExprString(field.Type), typesPrefix, "",
		)

		for _, name := range field.Names {
			fields = append(fields, goField{
				name:   name.Name,
				goType: goType,
				doc:    strings.Join(strings.Fields(field.Doc.Text()), " "),
			})
		}
	}

	return fields
}

// TestSchemas_Messages checks that the schemas and the packages describe
// the same message parts, and that every part has the same fields.
func TestSchemas_Messages(t *testing.T) {
	t.Parallel()

	schemas := loadSchemas(t)
	parts := sourceParts(t)

	checkPackages(t, schemas, parts)

	for part, schema := range schemas {
		t.Run(part.pkg+"/"+part.part, func(t *testing.T) {
			t.Parallel()

			fields, ok := parts[part]
			if !ok {
				t.Fatalf("no %s in package %s", part.part, part.pkg)
			}

			checkMessage(t, schema, fields)
		})
	}
}

// TestSchemas_Closed checks that no schema allows properties beyond the
// ones it lists, so that the Fields structs hold every property.
func TestSchemas_Closed(t *testing.T) {
	t.Parallel()

	for part, schema := range loadSchemas(t) {
		closed := schema.AdditionalProperties != nil &&
			!*schema.AdditionalProperties
		if !closed {
			t.Errorf("%s %s schema allows additional properties",
				part.pkg, part.part)
		}
	}
}

// checkPackages checks that the schemas describe messageCount messages,
// and that every message part of the packages has a schema.
func checkPackages(
	t *testing.T,
	schemas map[messagePart]*schemaNode,
	parts map[messagePart][]goField,
) {
	t.Helper()

	packages := map[string]bool{}
	for part := range schemas {
		packages[part.pkg] = true
	}

	if len(packages) != messageCount {
		t.Errorf("schema messages = %d, want %d", len(packages), messageCount)
	}

	for part := range parts {
		if schemas[part] == nil {
			t.Errorf("%s %s has no schema", part.pkg, part.part)
		}
	}
}

// checkMessage checks the fields of one message part against its schema.
func checkMessage(t *testing.T, node *schemaNode, fields []goField) {
	t.Helper()

	seen := map[string]bool{}

	for _, field := range fields {
		seen[checkMessageField(t, node, field)] = true
	}

	for _, jsonName := range slices.Sorted(maps.Keys(node.Properties)) {
		if !seen[jsonName] {
			t.Errorf("property %s has no field", jsonName)
		}
	}
}

// checkMessageField checks one field of a message part against the
// property that its godoc names, and returns the name of that property.
func checkMessageField(t *testing.T, node *schemaNode, field goField) string {
	t.Helper()

	doc := parseFieldDoc(field.doc)
	if doc == nil {
		t.Errorf("%s godoc %q has no \"Name is name, type, m..n\"",
			field.name, field.doc)

		return ""
	}

	property := node.Properties[doc.jsonName]
	if doc.goName != field.name || property == nil {
		t.Errorf("%s godoc names %s %s, not a property of the schema",
			field.name, doc.goName, doc.jsonName)

		return doc.jsonName
	}

	checkField(t, field, doc, schemaField{
		property: property,
		required: slices.Contains(node.Required, doc.jsonName),
	})

	return doc.jsonName
}

// parseFieldDoc reads the start of the godoc of a message field. It
// returns nil when the godoc does not start as fieldDocPattern says.
func parseFieldDoc(text string) *fieldDoc {
	match := fieldDocPattern.FindStringSubmatch(text)
	if match == nil {
		return nil
	}

	return &fieldDoc{
		goName:      match[docGoName],
		jsonName:    match[docJSONName],
		ocppType:    match[docType],
		cardinality: match[docCardinality],
	}
}

// checkField checks the Go type, the cardinality and the bounds of one
// field.
func checkField(t *testing.T, field goField, doc *fieldDoc, want schemaField) {
	t.Helper()

	if got := cardinality(want); doc.cardinality != got {
		t.Errorf("%s godoc cardinality = %s, want %s",
			field.name, doc.cardinality, got)
	}

	goType := fieldType(want.property, doc.ocppType)
	if want.property.Type != jsonArray && goType != goAnyType &&
		!want.required {
		goType = optionalPrefix + goType
	}

	if field.goType != goType {
		t.Errorf("%s type = %s, want %s", field.name, field.goType, goType)
	}

	checkBounds(t, field.name, want.property, doc.ocppType)
}

// cardinality returns the cardinality of a property, as Part 2 writes it:
// 1..1 or 0..1 for one value, and for a list 1 or 0, then the maximum
// number of items or *.
func cardinality(field schemaField) string {
	lower := optionalLower
	if field.required {
		lower = requiredLower
	}

	upper := singleUpper

	switch {
	case field.property.Type != jsonArray:
	case field.property.MaxItems == nil:
		upper = manyItems
	default:
		upper = strconv.Itoa(*field.property.MaxItems)
	}

	return lower + cardinalitySeparator + upper
}

// fieldType returns the Go type of a required property of a message. A
// property with no type and no reference is anyType.
func fieldType(property *schemaNode, ocppType string) string {
	if property.Ref == "" && property.Type == "" {
		return goAnyType
	}

	return goTypeOf(property, ocppType)
}

// goTypeOf returns the Go type of a required property. ocppType is the
// type that the godoc of the field states; it tells a string from an
// identifierString, which the schemas do not.
func goTypeOf(property *schemaNode, ocppType string) string {
	switch {
	case property.Ref != "":
		return strings.TrimPrefix(property.Ref, refPrefix)
	case property.Type == jsonArray:
		return listPrefix + goTypeOf(property.Items, ocppType)
	case property.Type == jsonString && property.Format == formatDateTime:
		return goDateTime
	case property.Type == jsonString:
		return stringType(property, ocppType)
	case property.Type == jsonInteger:
		return goInteger
	case property.Type == jsonNumber:
		return goDecimal
	case property.Type == jsonBoolean:
		return goBoolean
	default:
		return "unknown schema type " + property.Type
	}
}

// stringType returns the Go type of a string property, which has a
// maxLength.
func stringType(property *schemaNode, ocppType string) string {
	if property.MaxLength == nil {
		return "godoc type " + ocppType + " with no maxLength"
	}

	length := strconv.Itoa(*property.MaxLength)

	match := stringDocPattern.FindStringSubmatch(ocppType)
	if match == nil || match[stringDocLength] != length {
		return "godoc type " + ocppType + " with maxLength " + length
	}

	switch match[stringDocKind] {
	case docString:
		return goString + length
	case docIdentifierString:
		return goIdentifierString + length
	default:
		return "unknown string kind " + match[stringDocKind]
	}
}

// checkBounds checks that the godoc of a field states the minimum and the
// maximum of the property, as "0 <= val" and "val <= 100". The unit tests
// of each message check that the constructor enforces them.
func checkBounds(
	t *testing.T,
	name string,
	property *schemaNode,
	ocppType string,
) {
	t.Helper()

	if property.Type == jsonArray {
		property = property.Items
	}

	if property.Minimum != nil {
		bound := formatBound(*property.Minimum) + " <= val"
		if !strings.Contains(ocppType, bound) {
			t.Errorf("%s godoc type %q lacks %q", name, ocppType, bound)
		}
	}

	if property.Maximum != nil {
		bound := "val <= " + formatBound(*property.Maximum)
		if !strings.Contains(ocppType, bound) {
			t.Errorf("%s godoc type %q lacks %q", name, ocppType, bound)
		}
	}
}

// formatBound writes a bound of the schemas, which are whole numbers.
func formatBound(bound float64) string {
	return strconv.FormatFloat(bound, 'f', shortestFloat, floatBits)
}
