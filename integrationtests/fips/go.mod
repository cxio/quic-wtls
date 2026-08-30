module github.com/cxio/quic-wtls/integrationtests/fips

go 1.27.0

require (
	// The version doesn't matter here, as we're replacing it with the currently checked out code anyway.
	github.com/cxio/quic-wtls v0.60.0
	github.com/cxio/wtls v0.2.0
	github.com/stretchr/testify v1.12.1
)

require (
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/crypto v0.54.0 // indirect
	golang.org/x/net v0.56.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
)

replace github.com/cxio/quic-wtls => ../../
