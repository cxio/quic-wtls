module test

go 1.27.0

// The version doesn't matter here, as we're replacing it with the currently checked out code anyway.
require github.com/cxio/quic-wtls v0.21.0

require (
	github.com/cxio/wtls v0.2.0 // indirect
	github.com/quic-go/qpack v0.6.0 // indirect
	golang.org/x/crypto v0.54.0 // indirect
	golang.org/x/net v0.56.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.40.0 // indirect
)

replace github.com/cxio/quic-wtls => ../../
